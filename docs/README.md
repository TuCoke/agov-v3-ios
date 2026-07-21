# 简介

**AutoGo** 是基于 Go 语言的 **Android 与 iOS** 自动化框架。**Android** 侧既可将脚本编译为 **原生二进制**，通过 ADB 或具备权限的 shell 在设备上直接执行，也可 **打包为 APK** 安装后以应用形态运行。**iOS** 侧在插件与工程流程下开发与调试，并支持 **打包为 IPA** 安装使用。

### QQ交流群:753399754&nbsp;&nbsp;&nbsp;<a href="https://qm.qq.com/q/mHAHFlgtXi" target="_blank" style="font-size:15px;">点击加入</a>

### 为什么选择 AutoGo？

- **双端支持**：同一套 Go 语言与相似 API 设计，按目标平台选用 SDK 与文档即可；部分模块仅某一端提供，以对应包文档为准。
- **Android 运行形态灵活**：二进制直跑适合 ADB / shell 场景；需要独立 App 体验时可 **打包 APK**，与插件文档中的外壳能力配合使用。
- **高安全性**：脚本经编译后以二进制或安装包（APK / IPA 等）形态交付，降低被直接篡改与逆向的风险。
- **可扩展性强**：可使用丰富的内置 API 以及各类 Go 开源库，定制自动化流程。
- **集成与兼容性（Android）**：在具备 shell 权限时，可作为独立工具或嵌入其他场景在 Android 上运行。
- **灵活的开发模式**：充分利用 Go 的并发与工程化能力，快速实现复杂自动化任务。
- **丰富的功能模块**：从应用控制到系统能力均有覆盖；Android 与 iOS 模块列表见侧栏，**iOS 环境要求、调试器与打包方式以 [更新日志](changelog.md) 为准**。

### 适用场景

- **应用自动化测试**：在 Android / iOS 上编写脚本，做功能、性能与兼容性验证。
- **跨应用操作**：在多应用协作、自动化回归等场景下驱动界面与系统能力（能力边界因平台而异）。
- **高安全性要求的自动化**：需要降低脚本被轻易破解或篡改风险的场景。
- **Android 深度集成**：可嵌入具备 shell 权限的 Android 使用场景，为应用或工具提供自动化能力。

### 安装指南

**1. 安装 IDE 开发工具：推荐使用 [GoLand](https://www.jetbrains.com/go/download/) 或 [IDEA](https://www.jetbrains.com/idea/download/)**

**2. 安装 [AutoGo](http://jgw.52ailin.com:7001/files/AutoGo/AutoGo-JetBrains-1.0.9.zip) 插件**

![alt text](img/1.png)

注意新版本的goland 不用安装中文插件 Customize 中可以直接设置

![alt text](img/2.png)

改了之后要求我们重启 我们点击 restart 重启即可

![alt text](img/3.png)

重启之后 我们可以看到 回到了熟悉的中文界面 点击插件管理 点击设置 点击 从磁盘安装插件

![alt text](img/4.png)

搜索 AutoGo 点击 安装 即可

![alt text](img/5.png)

重启之后 我们可以看到 插件已经安装成功了

**3. 初始化项目**

以下截图以 **Android 项目** 为例（含 **adb 路径**）。若目标为 **iOS**，请在插件中将项目初始化为 **iOS**，再按 [更新日志](changelog.md) 与侧栏 **iOS 文档** 连接设备、同步文件与打包；系统版本、巨魔、调试器 IPA 等要求以日志中说明为准。

我们新建一个项目 点击创建

![alt text](img/6.png)

![alt text](img/7.png)

点击检查更新下载最新版本SDK

![](img/13.png)

设置adb路径  右键选择插件 点击 其他设置

![](img/8.png)

![](img/9.png)

点击 确定 即可
初始化项目 右键选择插件 点击 初始化项目

![](img/10.png)

看到了 我们的项目已经初始化成功了

![alt text](img/11.png)

**4. 编写第一个项目：**
打开mian.go 文件 CTRL + a 全选 删除掉
粘贴以下代码

```go
package main

import "github.com/Dasongzi1366/AutoGo/motion"

func main() {
	motion.Home(0)  // 回到主界面
}
```

**Android**：连接模拟器或真机，执行 `adb devices` 能识别设备后，使用 **F7** 或点击运行即可。

**iOS**：在插件中完成 iOS 初始化与设备连接后，按插件与调试器说明运行（与 Android 的 adb 流程不同，详见更新日志）。

![alt text](img/12.png)
