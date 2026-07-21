package main

// 与 server/protocol.go 对应的最小消息定义(两个模块,各自持一份)。

const (
	BinVideo     byte = 0x00
	BinThumbnail byte = 0x01
)

// registerMsg / heartbeatMsg / resultMsg 都是 Agent -> Server 的上行 JSON。
type registerMsg struct {
	Type       string `json:"type"`
	DeviceID   string `json:"deviceId"`
	Name       string `json:"name"`
	Model      string `json:"model"`
	Width      int    `json:"w"`
	Height     int    `json:"h"`
	AndroidVer string `json:"androidVer"`
}

type heartbeatMsg struct {
	Type    string `json:"type"`
	Battery int    `json:"battery"`
	FgApp   string `json:"fgApp"`
}

type resultMsg struct {
	Type string `json:"type"`
	ID   string `json:"id,omitempty"`
	OK   bool   `json:"ok"`
}

// Cmd 是 Server -> Agent 的下行命令。
type Cmd struct {
	Type   string  `json:"type"`
	ID     string  `json:"id"`
	Cmd    string  `json:"cmd"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	X2     float64 `json:"x2"`
	Y2     float64 `json:"y2"`
	Dur    int     `json:"dur"`
	Action int     `json:"action"`
	Text   string  `json:"text"`
	Key    int     `json:"key"`
	Script string  `json:"script"`
}
