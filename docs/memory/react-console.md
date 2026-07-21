---
name: react-console
description: "控制台从单文件HTML重写为React(server/webapp),构建产物进web/"
metadata: 
  node_type: memory
  type: project
  originSessionId: 035c3af9-76aa-4fa3-9587-91d65f37674d
  modified: 2026-07-21T03:05:47.768Z
---

**控制台已从单文件 `web/index.html` 重写为 React**(用户 2026-07-21 要求全改)。原因:单文件加功能后难维护,尤其后续要做拖拽流程编辑器。

- **技术栈**:Vite + React 18 + TypeScript + Zustand;源码在 `server/webapp/src/`(store.ts=WS/store,useH264.ts=视频解码hook,components/=Header/DeviceGrid/DeviceDetail/OpsPanel/LogPanel/Footer)。
- **后端零改**:WS `/client`、二进制视频(H.264 WebCodecs)、MCP、brain 全复用。
- **构建/部署**:`cd server/webapp && npm run build` → `dist/` 复制进 `server/web/`(由 Go http.FileServer 托管)。开发热更新:`npm run dev`(Vite :5173,vite.config 反代 /client、/mcp 到 :9091)。node 在 `D:\Program Files\nodejs`,registry=npmmirror。
- **备份**:旧版存 `server/web/index.legacy.html`。
- **功能对齐**:网格/缩略图/视频投屏/触控/本机日志/MCP执行(周期/暂停/停止)/YOLO实时/找图/自动化,均已迁;另加了「息屏保活」开关(见 [[agent-connection-robustness]])。简化:去掉了 legacy 左侧设备列表侧栏。
- **待办**:接拖拽流程编辑器(React Flow)时,用"描述Schema 驱动编辑器";三层 JSON=可执行DSL/可视布局_ui/描述Schema。
