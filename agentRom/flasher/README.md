# Gomaton Flasher —— 定制 ROM 制作 + 批量刷机

一个原生桌面 exe,两个 tab,覆盖 ROM 全流程:

- **① 制作系统包**:官方线刷包 + 我们的 payload → `system_agov.img` + `boot_agov.img`(可视化跑 agentRom 那套注入)。**需要 WSL**(simg2img/debugfs/magiskpolicy),是操作员这端一次性环境。
- **② 刷入设备**:把做好的 img **批量刷进多台设备**(纯 fastboot,不需要 WSL,谁都能用)。

「制作」驱动 WSL 跑 `../make-rom.sh`(它串起 `../1-inject-system.sh` + `../2-patch-boot.sh`,自动写 server.txt/token.txt、同步 agov.rc/agov-boot、把 Windows 路径 wslpath 转换);进度靠脚本里的 `>>>PHASE:` 标记回传。后端见 `src-tauri/src/make.rs`。

## 两个版本(同一份界面 web/index.html,不重复)

| | 是什么 | 编 | 产物 |
|---|---|---|---|
| **原生桌面版(主)** | 真·自带窗口的 exe(Tauri,WebView2 渲染),原生驱动 fastboot | `cd src-tauri && cargo build --release` | `src-tauri/target/release/gomaton-flasher.exe`(~6MB) |
| **HTTP 原型版** | 纯 Go 单二进制,起 localhost + 开浏览器(调试/无窗口场景) | `go build -o gomaton-flasher.exe .` | `gomaton-flasher.exe`(~9MB) |

界面 `web/index.html` 检测 `window.__TAURI__`:有 → 走原生 invoke(桌面版);没有 → 走 HTTP(Go 版)。

## 怎么用

1. 用 agentRom(WSL)做好定制镜像,放一个目录:
   ```
   F:\ROMs\tiffany\_agov_build\
     system_agov.img
     boot_agov.img
     vbmeta.img        (可选;verity 开的机型才要)
     rom.json          (可选但强烈建议,做机型校验;见 rom.json.example)
   ```
2. 双击 `gomaton-flasher.exe`(原生版 = 直接开窗口)。
3. 粘贴上面那个目录路径 → 加载(校验镜像齐不齐、显示机型/verity)。
4. 手机进 **fastboot(bootloader)模式** 插上 → 「重新扫描」→ 勾选要刷的。
5. 「批量刷入」—— 多台按并发上限同时刷,逐台实时进度。

**安全**:每台刷前硬校验 `fastboot getvar product` 是否等于 rom.json 的 product、BL 是否解锁;
**不一致 / 未解锁的自动跳过**(刷错包 = 变砖)。

## 刷入流水线(每台)

`校验(机型+解锁)` → `verity 开则 --disable-verity flash vbmeta` → `flash system` → `flash boot` → `reboot`

## 打包 / 分发

发出去时把 fastboot 摆在 exe 旁边(工具按 `tools\fastboot.exe → 同目录 → PATH → android-sdk` 顺序找):
```
gomaton-flasher.exe
tools\fastboot.exe
tools\AdbWinApi.dll
tools\AdbWinUsbApi.dll
```
（Windows 上 fastboot 依赖那两个 dll,一起带上。）

## 现状

- ✅ 原生桌面 exe 编出并能启动(WebView2 窗口起来、界面加载);Go 版设备枚举/校验/守卫也验通。
- ⏳ **真实刷入流水线需一台进 fastboot 模式的真机验证**(getvar/flash/进度解析按 fastboot 已知行为写,没真机不敢打勾)。
- 待做:原厂 boot 备份(救砖)、super/fastbootd(小米13/14 动态分区)、fastboot 内嵌进 exe。
