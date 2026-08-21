---
name: landing-site-routing
description: "官网首页占 /、控制台挪 /console/,靠打包时摆目录实现,服务端零路由代码;官网必须放 server/site 不能进 server/web"
metadata: 
  node_type: memory
  type: project
  originSessionId: 53e474b6-b2dd-460f-8984-2225db44a644
  modified: 2026-08-18T12:22:02.799Z
---

2026-08-18 实现。`/` = 官网首页,`/console/` = 控制台后台。

**服务端一行路由代码都没加。** `main.go` 仍是那句 `http.Handle("/", staticCache(http.FileServer(http.Dir(*webDir))))`,靠 `deploy-server/build-package.ps1` 在组装时把目录摆成:

```
web/index.html          官网(从 server/site 拷来)
web/downloads.json      下载列表
web/console/index.html  控制台入口(vite 产的那份 Move 进去)
web/assets/…            控制台资源,留在根不动
```

`http.FileServer` 天然把 `/console/` 解析成 `console/index.html`,而那份 index.html 引用的是**绝对路径** `/assets/xxx.js`,正好命中根下的 assets。所以 **vite 的 `base` 不能改** —— 改成 `/console/` 会让 Tauri 客户端去找 exe 里不存在的 `/console/assets/…`,一份产物同时供服务端和客户端全靠 base 保持 `/`。

实测(最小同款 FileServer):`/`→官网 200、`/console/`→控制台 200、**`/console`→301 自动补尾斜杠**、`/assets/*`→200、`/nope`→404。

**官网源码放 `server/site/`,绝不能放 `server/web/`** —— 两个原因:① `tauri.conf.json` 的 `frontendDist: "../../web"` 是整个目录,放进去会被打进 exe(客户端根本不需要官网);② vite 的 `emptyOutDir: true` 每次构建都清空 `web/`。也别放 `webapp/public/`(那会被拷进 web/,等于进 exe)。

**`/agent` 绝对不能拿来放后台** —— 那是设备端 WebSocket([[conn-switch-endpoints]] 记着改端点的代价)。用户一度想把后台放 `/agent`,否掉了。另外挪后台**不需要**给 MCP/api 加前缀:`store.ts` 里接口是绝对路径 `fetch('/api/…')`、WS 用 `${wsProto}://${location.host}` 只取 host,和页面 URL 无关。

`install-server.sh` 和 `nginx-autogov.conf` **零改动**(web/ 目录名没变,nginx 是 `location /` 全代理)。`build-portable.ps1`(exe 打包)也零改动。

**下载列表是 `server/site/downloads.json`**,首页运行时 fetch 渲染 —— 改链接/体积不用重新构建也不用重启。`url` 留空自动变灰"即将上线"。只列真实存在的 5 项;**macOS 控制台 / 免APK精简模式 / Magisk 模块都没有可分发包故不列**(Magisk 那份更糟:agent 是 7 月的且缺 `libppocr.so`,装上起不来)。体积必须填 zip 后实测值,不能拿目录体积(.so 是未压缩 ELF,压缩率高)。

待办:云盘链接(放分享页+提取码别放直链,直链会过期)、Windows/一键装机器的 zip 实测体积、真实产品截图、hero 那三个占位数字、ICP 备案与正式域名(`frpc.api-y.cn` 带 frpc 字样不像官网)。

相关:[[all-platform-packaging]] [[tauri-client]] [[react-console]]
