# 05-5. iOS 稳定性机制、Jetsam 豁免、证书兜底与 Entitlements 权限矩阵

本章整理 AutoGo 2.0.9 iOS 版保障长时挂机稳定性所需的全部底层配置与权限集合，直接对照 `platforms/ios/shell/scriptloader.m`、`platforms/ios/export_.go` 与 `AutoGoRunner.app/entitlements.plist`（970 行）。

---

## 1. 防后台内存查杀：`BypassJetsam()`（`scriptloader.m`）

iOS 内核 Jetsam 会在内存紧张或进程进入后台时优先杀掉高内存进程（尤其是加载了 PP-OCR / OpenCV / YOLO 模型、常驻内存 > 100MB 的脚本）。AutoGo 在每个 iOS 脚本进程 `main()` 第一行即执行：

```c
extern int memorystatus_control(uint32_t command, int32_t pid, uint32_t flags, void *buffer, size_t buffersize);
extern int proc_track_dirty(pid_t pid, uint32_t flags);
typedef struct { int32_t priority; int32_t user_data; } memorystatus_priority_properties_t;

static void BypassJetsam(void) {
    pid_t me = getpid();
    memorystatus_priority_properties_t props = { 19 /* JETSAM_PRIORITY_CRITICAL 级别 */, 0 };
    memorystatus_control(1 /* SET_PRIORITY_PROPERTIES */, me, 0, &props, sizeof(props));
    memorystatus_control(5 /* SET_JETSAM_HIGH_WATER_MARK */, me, -1 /* 无上限 */, NULL, 0);
    memorystatus_control(6 /* SET_JETSAM_TASK_LIMIT */, me, -1, NULL, 0);
    memorystatus_control(6, me, 0, NULL, 0);
    memorystatus_control(7 /* SET_MEMLIMIT_PROPERTIES */, me, 0, NULL, 0);
    proc_track_dirty(me, 0);
}
```
- **必需权限**：`com.apple.private.kernel.jetsam = true`、`com.apple.private.memorystatus = true`。
- **我们 v3 现状**：尚未加入此段逻辑，加载视觉模型长跑存在被 Jetsam 静默终止风险，属于 P0 必补项。

---

## 2. 全局 HTTPS 根证书兜底（`platforms/ios/export_.go`）

在 TrollStore / 越狱独立二进制环境下，Go `crypto/x509` 调系统 Keychain/Security.framework 校验 TLS 证书时偶发找不到根证书。AutoGo 的标准解法：
1. 在入口通过 `//go:embed roots.pem` 内嵌 Mozilla/系统 CA 根证书包；
2. 设置环境变量 `GODEBUG=x509usefallbackroots=1`；
3. 调用 `x509.SetFallbackRoots(pool)` 并克隆替换 `http.DefaultTransport.TLSClientConfig.RootCAs = pool`。

---

## 3. 核心 Entitlements 权限分类矩阵（摘自 `AutoGoRunner.app/entitlements.plist`）

原版 plist 共约 200+ 项权限，复刻时按**最小必要能力域**分组管理，避免遗漏关键权限导致运行时静默失败：

| 能力域 | 必须声明的关键 Entitlements | 对应功能 |
|---|---|---|
| **沙盒与文件逃逸** | `com.apple.private.security.no-sandbox`<br>`com.apple.private.security.storage-exempt.heritable`<br>`com.apple.private.security.storage.AppBundles`<br>`com.apple.private.security.storage.AppDataContainers`<br>`com.apple.security.exception.files.absolute-path.read-write` (`["/"]`) | 读写 `/tmp/autogo_overlay.sock`、访问其他 App 数据目录与图标、跨进程传递脚本 |
| **Root 提权与防杀** | `com.apple.private.persona-mgmt`<br>`com.apple.private.persona.read`<br>`com.apple.private.persona.write`<br>`com.apple.private.kernel.jetsam`<br>`com.apple.private.memorystatus` | `spawnAsRoot` 拉起 `agoverlayd` / `floatball`、`BypassJetsam()` |
| **FrontBoard 与 RunningBoard（副屏核心）** | `com.apple.frontboard.launchapplications`<br>`com.apple.frontboard.systemappservices`<br>`com.apple.frontboard.workspace-service`<br>`com.apple.frontboard.visibility`<br>`com.apple.frontboard.delete-application-snapshots`<br>`com.apple.runningboard.assertions.frontboard`<br>`com.apple.runningboard.launchprocess`<br>`com.apple.runningboard.process-state`<br>`com.apple.runningboard.targetidentities`<br>`com.apple.runningboard.terminateprocess`<br>`com.apple.runningboard.primitiveattribute`<br>`com.apple.security.exception.mach-lookup.global-name` (`com.apple.frontboard.systemappservices`, `com.apple.frontboard.workspace`) | 外部 App 场景托管、进程查询与审计令牌注册、`AGVUIInitServer` |
| **QuartzCore / BackBoard（截屏与全局浮窗）** | `com.apple.QuartzCore.displayable-context`<br>`com.apple.QuartzCore.global-capture`<br>`com.apple.QuartzCore.secure-capture`<br>`com.apple.QuartzCore.secure-mode`<br>`com.apple.backboard.client`<br>`com.apple.backboard.displaybrightness`<br>`com.apple.backboardd.launchapplications`<br>`com.apple.backboardd.lastUserEventTime`<br>`com.apple.backboardd.cancelsTouchesInHostedContent`<br>`com.apple.backboardd.hostCanRequireTouchesFromHostedContent` | `CARenderServer` 截屏（含安全界面）、`SBSAccessibilityWindowHostingController` 系统浮窗、屏幕亮度与常亮防息屏 |
| **IOKit / HID（触摸、按键与显卡）** | `com.apple.private.hid.client.event-dispatch`<br>`com.apple.private.hid.client.event-filter`<br>`com.apple.private.hid.client.event-monitor`<br>`com.apple.private.hid.client.service-protected`<br>`com.apple.private.hid.manager.client`<br>`com.apple.security.iokit-user-client-class`（含 `IOHIDEventServiceFastPathUserClient`, `IOHIDLibUserClient`, `IOSurfaceRootUserClient`, `IOMobileFramebufferUserClient`, `AGX*`） | 主屏 `IOHIDEvent` 注入、Virtual Digitizer 虚拟触摸设备、GPU/IOSurface 直采 |
| **剪贴板后台静默访问** | `com.apple.Pasteboard.background-access`<br>`com.apple.Pasteboard.paste-unchecked`<br>`com.apple.Pasteboard.originating-bundle-id-query` | 后台读写剪贴板不弹 iOS 16+ 粘贴授权确认框 |
| **应用安装/卸载/管理** | `com.apple.private.MobileInstallationHelperService.allowed`<br>`com.apple.private.MobileInstallationHelperService.InstallDaemonOpsEnabled`<br>`com.apple.private.mobileinstall.allowedSPI` (`Install`, `Uninstall`, `Lookup`, `Browse`...)<br>`com.apple.private.MobileContainerManager.allowed`<br>`com.apple.private.coreservices.canmaplsdatabase` | `app.Install` / `Uninstall` / `GetList` / `GetDataPath` / `Clear` |
| **无障碍与 TCC 豁免** | `com.apple.private.tcc.allow` (`kTCCServiceAll`, `kTCCServiceAccessibility`...)<br>`com.apple.private.tcc.manager`<br>`com.apple.private.ubiquity-kvstore-access` (`com.apple.Accessibility`...) | 跨 App AX 控件树与 `input-text`、免隐私弹窗 |
| **网络 / VPN / WiFi** | `com.apple.private.networkextension.configuration = "super"`<br>`com.apple.developer.networking.vpn.api = ["allow-vpn"]`<br>`com.apple.developer.networking.wifi-info`<br>`com.apple.networkd.modify_settings` | `device.VpnStatus` / `SetVPNEnabled` / `SetWiFiEnabled` |

---

## 4. 真机息屏（`screenBlanked=1`）问题线索

此前 v3 真机记录指出仅靠 `IOPMAssertionCreateWithName` 返回成功仍可能触发 SpringBoard 自动息屏（`screenBlanked=1`）。对照 `AutoGoRunner.app/entitlements.plist` 可见 AutoGo 额外声明了：
- `com.apple.backboardd.lastUserEventTime = true`
- `com.apple.backboard.displaybrightness = true`
- `com.apple.keystore.lockassertion = true`
- `com.apple.private.powersource-write = true`

后续复刻 `keepScreenOn` 时，应结合 `SBIdleTimerGlobalCoordinator` / `BKSHIDServicesResetUserEventTimer`（刷新 BackBoard 最后用户交互时间）+ `IOPM` 断言，并在真机上单独验收连续 10 分钟不息屏。
