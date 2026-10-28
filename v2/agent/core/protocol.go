package core

import "autogov1/v2/protocol"

// Cmd 兼容现有命令处理器；下行协议统一由独立 protocol 模块维护。
type Cmd = protocol.Cmd

// ICEServer 保存服务端下发的连接配置，不依赖设备端实现。
type ICEServer = protocol.ICEServer

// Intent 兼容应用命令处理器使用的启动参数。
type Intent = protocol.Intent
