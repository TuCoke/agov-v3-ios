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
	"gomaton.dev/sdk/internal/inputdevice"
	"gomaton.dev/sdk/uiacc"
)

const (
	ActionDown   = 0
	ActionUp     = 1
	ActionMove   = 2
	ActionCancel = 3
)

// Vdisplay is an owned secondary display tied to a bridge session.
type Vdisplay struct {
	preview                   previewState
	id, handle                int
	sourceWidth, sourceHeight int
	generation                uint32
	unregisterFrame           func()
	unregisterNodes           func()
}

var ownedDisplays sync.Map

// Serialize task lookup and movement across displays owned by one script.
var taskOperations sync.Mutex

type VdisplayInfo struct {
	DisplayId  int
	TopPackage string
}

// GetList enumerates live SDK displays, including displays owned by other scripts.
func GetList() []VdisplayInfo {
	if reply, ok := bridge.Exec("vdisplay.info"); ok {
		var result []VdisplayInfo
		if json.Unmarshal([]byte(strings.TrimPrefix(reply, "ok ")), &result) == nil {
			complete := true
			for _, item := range result {
				if item.TopPackage == "" {
					complete = false
					break
				}
			}
			if complete {
				return result
			}
		}
	}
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
	display, err := CreateWithError(width, height, dpi)
	if err != nil {
		log.Print(err)
	}
	return display
}

func CreateWithError(width, height, dpi int) (*Vdisplay, error) {
	reply, generation, ok := bridge.ExecAt(fmt.Sprintf("vdisplay.create %d %d %d", width, height, dpi), 0)
	if !ok {
		return nil, commandError("create", reply)
	}
	display := &Vdisplay{generation: generation, sourceWidth: width, sourceHeight: height}
	count, err := fmt.Sscanf(reply, "ok %d %d", &display.handle, &display.id)
	if err != nil || count != 2 || display.id <= 0 || display.handle <= 0 || generation == 0 {
		return nil, fmt.Errorf("vdisplay: invalid creation reply %q", reply)
	}
	display.unregisterFrame = frame.RegisterDisplay(display.id, display.captureRaw)
	display.unregisterNodes = bridge.RegisterDisplay(display.id, display.handle, generation)
	inputdevice.Prepare(display.id, generation)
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
	switch operation {
	case "touch", "tap", "swipe", "swipe2", "key", "launch", "resize", "rotate", "destroy":
		defer frame.Invalidate(v.id)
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
	pkg, component, explicit := strings.Cut(target, "/")
	if pkg == "" || explicit && (component == "" || strings.Contains(component, "/")) {
		return fmt.Errorf("vdisplay: invalid app component %q", target)
	}
	taskOperations.Lock()
	defer taskOperations.Unlock()
	if v == nil || Lookup(v.id) != v {
		return fmt.Errorf("vdisplay: invalid display handle")
	}
	if _, err := v.exec("info", ""); err != nil {
		return err
	}
	moved, err := reuseAppTask(v.id, pkg)
	if moved || err != nil {
		return err
	}
	_, err = v.exec("launch", " "+target)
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

// Only standalone tasks can be moved as a unit. Moving a split-screen
// container would take unrelated applications along with it.
type appTask struct {
	id, display int
}

func findAppTask(list, user, pkg string, preferred, requiredID int) (appTask, bool, error) {
	root, display := -1, -1
	standard, owner := false, ""
	headers, unsafeMatch := 0, false
	best, rank := appTask{}, -1
	for _, line := range strings.Split(list, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch {
		case fields[0] == "RootTask" || fields[0] == "Stack":
			root, display, standard, owner = -1, -1, false, ""
			for _, f := range fields[1:] {
				k, v, _ := strings.Cut(f, "=")
				switch k {
				case "id":
					root, _ = strconv.Atoi(v)
				case "displayId":
					display, _ = strconv.Atoi(v)
				case "userId":
					owner = v
				}
			}
			if root > 0 && display >= 0 {
				headers++
			}
		case strings.HasPrefix(fields[0], "configuration="):
			standard = strings.Contains(line, "mActivityType=standard ") || strings.Contains(line, "mActivityType=standard}")
		case strings.HasPrefix(fields[0], "taskId="):
			if !strings.HasPrefix(fields[1], pkg+"/") && !strings.Contains(line, "topActivity=ComponentInfo{"+pkg+"/") {
				continue
			}
			taskOwner := owner
			visible := false
			for _, f := range fields[2:] {
				if v, ok := strings.CutPrefix(f, "userId="); ok {
					taskOwner = v
				}
				if f == "visible=true" {
					visible = true
				}
			}
			if taskOwner != "" && taskOwner != user {
				continue
			}
			id, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(fields[0], "taskId="), ":"))
			if requiredID > 0 && id != requiredID {
				continue
			}
			if err != nil || !strings.HasPrefix(fields[1], pkg+"/") || taskOwner == "" || !standard || id != root || display < 0 {
				unsafeMatch = true
				continue
			}
			score := 0
			if visible {
				score++
			}
			if display == preferred {
				score += 2
			}
			if score > rank {
				best, rank = appTask{id, display}, score
			}
		}
	}
	if rank >= 0 {
		return best, true, nil
	}
	if headers == 0 || unsafeMatch {
		return appTask{}, false, fmt.Errorf("cannot safely identify standalone task for %s", pkg)
	}
	return appTask{}, false, nil
}

func reuseAppTask(display int, pkg string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	am := func(args ...string) (string, error) {
		b, err := exec.CommandContext(ctx, "/system/bin/am", args...).CombinedOutput()
		out := strings.TrimSpace(string(b))
		if err != nil {
			return "", fmt.Errorf("am %s: %w (%s)", args[0], err, out)
		}
		return out, nil
	}
	user, err := am("get-current-user")
	if err != nil {
		return false, err
	}
	if _, err = strconv.Atoi(user); err != nil {
		return false, fmt.Errorf("invalid current Android user %q", user)
	}
	lookup := func(requiredID int) (appTask, bool, error) {
		list, err := am("stack", "list")
		if err != nil {
			return appTask{}, false, err
		}
		return findAppTask(list, user, pkg, display, requiredID)
	}
	task, found, err := lookup(-1)
	if err != nil || !found {
		return false, err
	}
	if task.display == display {
		return true, nil
	}
	out, err := am("display", "move-stack", strconv.Itoa(task.id), strconv.Itoa(display))
	if err != nil {
		return false, err
	}
	for {
		current, ok, err := lookup(task.id)
		if err != nil {
			return false, err
		}
		if ok && current.display == display {
			return true, nil
		}
		select {
		case <-ctx.Done():
			return false, fmt.Errorf("task %d move to display %d unconfirmed: %s", task.id, display, out)
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// Capture returns the latest frame, or an error before the first frame.
func (v *Vdisplay) Capture() (*image.NRGBA, error) {
	if v == nil || Lookup(v.id) != v {
		return nil, fmt.Errorf("vdisplay: invalid handle")
	}
	im := frame.Screen(v.id)
	if im == nil {
		return nil, fmt.Errorf("vdisplay: no frame available for this display")
	}
	return im, nil
}

func (v *Vdisplay) captureRaw() (*image.NRGBA, error) {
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
	if handled, ok := inputdevice.Swipe(v.GetDisplayId(), x, y, x, y, 20, 0, false); handled {
		if !ok {
			return fmt.Errorf("vdisplay: native click failed")
		}
		return nil
	}
	_, err := v.exec("tap", fmt.Sprintf(" %d %d", x, y))
	if err != nil && (err.Error() == "vdisplay tap: authorized display tap required" || strings.HasSuffix(err.Error(), fmt.Sprintf("touch injection denied and no accessible click on display %d", v.GetDisplayId())) || strings.HasPrefix(err.Error(), "vdisplay tap: no_uiautomation ")) {
		return v.authorizedTap(x, y, err)
	}
	return err
}

// Swipe performs a single-finger gesture in this display's pixel coordinates.
func (v *Vdisplay) Swipe(x1, y1, x2, y2, durationMillis int) error {
	if durationMillis <= 0 {
		durationMillis = 300
	}
	if handled, ok := inputdevice.Swipe(v.GetDisplayId(), x1, y1, x2, y2, durationMillis, 0, false); handled {
		if !ok {
			return fmt.Errorf("vdisplay: native swipe failed")
		}
		return nil
	}
	_, err := v.exec("swipe", fmt.Sprintf(" %d %d %d %d %d", x1, y1, x2, y2, durationMillis))
	return err
}

func (v *Vdisplay) DestroyWithError() error {
	taskOperations.Lock()
	defer taskOperations.Unlock()
	v.hidePreview(true)
	_, err := v.exec("destroy", "")
	if v != nil {
		inputdevice.Release(v.id)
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
