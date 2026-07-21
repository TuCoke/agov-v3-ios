package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os/exec"
)

// 视频:AutoGo 1.16.2 的 core H.264 被作者关闭,改为在设备本地直接跑
// /system/bin/screenrecord 出 H.264(Annex-B)裸流,进程内读取(不经 adb 管道),
// 按 NAL 边界切分后走 WS 二进制帧 [0x00] 发出。经活化器运行,有屏幕捕获权限。

func (a *Agent) startVideo() {
	a.mu.Lock()
	if a.encoding {
		a.mu.Unlock()
		return
	}
	a.encoding = true
	a.mu.Unlock()
	log.Printf("开始投屏(本地 screenrecord H.264)")
	go a.videoLoop()
}

func (a *Agent) stopVideo() {
	a.mu.Lock()
	a.encoding = false
	cmd := a.videoCmd
	a.videoCmd = nil
	a.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	log.Printf("停止投屏")
}

func (a *Agent) videoLoop() {
	// 缩到短边 ~720,保持比例、偶数
	sw, sh := a.width, a.height
	if sw > 720 {
		sh = sh * 720 / sw
		sw = 720
	}
	sw -= sw % 2
	sh -= sh % 2
	size := fmt.Sprintf("%dx%d", sw, sh)

	for a.isEncoding() {
		cmd := exec.Command("/system/bin/screenrecord",
			"--output-format=h264", "--size", size, "--bit-rate", "6000000",
			"--time-limit", "180", "-")
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			log.Printf("screenrecord 管道失败: %v", err)
			return
		}
		if err := cmd.Start(); err != nil {
			log.Printf("screenrecord 启动失败: %v", err)
			return
		}
		a.mu.Lock()
		a.videoCmd = cmd
		a.mu.Unlock()

		a.pumpH264(stdout) // 阻塞到进程结束(180s 上限或被 kill)
		_ = cmd.Wait()
	}
}

// pumpH264 按 NAL 边界切分,整 NAL 发出,避免跨 WS 消息切断。
func (a *Agent) pumpH264(r io.Reader) {
	br := bufio.NewReaderSize(r, 1<<20)
	buf := make([]byte, 0, 1<<20)
	tmp := make([]byte, 64*1024)
	started := false
	for a.isEncoding() {
		n, err := br.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
			if !started {
				if i := firstStartCode(buf); i >= 0 {
					buf = buf[i:]
					started = true
				} else if len(buf) > 1<<20 {
					buf = buf[:0]
				}
			}
			if started {
				if b := lastBoundary(buf); b > 0 {
					a.sendBinary(BinVideo, buf[:b])
					rem := make([]byte, len(buf)-b)
					copy(rem, buf[b:])
					buf = rem
				}
			}
		}
		if err != nil {
			return
		}
	}
}

func findSC(b []byte, from int) int {
	for i := from; i+2 < len(b); i++ {
		if b[i] == 0 && b[i+1] == 0 && b[i+2] == 1 {
			return i
		}
	}
	return -1
}

func firstStartCode(b []byte) int {
	i := findSC(b, 0)
	if i < 0 {
		return -1
	}
	if i > 0 && b[i-1] == 0 {
		return i - 1
	}
	return i
}

func lastBoundary(b []byte) int {
	last := -1
	for i := 0; ; {
		j := findSC(b, i)
		if j < 0 {
			break
		}
		last = j
		i = j + 3
	}
	if last <= 0 {
		return 0
	}
	if b[last-1] == 0 {
		return last - 1
	}
	return last
}
