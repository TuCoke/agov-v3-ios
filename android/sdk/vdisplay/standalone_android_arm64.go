//go:build android

package vdisplay

import (
	"bufio"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"gomaton.dev/sdk/apkctl"
	"gomaton.dev/sdk/internal/bridge"
)

//go:embed native/helper.dex
var previewHelper []byte

type standalonePreview struct{ cancel context.CancelFunc }

// Fullscreen belongs to one preview within this script. Closing an older
// renderer must never clear the newer renderer's claim.
var fullscreenPreview atomic.Pointer[standalonePreview]

func (n *standalonePreview) close() { n.cancel(); fullscreenPreview.CompareAndSwap(n, nil) }

func (v *Vdisplay) openStandalone() (*standalonePreview, error) {
	dir, err := os.MkdirTemp("/data/local/tmp", "agov-preview-")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	started := false
	defer func() {
		if !started {
			cancel()
			os.RemoveAll(dir)
		}
	}()
	dex := filepath.Join(dir, "utils.dex")
	if err = bridge.WriteFrameworkDex(dex); err != nil {
		return nil, err
	}
	if err = os.WriteFile(filepath.Join(dir, "helper.dex"), previewHelper, 0400); err != nil {
		return nil, err
	}
	input, err := openDisplayInput(ctx, dir, v.id)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "/system/bin/app_process", "-Djava.class.path="+dex+":"+filepath.Join(dir, "helper.dex"), "/", "com.autogov.utils.DisplayPreviewMain", strconv.Itoa(v.id))
	stderr := &previewStderr{out: os.Stderr}
	cmd.Stderr = stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	frames, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	ready := make(chan error, 1)
	n := &standalonePreview{cancel: cancel}
	go func() {
		scanner := bufio.NewScanner(out)
		running := false
		dropGesture := false
		for scanner.Scan() {
			line := scanner.Text()
			switch line {
			case "preview-exclusive 1":
				if ctx.Err() == nil {
					fullscreenPreview.Store(n)
				}
				continue
			case "preview-exclusive 0":
				fullscreenPreview.CompareAndSwap(n, nil)
				continue
			}
			if line == "AGOV_NATIVE_BACKEND_READY" && !running {
				running = true
				ready <- nil
				continue
			}
			var a, x, y int
			if _, e := fmt.Sscanf(line, "pointer %d %d %d", &a, &x, &y); e == nil && a >= 0 && a <= 3 {
				p := &v.preview
				p.mu.Lock()
				cb := p.touch
				active := p.native == n
				p.mu.Unlock()
				if !active {
					continue
				}
				if cb != nil {
					cb(x, y, a, v.id)
					continue
				}
				if a == 0 {
					dropGesture = false
				}
				if dropGesture {
					continue
				}
				var inputErr error
				if input != nil {
					inputErr = input(a, x, y)
				} else {
					_, inputErr = v.exec("touch", fmt.Sprintf(" %s %d %d", []string{"d", "u", "m", "c"}[a], x, y))
				}
				if inputErr != nil {
					log.Printf("preview input (display %d): %v", v.id, inputErr)
					dropGesture = true
				}
			}
		}
		n.close()
		frames.Close()
		e := cmd.Wait()
		stderr.flush()
		if !running {
			ready <- fmt.Errorf("renderer exited before initialization: %v", e)
		}
		p := &v.preview
		p.mu.Lock()
		if p.native == n {
			p.native = nil
		}
		p.mu.Unlock()
		os.RemoveAll(dir)
	}()
	select {
	case err = <-ready:
	case <-time.After(8 * time.Second):
		err = errors.New("renderer startup timed out")
	}
	if err != nil {
		return nil, err
	}
	started = true
	go v.sendPreviewControls(ctx, n, frames)
	return n, nil
}

func (v *Vdisplay) sendPreviewControls(ctx context.Context, n *standalonePreview, pipe io.WriteCloser) {
	defer n.close()
	writer := bufio.NewWriterSize(pipe, 32768)
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	var prev apkctl.PreviewConfig
	var oldRotation bool
	var sentSize uint64
	visible := true
	first := true
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		p := &v.preview
		p.mu.Lock()
		percent, revision := p.percent, p.sizeRevision
		config, rotated, active, positionSet := p.config, p.rotated, p.native == n, p.positionSet
		p.mu.Unlock()
		if !active {
			return
		}
		owner := fullscreenPreview.Load()
		show := owner == nil || owner == n
		if visible != show {
			if err := binary.Write(writer, binary.BigEndian, int32(-2)); err != nil {
				return
			}
			if err := binary.Write(writer, binary.BigEndian, show); err != nil {
				return
			}
			if writer.Flush() != nil {
				return
			}
			visible = show
		}

		if first || prev != config || rotated != oldRotation {
			title := config.Title
			if title == "" {
				title = fmt.Sprintf("Display %d", v.id)
			}
			if len(title) > 65536 {
				return
			}
			binary.Write(writer, binary.BigEndian, int32(-1))
			binary.Write(writer, binary.BigEndian, int32(len(title)))
			writer.WriteString(title)
			rotation := 0
			if rotated {
				rotation = 1
			}
			x, y := config.X, config.Y
			if x == 0 && y == 0 && !positionSet {
				x, y = 50, 150
			}
			for _, i := range []int{x, y, config.Width, config.Height, rotation} {
				binary.Write(writer, binary.BigEndian, int32(i))
			}
			if writer.Flush() != nil {
				return
			}
			first = false
			prev = config
			oldRotation = rotated
		}
		if revision != sentSize {
			if binary.Write(writer, binary.BigEndian, int32(-3)) != nil || binary.Write(writer, binary.BigEndian, int32(percent)) != nil || writer.Flush() != nil {
				return
			}
			sentSize = revision
		}

	}
}

// The optional MIUI input worker loads only the SDK dex, copied and verified
// inside a root-private directory. Its only command stream is its parent's pipe.
func openDisplayInput(ctx context.Context, dir string, id int) (func(int, int, int) error, error) {
	if os.Getenv("AGOV_PREVIEW_ROOT_INPUT") != "1" {
		return nil, nil
	}
	dex := filepath.Join(dir, "utils.dex")
	data, err := os.ReadFile(dex)
	if err != nil {
		return nil, err
	}
	script := fmt.Sprintf("set -e; umask 077; d=$(mktemp -d /data/local/agov-input.XXXXXXXX); trap 'rm -f \"$d/utils.dex\"; rmdir \"$d\"' EXIT; cat %s > \"$d/utils.dex\"; cd \"$d\"; echo '%x  utils.dex' | sha256sum -c - >/dev/null; chmod 400 utils.dex; /system/bin/app_process -Djava.class.path=\"$d/utils.dex\" / com.autogov.utils.PreviewInput %d", dex, sha256.Sum256(data), id)
	cmd := exec.Command("su", "-c", script)
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	go func() { <-ctx.Done(); stdin.Close() }()
	lines := make(chan string, 1)
	go func() {
		defer close(lines)
		scan := bufio.NewScanner(out)
		for scan.Scan() {
			select {
			case lines <- strings.TrimSpace(scan.Text()):
			case <-ctx.Done():
			}
		}
		cmd.Wait()
	}()
	await := func(expect string) error {
		select {
		case s := <-lines:
			if s != expect {
				return fmt.Errorf("display %d input: expected %s, got %q", id, expect, s)
			}
			return nil
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(4 * time.Second):
			return errors.New("display input timeout")
		}
	}
	if err = await("ready"); err != nil {
		return nil, err
	}
	return func(a, x, y int) error {
		if _, e := fmt.Fprintf(stdin, "%d %d %d\n", a, x, y); e != nil {
			return e
		}
		return await("ok")
	}, nil
}

func (v *Vdisplay) authorizedTap(x, y int, denied error) error {
	if os.Getenv("AGOV_PREVIEW_ROOT_INPUT") != "1" {
		return denied
	}
	dir, err := os.MkdirTemp("/data/local/tmp", "agov-display-input-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := bridge.WriteFrameworkDex(filepath.Join(dir, "utils.dex")); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	inject, err := openDisplayInput(ctx, dir, v.id)
	if err != nil {
		return err
	}
	if err = inject(0, x, y); err != nil {
		return err
	}
	return inject(1, x, y)
}
