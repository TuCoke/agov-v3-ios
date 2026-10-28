# 客户端壳(Tauri v2)

一个程序两块，侧栏切换：

- **控制台** —— 和网页版是**同一份 React 代码**（`server/webapp/src`），不 fork。
  `frontendDist` 指向 `server/web`，也就是 Go 服务端托管的那份产物：
  **一次构建，网页和客户端共用**，不存在两边不一致。
- **装机** —— 内置 adb + APK + 内核，把手机烧好。只在桌面端存在
  （`src/flash/`，整块挂在 `#[cfg(desktop)]` 下，安卓端连编都不编）。

## 为什么合成一个而不是发两个程序

这两件事本来就是同一个人做的：先把手机装出来，再管它们。
分开发只会让人问"我该开哪个"。

## 接口基址

网页版的相对路径（`/api/...`）天然打到托管它的服务端上；
客户端壳里 origin 是 `tauri://localhost`，后面没有服务端，
所以 `store.ts` 的 fetch 拦截器会在 `inTauri()` 时把相对路径补成绝对地址
（基址来自设置里的服务端，装机页登录成功后会自动写进去）。

**补在拦截器那一处，30 个接口自动生效** —— 不用去改每个调用点。
`<img>` 不经过 fetch，所以 `assetURL()` 里又补了一次。

## 配置文件分工

| 文件 | 管什么 |
|---|---|
| `tauri.conf.json` | 通用：窗口、图标、前端产物位置 |
| `tauri.windows.conf.json` | **装机素材**（app.apk / agent / tools）只打进 Windows 桌面包 |

素材没写进通用配置，是因为安卓包不该背着这 300 多 MB ——
手机上既没有 adb，也装不了别的手机。

## 构建

```powershell
cd server/webapp
npm run build                       # 前端 → server/web
cd src-tauri
cargo build --release               # 出 exe
cargo tauri build                   # 出安装包(NSIS)
```

免安装便携包见 `client-portable/build-portable.ps1`：
exe 旁边放一个 `payload/` 目录（就是 `deploy-phone/` 的内容），解压即用。

验证包完不完整，不用点界面：

```powershell
.\AutoGov云控台.exe --selfcheck
```

它会打印素材根目录、adb 位置、带了哪些架构的内核。
**打完包必须验这一下** —— 开发机上程序会回溯到仓库里的 `deploy-phone/`，
所以"在我这好好的"完全说明不了发出去的包是完整的。
