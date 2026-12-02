package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
)

// ---- 节点助手(对标 AutoGo):本地起 HTTP server,浏览器里看设备控件树 + 截图,点击定位节点。
// 数据全走 adb(和编译部署同一条路):uiautomator dump 取控件树、screencap 取截图。
// 不需要先部署/运行脚本,随手看当前界面的节点。

// listenFree 从 8801 起找一个空闲端口监听;都占用则交给 OS 挑。
func listenFree() (net.Listener, string) {
	for p := 8801; p <= 8810; p++ {
		addr := fmt.Sprintf("127.0.0.1:%d", p)
		if ln, err := net.Listen("tcp", addr); err == nil {
			return ln, addr
		}
	}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	return ln, ln.Addr().String()
}

// cmdNodes 起节点助手服务并打开浏览器;进程阻塞直到被停止。
func cmdNodes(e env, args []string) error {
	o := parseOpts(args)
	if err := ensureDevice(e, o.serial); err != nil {
		return err
	}
	resolveSerial(e, &o) // 锁定唯一在线设备(或 -s 指定)
	adb := e.adb

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(nodesHTML))
	})
	// /screen.png?device= —— adb 截屏,PNG 原样返回。
	mux.HandleFunc("/screen.png", func(w http.ResponseWriter, r *http.Request) {
		dev := devOr(r, o.serial)
		png, err := adbBytes(adb, dev, "exec-out", "screencap", "-p")
		if err != nil {
			http.Error(w, "screencap 失败: "+err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(png)
	})
	// /tree.json?device= —— adb uiautomator dump,XML → 嵌套 JSON。
	mux.HandleFunc("/tree.json", func(w http.ResponseWriter, r *http.Request) {
		dev := devOr(r, o.serial)
		const p = "/sdcard/agov_ui.xml"
		if _, err := adbBytes(adb, dev, "shell", "uiautomator", "dump", p); err != nil {
			http.Error(w, "uiautomator dump 失败: "+err.Error()+hintUiAutomation(err.Error()), 500)
			return
		}
		xmlData, err := adbBytes(adb, dev, "exec-out", "cat", p)
		if err != nil {
			http.Error(w, "读取控件树失败: "+err.Error(), 500)
			return
		}
		root, err := parseUIDump(xmlData)
		if err != nil {
			http.Error(w, "解析控件树失败: "+err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(root)
	})

	ln, addr := listenFree() // 8801 起找空闲端口,避开别的占用(如 AutoGo 的节点助手)
	url := "http://" + addr + "/?device=" + o.serial
	fmt.Println("== 节点助手已启动:", url)
	fmt.Println("   浏览器里:左边点截图定位控件,右边看属性 + 生成 uiacc 选择器;停止本进程即关闭。")
	go openBrowser(url)
	return http.Serve(ln, mux)
}

func devOr(r *http.Request, def string) string {
	if d := r.URL.Query().Get("device"); d != "" {
		return d
	}
	return def
}

// adbBytes 跑一条 adb 命令(带 -s 序列号),返回 stdout 字节。
func adbBytes(adb, serial string, args ...string) ([]byte, error) {
	full := args
	if serial != "" {
		full = append([]string{"-s", serial}, args...)
	}
	cmd := backgroundCommand(adb, full...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		msg := errb.String()
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("%s", msg)
	}
	return out.Bytes(), nil
}

// inspNode 一个控件节点:属性表 + 子节点(直接映射 uiautomator dump 的 <node>)。
type inspNode struct {
	Attrs    map[string]string `json:"attrs"`
	Children []*inspNode       `json:"children,omitempty"`
}

// parseUIDump 把 uiautomator dump 的 XML 解析成嵌套节点树。
func parseUIDump(xmlData []byte) (*inspNode, error) {
	dec := xml.NewDecoder(bytes.NewReader(xmlData))
	root := &inspNode{Attrs: map[string]string{}}
	stack := []*inspNode{root}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local == "node" {
				n := &inspNode{Attrs: map[string]string{}}
				for _, a := range t.Attr {
					n.Attrs[a.Name.Local] = a.Value
				}
				parent := stack[len(stack)-1]
				parent.Children = append(parent.Children, n)
				stack = append(stack, n)
			}
		case xml.EndElement:
			if t.Name.Local == "node" && len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	return root, nil
}

// openBrowser 打开默认浏览器(跨平台)。
func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = backgroundCommand("cmd", "/c", "start", "", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

// hintUiAutomation 认出"槽位被别人占着"这一类失败,补一句能照做的下一步。
//
// UiAutomation 全系统【只有一个连接槽】。设备上只要有东西连着它 —— 我们自己的
// agent(它的 utils 桥常驻持有)、scrcpy、另一个 uiautomator、某些录屏工具 ——
// 这里的 `uiautomator dump` 就拿不到,报的还是一句不知所云的 Java 异常。
//
// 不补这句的话,用户看到的是 "ERROR: could not get idle state" 之类的原文,
// 完全猜不到该去停掉什么。空字符串表示"这不是槽位冲突",不乱加提示。
func hintUiAutomation(msg string) string {
	for _, k := range []string{
		"UiAutomation", "uiautomation",
		"could not get idle", "Could not get idle",
		"already registered", "AccessibilityService",
	} {
		if strings.Contains(msg, k) {
			return "\n\n多半是设备上已经有程序占着 UiAutomation(全系统只有一个槽位),常见是:\n" +
				"  · 正在运行的 agent(它的桥会一直持有)—— 先停掉再看控件树\n" +
				"  · scrcpy / 另一个 uiautomator / 录屏工具\n" +
				"停掉之后重新点一次即可;要确认是谁占着,可以跑 adb shell dumpsys accessibility。"
		}
	}
	return ""
}
