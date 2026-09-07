# iOS 安装包(WebDriverAgentRunner.ipa)——怎么拿、怎么签、怎么装

> **先说实话:这里不放、也没法直接给你一个"拿来即用"的 ipa 二进制。**
> WDA 的 ipa 必须**为你的 Apple ID + 你的设备**重新签名(免费 provisioning 是绑账号绑设备的);
> 别人签好的、或没签的 ipa 装不上/装上跑不起来。签名这一步在 Windows 上由**爱思助手**完成,
> 首次构建 WDA 需要一台 Mac/Xcode(**只需一次**,导出 ipa 后长期复用)。
>
> 把你拿到的**已签名** `WebDriverAgentRunner.ipa` 放到本目录,`activate.bat`/`wdaflow -install` 就能装它。
> 本目录的 `*.ipa` 已被 git 忽略(是你的私有签名产物,不入库)。

## 你需要的东西

一个 **`WebDriverAgentRunner.ipa`**,且**已用你的 Apple ID 为你的设备签名**。就这一个文件。

## 路线 A(免 Mac,推荐):爱思助手签名 + 安装

1. **弄到一个 WDA ipa**(未签/别人签的都行,爱思会重签):
   - appium/WebDriverAgent 的 GitHub **Releases** 里的预编产物(prebuilt WDA);或
   - 社区分享的 `WebDriverAgentRunner.ipa`;或
   - 借一台 Mac 用 Xcode 编一次导出(见路线 B 的导出)。
2. **爱思助手**(Windows)→ USB 连 iPhone → **应用游戏 → 导入安装** → 选这个 ipa。
   爱思会提示用 **Apple ID 签名**(免费个人账号即可,签出来 **7 天**有效;付费开发者 1 年)。
3. 设备:**设置 → 通用 → VPN与设备管理 → 信任**那个开发者证书。
4. 记下签名后的 **bundleId**(免费账号常会带你自己的前缀,如 `com.<你>.WebDriverAgentRunner`)——
   这个值就是激活时 `-wdabundle` / `activate.bat` 里的 `BUNDLE`。

> 爱思助手只做"签名 + 安装"。装完 ≠ 激活;激活(拉起 XCTest + 转发 8100)见 `../ACTIVATE.md`。

## 路线 B(有 Mac):Xcode 编一次

1. `git clone https://github.com/appium/WebDriverAgent`
2. Xcode 打开 `WebDriverAgent.xcodeproj` → TARGETS 选 `WebDriverAgentRunner` →
   Signing & Capabilities → 选你的 Team(免费 Apple ID 也行)→ 改 Bundle Identifier 加你自己的后缀。
3. 直接跑:`Product → Test`(它会用测试管理器拉起,设备上 :8100 起来);或
   **导出 ipa 复用到 Windows**:archive / 用 `xcodebuild` 打包出 `.ipa`,拷到 Windows 走路线 A 的第 2 步之后(已签名可直接 `wdaflow -install`)。

## 装到设备(拿到已签名 ipa 后)

- 爱思助手:导入安装(见路线 A)。
- 或用我们的工具(走 go-ios/tidevice):
  ```
  wdaflow -install .\WebDriverAgentRunner.ipa -udid <UDID>
  ```
  注意:`-install` 只"装",不"签"。ipa 必须**已签名**,否则装不上。

## 版本 / 兼容

- WDA 版本要和设备 iOS 大致匹配;太老的 WDA 在新 iOS 上可能起不来。
- **iOS 17+**:XCTest 拉起改走 RemoteXPC/CoreDevice,老 instruments 通道不通。新机更建议走
  `coredevice/` 后端(**免证书、无横幅**),不用 WDA 这套;`../../selector.go` 会按版本自动挑。

## 一句话流程

爱思助手(签名+安装 ipa)→ `activate.bat`(拉起 XCTest + 转发 8100)→ `wdaflow -flow`(跑脚本)。
