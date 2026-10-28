// hid.go:CoreDevice UniversalHID 的报文构造。
//
// 这是本后端最核心、可完全自研的部分:iOS 17+ 的 dtuhidd 守护通过 RemoteXPC 接收原始 HID 报文,
// 我们按其字节格式拼好报文即可注入触摸/按键——不装任何 app、无横幅。
// 字节格式参考 pymobiledevice3 remote/core_device/hid_service.py 的实测标注,由我们自己用标准库实现。
package coredevice

import (
	"encoding/binary"
	"time"
)

// HID 报文 ID(每种表面第一字节)。
const (
	reportIDDigitizer   = 0x13 // 手势/指针表面(19 字节,动光标)
	reportIDTouchscreen = 0x09 // mainTouchscreen(58 字节,真触摸)
	reportIDKeyboard    = 0x01 // 虚拟键盘(39 字节)
)

// 触摸状态(mainTouchscreen 报文第 4 字节)。
const (
	touchStateContact = 0xC2 // 按下/保持在此位置
	touchStateRelease = 0x02 // 抬起
)

// 设备上静态注册的 HID 表面 _ServiceID。
const (
	ServiceIDMainTouchscreen uint64 = 257  // 0x101 真数字化仪(58 字节 rid=0x09)
	ServiceIDTouchGesture    uint64 = 1281 // 0x501 触控板式指针(19 字节 rid=0x13)
)

// hidTimestamp 返回 48 位单调时间戳(dtuhidd 只关心单调性和帧间差)。
func hidTimestamp() uint64 {
	return uint64(time.Now().UnixNano()) & ((1 << 48) - 1)
}

// putUint48LE 把 48 位值按小端写进 6 字节。
func putUint48LE(dst []byte, v uint64) {
	_ = dst[5]
	dst[0] = byte(v)
	dst[1] = byte(v >> 8)
	dst[2] = byte(v >> 16)
	dst[3] = byte(v >> 24)
	dst[4] = byte(v >> 32)
	dst[5] = byte(v >> 40)
}

// buildTouchscreenReport 拼 58 字节 mainTouchscreen 报文。
// 布局:[0x09,0x01,0x05,state] + u16LE(x) + u16LE(y) + 32×0 + [0x02,0,0,0] + ts(6) + 8×0。
func buildTouchscreenReport(state int, x, y int, ts uint64) []byte {
	r := make([]byte, 58)
	r[0] = reportIDTouchscreen
	r[1] = 0x01
	r[2] = 0x05
	r[3] = byte(state)
	binary.LittleEndian.PutUint16(r[4:6], uint16(x))
	binary.LittleEndian.PutUint16(r[6:8], uint16(y))
	// r[8:40] 全 0(保留)
	r[40] = 0x02 // r[41:44] 全 0
	putUint48LE(r[44:50], ts)
	// r[50:58] 全 0(保留)
	return r
}

// buildDigitizerReport 拼 19 字节手势/指针报文(移动可见光标)。
// 布局:[0x13] + i32LE(x) + i32LE(y) + [0,0] + ts(6) + [0,0]。
func buildDigitizerReport(x, y int, ts uint64) []byte {
	r := make([]byte, 19)
	r[0] = reportIDDigitizer
	binary.LittleEndian.PutUint32(r[1:5], uint32(int32(x)))
	binary.LittleEndian.PutUint32(r[5:9], uint32(int32(y)))
	// r[9:11] 0
	putUint48LE(r[11:17], ts)
	// r[17:19] 0
	return r
}

// buildKeyboardReport 拼 39 字节虚拟键盘报文。usages 是当前按住的全部 HID 键码集合(增量式:每次覆盖)。
// 布局:[0x01] + bitmap(30) + ts(6) + [0,0];bit u%8 of bitmap[u/8] 置位表示 usage u 按下。
func buildKeyboardReport(usages []int, ts uint64) []byte {
	r := make([]byte, 39)
	r[0] = reportIDKeyboard
	bitmap := r[1:31]
	for _, u := range usages {
		if u >= 0 && u < 240 {
			bitmap[u/8] |= 1 << (uint(u) % 8)
		}
	}
	putUint48LE(r[31:37], ts)
	// r[37:39] 0
	return r
}
