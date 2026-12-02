package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/motion"
	"gomaton.dev/sdk/uiacc"
	"gomaton.dev/sdk/vdisplay"
	"image"
	"image/png"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const page = `<!doctype html><meta name="viewport" content="width=device-width,initial-scale=1"><style>body{background:#204060;color:white;height:300vh}button{padding:20px}</style><a style="display:inline-block;padding:20px;background:#157" href="/clicked">SDK test button</a><div>Browser scroll test</div><script>function report(v){fetch('/event/'+v)}report('loaded');addEventListener('scroll',()=>{if(scrollY>50)report('scrolled')},{passive:true})</script>`

func run() error {
	primary := flag.Bool("main-screen", false, "run browser integration checks on display 0")
	preview := flag.Bool("preview", false, "show the browser on the main screen until interrupted")
	flag.Parse()
	events := make(chan string, 32)
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/clicked" {
			events <- "clicked"
		}
		if strings.HasPrefix(r.URL.Path, "/event/") {
			select {
			case events <- strings.TrimPrefix(r.URL.Path, "/event/"):
			default:
			}
			w.WriteHeader(204)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page)
	})
	server := http.Server{Handler: mux}
	go server.Serve(listener)
	defer server.Close()
	wait := func(name string) bool {
		timer := time.NewTimer(12 * time.Second)
		defer timer.Stop()
		for {
			select {
			case e := <-events:
				if e == name {
					return true
				}
			case <-timer.C:
				return false
			}
		}
	}
	var d *vdisplay.Vdisplay
	id := 0
	if !*primary {
		var err error
		d, err = vdisplay.CreateWithError(1080, 1920, 320)
		if err != nil {
			return err
		}
		defer d.Destroy()
		id = d.GetDisplayId()
	}
	fmt.Println("display", id)
	w, h, dpi, _ := device.GetDisplayInfo(id)
	if w <= 0 || h <= 0 || (!*primary && (w != 1080 || h != 1920 || dpi != 320)) {
		return fmt.Errorf("invalid geometry %dx%d dpi %d", w, h, dpi)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/system/bin/am", "start", "-W", "--display", strconv.Itoa(id), "-f", "0x18000000", "-a", "android.intent.action.VIEW", "-d", "http://"+listener.Addr().String()+"/", "-p", "com.android.browser")
	out, err := cmd.CombinedOutput()
	fmt.Println(strings.TrimSpace(string(out)))
	if err != nil {
		return err
	}
	if !wait("loaded") {
		if d == nil {
			return fmt.Errorf("main screen browser did not load page")
		}
		nodes, e := d.Nodes()
		fmt.Println("browser snapshot", len(nodes), e)
		for _, n := range nodes {
			if n.Visible && n.Text != "" {
				fmt.Printf("visible %q %q\n", n.Pkg, n.Text)
			}
		}
		return fmt.Errorf("browser did not load test page")
	}
	fmt.Println("PASS local page loaded")
	if *preview && d != nil {
		stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer cancel()
		d.ShowPreviewWindow(false)
		fmt.Println("Preview requested for display", id)
		<-stop.Done()
		return nil
	}
	var button *uiacc.UiObject
	for _, query := range []*uiacc.Uiacc{uiacc.New(id).Text("SDK test button"), uiacc.New(id).Desc("SDK test button")} {
		button = query.WaitFor(3000)
		if button != nil {
			break
		}
	}
	if button == nil {
		return fmt.Errorf("button not in browser node tree")
	}
	bounds := button.GetBounds()
	fmt.Printf("node %s %s clickable=%t bounds=%+v\n", button.GetPackageName(), button.GetClassName(), button.GetClickable(), bounds)
	matched := true
	if *primary {
		time.Sleep(time.Second)
		shot := images.CaptureScreen(0, 0, 0, 0, id)
		if shot == nil || shot.Bounds().Dx() != w || shot.Bounds().Dy() != h {
			return fmt.Errorf("main screenshot geometry mismatch")
		}
		fmt.Println("PASS main screenshot", shot.Bounds())
		rect := image.Rect(bounds.Left, bounds.Top, bounds.Right, bounds.Bottom).Intersect(shot.Bounds())
		if rect.Empty() {
			return fmt.Errorf("empty button bounds")
		}
		var template bytes.Buffer
		if err := png.Encode(&template, shot.SubImage(rect)); err != nil {
			return err
		}
		data := template.Bytes()
		crop := shot.SubImage(rect.Inset(-12).Intersect(shot.Bounds())).(*image.NRGBA)
		sx, sy := images.FindImageFromImage(crop, &data, false, false, 1)
		fmt.Println("same-frame exact match offsets", sx, sy)
		x, y := images.FindImage(max(0, rect.Min.X-12), max(0, rect.Min.Y-12), min(w, rect.Max.X+12), min(h, rect.Max.Y+12), &data, false, false, 0.98, id)
		fmt.Println("main template found", x, y, "expected", rect.Min)
		if x != rect.Min.X || y != rect.Min.Y {
			matched = false
		}
	}
	if err := motion.ClickWithError(bounds.CenterX, bounds.CenterY, 0, id); err != nil {
		fmt.Println("coordinate input error:", err)
	}
	clicked := wait("clicked")
	if !clicked {
		fmt.Println("FAIL coordinate click; checking accessibility action separately")
		target := button
		for depth := 0; depth < 8 && target != nil && !target.GetClickable(); depth++ {
			target = target.GetParent()
		}
		if target != nil {
			fmt.Println("clickable node action:", target.Click())
		}
		clicked = wait("clicked")
	}
	fmt.Println("browser link navigation observed:", clicked)
	motion.Swipe(500, 1300, 500, 550, 300, 0, id)
	scrolled := wait("scrolled")
	fmt.Println("browser scroll observed:", scrolled)
	frame := images.CaptureScreen(0, 0, 0, 0, id)
	if frame == nil || frame.Bounds().Dx() != w || frame.Bounds().Dy() != h {
		return fmt.Errorf("capture geometry mismatch")
	}
	first := frame.NRGBAAt(0, 0)
	for y := 0; y < h; y += 8 {
		for x := 0; x < w; x += 8 {
			if frame.NRGBAAt(x, y) != first {
				fmt.Println("PASS nonuniform frame", frame.Bounds())
				if !matched || !clicked || !scrolled {
					return fmt.Errorf("incomplete browser checks: match=%v click=%v scroll=%v", matched, clicked, scrolled)
				}
				return nil
			}
		}
	}
	return fmt.Errorf("uniform frame")
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
