# 被 git 忽略的二进制 —— 怎么恢复

本仓库**只入源码/文档/笔记**,不入大二进制(库、编译产物、模型库)。换电脑 clone 后,按需恢复下面这些:

## 1. 原生库 `.so` / `.a`(agent 运行/编译需要)

放在 `agent/resources/libs/<abi>/`(runtime,run.bat 会推到设备)和 `agent/yolo/native/ncnn/<abi>/lib/`(编译输入)。

| 库 | 来源 | 怎么拿 |
|---|---|---|
| `libyolo.so` | **自研**,ncnn 静态打包 | 跑 `agent/yolo/native/build.bat`(需 NDK + `ncnn/<abi>/` 预编库),输出到 `agent/resources/libs/<abi>/` |
| `libncnn.a` | ncnn 官方预编 | 下 [ncnn releases](https://github.com/Tencent/ncnn/releases) 的 android 包,放 `agent/yolo/native/ncnn/<abi>/lib/` |
| `libopencv_java4.so` | OpenCV Android SDK | 下 [OpenCV android-sdk](https://opencv.org/releases/),从 `sdk/native/libs/<abi>/` 取 |
| `libc++_shared.so` | Android NDK | NDK 里 `.../sysroot/.../<abi>/libc++_shared.so` |

## 2. 编译产物(跑一下就有)

| 产物 | 怎么生成 |
|---|---|
| `agent/agent.bin`(arm64)| `set REBUILD=1 && run.bat`,或按 [[agent-connection-robustness]] 记的 NDK+OpenCV+`-lyolo` 手编 |
| `agent/agent-386.bin`(x86)| 同上,CC/CXX 换 `i686-linux-android21-clang(++)`、`GOARCH=386`、`libs/x86` |
| `server/server.exe` | `cd server && go build -o server.exe .` |
| `server/web/`(控制台,已入库)| 如需重建:`cd server/webapp && npm i && npm run build` → 拷 `dist/` 到 `server/web/` |

## 3. 模型(**已入库**,无需恢复)

`agent/resources/models/yolo/yolov8n.{bin,param}` 是源,已提交。

## 4. 密钥(**永不入库**,手动补)

`llm.env`(含 `LLM_API_KEY`)被忽略。换机后手动放一份到项目根,格式见团队记录 / 阿里云 MaaS 控制台。

## 5. `agent-cgo/`(独立仓库)

有自己的 `.git` + gitee 远程,根仓库忽略它。换机单独 clone:`git clone https://gitee.com/Lovely_Rabbit/agent-cgo.git`。
