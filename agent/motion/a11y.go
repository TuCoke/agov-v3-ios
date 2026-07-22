package motion

import (
	"bufio"
	"net"
	"strconv"
	"time"
)

// a11y 免 root 注入通路:把一笔手势发给 AutoAgent 的 A11yService 本地桥(127.0.0.1:9099),
// 由无障碍 dispatchGesture 真正注入。用于 HyperOS 等 /dev/input + input 都被封的无 root 机。
// 连不上(桥没起=无障碍没开/没装壳)→ 返回 false,调用方回退 `input` 命令。
const a11yAddr = "127.0.0.1:9099"

// a11yGesture 发一笔手势。path="x1,y1 x2,y2 ..."(绝对像素);durMs=时长。返回服务是否成功提交。
func a11yGesture(path string, durMs int) bool {
	c, err := net.DialTimeout("tcp", a11yAddr, 250*time.Millisecond)
	if err != nil {
		return false
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(1500 * time.Millisecond))
	if _, err := c.Write([]byte(strconv.Itoa(durMs) + " " + path + "\n")); err != nil {
		return false
	}
	line, err := bufio.NewReader(c).ReadString('\n')
	if err != nil {
		return false
	}
	// 去尾部空白比较
	for len(line) > 0 && (line[len(line)-1] == '\n' || line[len(line)-1] == '\r' || line[len(line)-1] == ' ') {
		line = line[:len(line)-1]
	}
	return line == "ok"
}

// a11yTap 绝对像素点击(单点手势)。
func a11yTap(x, y int) bool {
	return a11yGesture(strconv.Itoa(x)+","+strconv.Itoa(y), 50)
}

// a11ySwipe 绝对像素两点滑动。
func a11ySwipe(x1, y1, x2, y2, durMs int) bool {
	if durMs <= 0 {
		durMs = 300
	}
	return a11yGesture(strconv.Itoa(x1)+","+strconv.Itoa(y1)+" "+strconv.Itoa(x2)+","+strconv.Itoa(y2), durMs)
}
