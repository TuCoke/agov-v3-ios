# AGOV Cloud v4 — 双端云控平台（Android + iOS + 虚拟屏）

**AGOV Cloud** 是面向 **Android + iOS 双端真机与虚拟屏多开** 的商业级云控系统。  
整体架构与体验 **1:1 对标 `艾琳云控系统 V3.0`**，并深度对接现有的 **AGOV v4 SDK（零改动）** 与 **OpenIDEA**。

---

## 核心特性

- **双端统一控制**：同时接入 **Android（USB / Wi-Fi ADB）** 与 **iOS（局域网 `AGScript:8820` / `go-ios` USB）**，支持跨系统一控多同步。
- **虚拟屏多开槽位**：单台手机开启的多个虚拟屏可在云控台中作为独立可控卡片，独立预览、操控与派发差异化脚本。
- **SDK 零入侵**：现有 `E:\Code\autogov1-v3` 中的 Android / iOS SDK 业务接口一行不改，脚本通过标准 `.agpkg` 增量下发。
- **单机 / 联机双模式**：
  - 本地模式：插上 USB 或连同一 Wi-Fi 即开即用，无需云服务器；
  - 联机模式：配合 `AGOV Server` + `frps` 实现数据统计大盘、账号/卡密授权、设备出租、异地公网穿透与增量热更新。

---

## 三仓库协作关系

| 本地目录 | Gitee 仓库 | 职责 |
| :--- | :--- | :--- |
| `E:\Code\autogov1-v3` | `agent-cgo`（`v4`） | 底层 Android / iOS SDK 与 `agov` CLI（稳定底座，云控不改其代码） |
| `E:\Code\autoagent-ide-v3` | `agent-idea`（`v4`） | OpenIDEA 桌面开发工具（编写、调试、导出 `.agpkg` 脚本包） |
| **`E:\Code\agov-cloud`** | **`agent-cloud`（私有）** | **云控桌面客户端（`desktop/`）+ 云端总控后台（`server/`）+ 共享协议（`shared/`）** |

---

## 目录结构

```text
E:\Code\agov-cloud\
├── docs/                  # 架构设计、通信协议与分阶段路线图文档
│   ├── ARCHITECTURE.md    # 总体架构、模块拆分、热更新与安全设计
│   ├── PROTOCOL.md        # 统一设备协议、媒体帧格式、.agpkg 规范与 Server API
│   └── ROADMAP.md         # Phase 1~3 交付里程碑与后续增强备忘池
├── shared/                # 客户端与服务端共享数据结构、.agpkg 解析、加密验签
├── desktop/               # 电脑客户端 AGOV Cloud（Go 1.25 + Wails v3 + SQLite + 内嵌 frpc）
├── server/                # 云端总控后台 AGOV Server（Go API + 统计大盘 + 卡密/出租 + frps）
└── scripts/               # 一键编译客户端、更新器、NSIS 安装包与服务端部署脚本
```

---

## Git 分支规范

- **`main`**：正式发布分支（受保护），每次发版打标签（如 `v1.0.0`）。
- **`v4`**：日常开发主分支，Phase 1 / 2 / 3 功能在此迭代与联调。
- **`feat/<名称>` / `fix/<名称>`**：大型功能或线上紧急修复的临时分支，合并后删除。

### 绑定远端 Gitee 私有仓库（建好空仓库后执行一次）

```powershell
git remote add origin https://gitee.com/<你的用户名>/agent-cloud.git
git push -u origin main
git push -u origin v4
```

---

## 文档导航

- 总体架构与模块设计：[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
- 通信协议与 `.agpkg` 规范：[docs/PROTOCOL.md](docs/PROTOCOL.md)
- 实施路线图与备忘池：[docs/ROADMAP.md](docs/ROADMAP.md)
