package hub

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	proto "autogov1/v2/protocol"
)

// 设备内核（2026-11 起）对非输入帧命令强制要求：请求标识 + 当前连接代次。
// 缺任何一个都会被直接 rejected，日志是「动作必须携带请求标识和当前连接代次」。
// 结果就是投屏/截图这类"只发一条、不看回执"的内部命令全部失效 —— 信令 connected，
// 但没有画面（video_start 被拒，采集压根没开）。
//
// 所有内部下发都必须走这里，别再用 conn.WriteJSON 裸发。
func newCmdID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "srv0000000000000000"
	}
	return "srv" + hex.EncodeToString(b[:])
}

// writeDeviceCmd 补齐 Type/ID/SessionID 后下发一条设备命令。
func writeDeviceCmd(conn *SafeConn, sessionID string, cmd proto.Cmd) error {
	if conn == nil {
		return fmt.Errorf("设备连接不可用")
	}
	cmd.Type = "cmd"
	if cmd.ID == "" {
		cmd.ID = newCmdID()
	}
	if cmd.SessionID == "" {
		cmd.SessionID = sessionID
	}
	return conn.WriteJSONTimeout(&cmd, deviceWriteTimeout)
}
