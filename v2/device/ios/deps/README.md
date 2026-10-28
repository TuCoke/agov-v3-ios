# deps — iOS 测试要用的第三方依赖包

## WebDriverAgentRunner.ipa (4.9 MB)

设备端要装的 **WDA(XCUITest runner)**。包内结构完整:
`Payload/WebDriverAgentRunner-Runner.app/PlugIns/WebDriverAgentRunner.xctest` +
XCTest/XCUIAutomation 等 Frameworks;原 bundleId `com.facebook.WebDriverAgentRunner.xctrunner`。

**来源**:go-ios 仓库的 `testdata/wda.ipa`(**构建于 2021-07**)。

> ⚠️ **它偏老,iOS 18 上不保证能用**。先拿它试(免费、立刻);跑不起来就去
> **appium/WebDriverAgent 的 GitHub Releases** 拿新的预编包换掉本文件即可。

**必须重新签名**:包里带的是别人的 `embedded.mobileprovision`,装到你的设备前
要用**你自己的 Apple ID / 证书**重签(爱思助手「IPA签名」/ Sideloadly / zsign 都行),
签完在设备上 设置→通用→VPN与设备管理 信任证书。**go-ios 只能装、不能签。**


## AppleMobileDeviceSupport64.msi (38.4 MB)

**干什么用**:提供 **usbmuxd(Apple Mobile Device Service,监听 127.0.0.1:27015)** ——
`go-ios` 在 Windows 上靠它跟 iPhone 通信。**没有它,`go-ios list` 直接报
`dial tcp 127.0.0.1:27015: 目标计算机积极拒绝`,后面所有步骤都做不了。**

**为什么要自带这一个包**:
- **爱思助手不提供这个服务**(它用自己那套驱动),只装爱思是不够的 —— 实测踩过。
- 官方获取途径是装 **iTunes(198 MB)**,而且从 Apple CDN 下载在国内很慢。
- 但整包里我们只需要 `AppleMobileDeviceSupport64.msi` 这 **38 MB** 一个;
  `iTunes64.msi`(167 MB)完全不需要。
- 所以把它单独抠出来放这儿:**换机器 / 给别人用都开箱即用,免下载、免解包**。

**怎么来的**(要自己复现/换新版时):
```powershell
# 用 7-Zip 把 iTunes64Setup.exe 当压缩包解开,只取这一个 msi
& "C:\Program Files (x86)\7-Zip\7z.exe" x iTunes64Setup.exe -o<解包目录> -y
# 解出:AppleMobileDeviceSupport64.msi(38MB) + iTunes64.msi(167MB,不要)
```

**谁在用**:`agent-ios/ios-test.ps1` 第 3 步。检测到 27015 没监听时,它按这个顺序找:
1. **本目录的 `AppleMobileDeviceSupport64.msi`** ← 最优先,直接静默装(只弹一次 UAC)
2. `agent-ios/iTunes64Setup.exe`(若放了)→ 用 7-Zip 解出上面那个 msi 再装,并自动存回本目录
3. `winget install Apple.iTunes --source winget`(需联网,慢)

**手动安装**(不走脚本时):
```powershell
msiexec /i AppleMobileDeviceSupport64.msi /qn /norestart
# 装完确认:
Get-NetTCPConnection -LocalPort 27015 -State Listen
```

**版本信息**:
- 来源:iTunes64Setup.exe 12.13.10.3(Apple 官方)
- SHA256:`B60533FB54E7BD81FFC52D99678A9CCE04E58CB54A76281BD7B1309F20D360E9`

> ⚠️ 这是 Apple 的再分发二进制,只在内部/自用工具链里带着;对外正式分发前请确认许可条款。
