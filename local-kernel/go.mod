// 本地内核(单机版)。
//
// 【为什么是独立模块,而不是给 agent 加个 -local 开关】
// 云控内核(agent/)是已经在真机上跑着的东西,给它加分支就得改它的 main、go.mod、
// 构建脚本,任何一处失手都会影响正在服务的设备。这边只【引用】它:
// agent 的能力靠 commands 包的 init() 自注册,主循环在 core.Session.Run() 里,
// 所以自己写一个 main 就够了 —— agent/ 一个字节都不用改。
//
// 依赖方向单向:local-kernel → agent(能力) + server(hub/mcp/brain),反向零依赖。
module autogov1/localkernel

go 1.25.1

require (
	autogov1/agent v0.0.0
	autogov1/server v0.0.0
	github.com/gorilla/websocket v1.5.3
)

require (
	autogov1/capability v0.0.0 // indirect
	autogov1/core v0.0.0 // indirect
	autogov1/protocol v0.0.0 // indirect
	github.com/google/jsonschema-go v0.4.2 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mark3labs/mcp-go v0.48.0 // indirect
	github.com/pion/datachannel v1.6.2 // indirect
	github.com/pion/dtls/v3 v3.1.5 // indirect
	github.com/pion/ice/v4 v4.4.0 // indirect
	github.com/pion/interceptor v0.1.47 // indirect
	github.com/pion/logging v0.2.4 // indirect
	github.com/pion/mdns/v2 v2.1.0 // indirect
	github.com/pion/randutil v0.1.0 // indirect
	github.com/pion/rtcp v1.2.17 // indirect
	github.com/pion/rtp v1.10.5 // indirect
	github.com/pion/sctp v1.11.1 // indirect
	github.com/pion/sdp/v3 v3.0.19 // indirect
	github.com/pion/srtp/v3 v3.0.12 // indirect
	github.com/pion/stun/v3 v3.1.6 // indirect
	github.com/pion/transport/v4 v4.0.2 // indirect
	github.com/pion/turn/v5 v5.0.12 // indirect
	github.com/pion/webrtc/v4 v4.2.18 // indirect
	github.com/spf13/cast v1.7.1 // indirect
	github.com/wlynxg/anet v0.0.5 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	golang.org/x/crypto v0.48.0 // indirect
	golang.org/x/net v0.50.0 // indirect
	golang.org/x/sys v0.41.0 // indirect
	golang.org/x/time v0.14.0 // indirect
)

replace autogov1/agent => ../agent

replace autogov1/server => ../server

replace autogov1/protocol => ../protocol

replace autogov1/core => ../core

replace autogov1/capability => ../capability
