//go:build android

package vdisplay

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"log"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"gomaton.dev/sdk/internal/bridge"
	"gomaton.dev/sdk/internal/frame"
	"gomaton.dev/sdk/uiacc"
)

// Vdisplay is an owned secondary display tied to a bridge session.
type Vdisplay struct {
	preview         previewState
	id, handle      int
	generation      uint32
	unregisterFrame func()
	unregisterNodes func()
}

var ownedDisplays sync.Map

type VdisplayInfo struct {
	DisplayId  int
	TopPackage string
}

// GetList enumerates live SDK displays, including displays owned by other scripts.
func GetList() []VdisplayInfo {
	reply, ok := bridge.Exec("vdisplay.list")
	var ids []int
	if !ok || json.Unmarshal([]byte(strings.TrimPrefix(reply, "ok ")), &ids) != nil || len(ids) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	data, _ := exec.CommandContext(ctx, "/system/bin/am", "stack", "list").Output()
	packages := map[int]string{}
	current := -1
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "RootTask id=") || strings.HasPrefix(line, "Stack id=") {
			current = -1
			for _, field := range strings.Fields(line) {
				if v, ok := strings.CutPrefix(field, "displayId="); ok {
					current, _ = strconv.Atoi(v)
				}
			}
			continue
		}
		if current < 0 || packages[current] != "" || !strings.Contains(line, "visible=true") {
			continue
		}
		_, component, found := strings.Cut(line, "topActivity=ComponentInfo{")
		if found {
			pkg, _, ok := strings.Cut(component, "/")
			if ok {
				packages[current] = pkg
			}
		}
	}
	result := make([]VdisplayInfo, 0, len(ids))
	for _, id := range ids {
		result = append(result, VdisplayInfo{id, packages[id]})
	}
	return result
}

// Lookup returns the secondary display created by this script.
func Lookup(displayID int) *Vdisplay {
	display, _ := ownedDisplays.Load(displayID)
	if display == nil {
		return nil
	}
	return display.(*Vdisplay)
}

func Create(width, height, dpi int) *Vdisplay {
	display, _ := CreateWithError(width, height, dpi)
	return display
}

func CreateWithError(width, height, dpi int) (*Vdisplay, error) {
	reply, generation, ok := bridge.ExecAt(fmt.Sprintf("vdisplay.create %d %d %d", width, height, dpi), 0)
	if !ok {
		return nil, commandError("create", reply)
	}
	display := &Vdisplay{generation: generation}
	count, err := fmt.Sscanf(reply, "ok %d %d", &display.handle, &display.id)
	if err != nil || count != 2 || display.id <= 0 || display.handle <= 0 || generation == 0 {
		return nil, fmt.Errorf("vdisplay: invalid creation reply %q", reply)
	}
	display.unregisterFrame = frame.RegisterDisplay(display.id, display.Capture)
	display.unregisterNodes = bridge.RegisterDisplay(display.id, display.handle, generation)
	ownedDisplays.Store(display.id, display)
	return display, nil
}

func (v *Vdisplay) GetDisplayId() int {
	if v == nil || v.id <= 0 {
		return -1
	}
	return v.id
}

func commandError(operation, reply string) error {
	if reply == "" {
		reply = "bridge unavailable"
	}
	return fmt.Errorf("vdisplay %s: %s", operation, strings.TrimPrefix(reply, "err "))
}

func (v *Vdisplay) exec(operation, args string) (string, error) {
	if v.GetDisplayId() <= 0 || v.generation == 0 {
		return "", fmt.Errorf("vdisplay: invalid handle")
	}
	reply, _, ok := bridge.ExecAt(fmt.Sprintf("vdisplay.%s %d%s", operation, v.handle, args), v.generation)
	if !ok {
		return "", commandError(operation, reply)
	}
	return strings.TrimPrefix(reply, "ok "), nil
}

func (v *Vdisplay) LaunchApp(target string) bool {
	if err := v.LaunchAppWithError(target); err != nil {
		log.Print(err)
		return false
	}
	return true
}

func (v *Vdisplay) LaunchAppWithError(target string) error {
	if target == "" || strings.ContainsAny(target, " \t\r\n") {
		return fmt.Errorf("vdisplay: invalid app package or component")
	}
	if !strings.Contains(target, "/") {
		if v == nil || Lookup(v.id) != v {
			return fmt.Errorf("vdisplay: invalid display handle")
		}
		moved, err := reuseAppTask(v.id, target)
		if moved || err != nil {
			return err
		}
	}
	_, err := v.exec("launch", " "+target)
	if err == nil || strings.Contains(target, "/") || !strings.Contains(err.Error(), "unable to resolve Intent") {
		return err
	}
	// Some launcher entries (including Douyin) do not match a default-only
	// implicit start. Resolve the launcher as the current user and start it explicitly.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, resolveErr := exec.CommandContext(ctx, "/system/bin/cmd", "package", "resolve-activity",
		"--brief", "--user", "current", "-a", "android.intent.action.MAIN",
		"-c", "android.intent.category.LAUNCHER", "-p", target).Output()
	if resolveErr != nil {
		return fmt.Errorf("%w (resolve launcher: %v)", err, resolveErr)
	}
	for _, line := range strings.Split(string(out), "\n") {
		component := strings.TrimSpace(line)
		pkg, class, found := strings.Cut(component, "/")
		if found && pkg == target && class != "" && !strings.ContainsAny(class, " /\t\r\n") {
			_, explicitErr := v.exec("launch", " "+component)
			return explicitErr
		}
	}
	return err
}

// Match standalone standard root tasks, never a shared container (home or split-screen).
func appTaskDisplay(list, user, pkg string, preferred int) (int, int) {
	root, display := -1, -1
	standard, owner := false, ""
	first, firstDisplay := -1, -1
	for _, line := range strings.Split(list, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "RootTask id=") {
			root, display, standard, owner = -1, -1, false, ""
			fmt.Sscanf(line, "RootTask id=%d", &root)
			for _, f := range strings.Fields(line) {
				if strings.HasPrefix(f, "displayId=") {
					fmt.Sscanf(f, "displayId=%d", &display)
				}
				if strings.HasPrefix(f, "userId=") {
					owner = strings.TrimPrefix(f, "userId=")
				}
			}
		} else if strings.HasPrefix(line, "configuration=") {
			standard = strings.Contains(line, "mActivityType=standard ")
		} else if standard && owner == user && root > 0 && display >= 0 && strings.HasPrefix(line, "taskId=") {
			fields := strings.Fields(line)
			if len(fields) < 2 || fields[0] != fmt.Sprintf("taskId=%d:", root) || !strings.HasPrefix(fields[1], pkg+"/") {
				continue
			}
			if display == preferred {
				return root, display
			}
			if first < 0 {
				first, firstDisplay = root, display
			}
		}
	}
	return first, firstDisplay
}

func reuseAppTask(display int, pkg string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	am := func(args ...string) (string, error) {
		b, err := exec.CommandContext(ctx, "/system/bin/am", args...).CombinedOutput()
		return strings.TrimSpace(string(b)), err
	}
	user, err := am("get-current-user")
	if err != nil {
		return false, nil
	}
	list, err := am("stack", "list")
	if err != nil {
		return false, nil
	}
	root, where := appTaskDisplay(list, user, pkg, display)
	if root < 0 {
		return false, nil
	}
	if where == display {
		return true, nil
	}
	out, err := am("display", "move-stack", strconv.Itoa(root), strconv.Itoa(display))
	if err != nil {
		return false, fmt.Errorf("move task %d to display %d: %w (%s)", root, display, err, out)
	}
	list, err = am("stack", "list")
	found, where := appTaskDisplay(list, user, pkg, display)
	if err != nil || found != root || where != display {
		return false, fmt.Errorf("task %d move to display %d unconfirmed: %s", root, display, out)
	}
	return true, nil
}

// Capture returns the latest frame, or an error before the first frame.
func (v *Vdisplay) Capture() (*image.NRGBA, error) {
	if v.GetDisplayId() <= 0 {
		return nil, fmt.Errorf("vdisplay: invalid handle")
	}
	rgba, w, h, ok := bridge.GrabVirtualFrame(v.handle, v.generation)
	if !ok {
		return nil, fmt.Errorf("vdisplay: no frame available for this display")
	}
	return &image.NRGBA{Pix: rgba, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}, nil
}

// Nodes queries only the windows of this display.
func (v *Vdisplay) Nodes() ([]uiacc.Node, error) {
	reply, err := v.exec("nodes", "")
	if err != nil {
		return nil, err
	}
	var nodes []uiacc.Node
	if err := json.Unmarshal([]byte(reply), &nodes); err != nil {
		return nil, fmt.Errorf("vdisplay: decode nodes: %w", err)
	}
	for i := range nodes {
		nodes[i].Self = i
	}
	return nodes, nil
}

// Click uses pixel coordinates relative to this display.
func (v *Vdisplay) Click(x, y int) error {
	_, err := v.exec("tap", fmt.Sprintf(" %d %d", x, y))
	if err != nil && (err.Error() == "vdisplay tap: authorized display tap required" || strings.HasSuffix(err.Error(), fmt.Sprintf("touch injection denied and no accessible click on display %d", v.GetDisplayId())) || strings.HasPrefix(err.Error(), "vdisplay tap: no_uiautomation ")) {
		return v.authorizedTap(x, y, err)
	}
	return err
}

// Swipe performs a single-finger gesture in this display's pixel coordinates.
func (v *Vdisplay) Swipe(x1, y1, x2, y2, durationMillis int) error {
	_, err := v.exec("swipe", fmt.Sprintf(" %d %d %d %d %d", x1, y1, x2, y2, durationMillis))
	return err
}

func (v *Vdisplay) DestroyWithError() error {
	v.hidePreview(true)
	_, err := v.exec("destroy", "")
	if v != nil {
		if v.unregisterFrame != nil {
			v.unregisterFrame()
		}
		if v.unregisterNodes != nil {
			v.unregisterNodes()
		}
		ownedDisplays.CompareAndDelete(v.id, v)
	}
	return err
}

func (v *Vdisplay) Destroy() {
	v.DestroyWithError()
}
