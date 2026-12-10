# v4 iOS 编译与版本规则

## 3.7 与 11.7 的区别

本地已验证可编译的宿主是 11.7 (117)，基于 bcad904。旧 CI 直接使用 GITHUB_RUN_NUMBER + 1，第 36 次工作流得到 build 37，显示为 3.7；CI 没有读取本机的 ~/.agov/ios-build-number。版本数字不同本身不表示代码分支不同。

共享版本规则现在保存在 ios/build-version.json：baselineBuild=117、ciBaselineRun=36。该 CI 第36次对应11.7，第37次对应11.8，依次每个新工作流运行增加0.1。同一次运行的重试保持相同版本，提交 SHA 与产物名用于追踪。

本地首次构建至少从117开始，随后按本机已有计数和输出递增；本机已构建过118，所以继续编译不会回退117。显式 AGOV_IOS_BUILD_NUMBER 可以固定复现版本，但不得低于117。本地和 CI 不是一个跨机器的原子计数器，分别递增，不能保证每次构建的全局唯一版本；应同时查看提交SHA。

迁移到全新 GitHub 仓库或重建 workflow 时，需要将 ciBaselineRun 改为新仓库的起始 run number，并把 baselineBuild 设为希望继续的版本。小于基线的 run number 会明确报错，避免默默生成低版本。

## 为什么 CI 包可能无法连接服务器

本地命令 agov ios host 默认 FrontBoard=true。原 CI 调用 build_ios_app.ps1 未带 -FrontBoard，包装脚本把 false 显式传给 Go CLI。构建器在 FrontBoard=false 时直接打包，跳过原生宿主所需的权限签名和签名校验路径。

宿主界面请求的是手机本机 http://127.0.0.1:8820。界面可打开或 IPA 可安装，不代表独立控制宿主启动成功。该参数差异是源码中已确认的问题；没有读取用户失败IPA和运行日志，不能据此断言它是现场故障的唯一原因。

CI 已改成显式 -FrontBoard，并检查 AGFrontBoardHost=true、Bundle ID、实际版本号以及 TrollStore IPA。该路径还会在 Go 构建器内校验嵌入签名权限。之后应安装新构建产物再验证，旧3.7包不会自动改变。

## Windows 本地构建开发宿主

需要 Go 1.25.x、iOS SDK、Clang/链接器；该电脑的工具链目录是 D:/Program Files/OpenIDEA。以下在仓库根目录的 PowerShell 执行，只构建，不安装或运行：

```powershell
$env:AGOV_V3_ROOT = (Get-Location).Path
$env:AGOV_IOS_TOOLCHAIN_ROOT = 'D:/Program Files/OpenIDEA'
go -C tools/agov build -o ../../out/agov-v4.exe .
if ($LASTEXITCODE) { throw 'Go CLI build failed' }
./out/agov-v4.exe ios host
if ($LASTEXITCODE) { throw 'iOS host build failed' }
```

也可使用包装脚本，必须带 FrontBoard：

```powershell
./tools/build_ios_app.ps1 -FrontBoard -ToolchainRoot 'D:/Program Files/OpenIDEA'
```

安装用产物：out/ios/AGScript-trollstore.ipa，Bundle ID 为 dev.gomaton.script。同目录 AGScript-unsigned.ipa 是同次 FrontBoard 构建的相同内容，文件名表示未用 Apple 开发证书签名，并非没有嵌入签名权限。

项目编译使用 agov ios build，输出项目/build/app-release.ipa，Bundle ID 默认 dev.gomaton.ideproject。它不替代开发宿主。IDEA 的 ios run 会编译上传程序，更新项目SDK不会更新手机已安装IPA。

## GitHub Actions

使用 .github/workflows/ios.yml，macos-15 + Xcode，先测试、编译 SDK，构建原生库和启用 FrontBoard 的宿主。产物名含显示版本与提交 SHA，内含两个同内容IPA及版本策略文件。

Actions 不会读取开发者Windows上的IPA或版本状态，也不会因Gitee推送自动同步另一个GitHub仓库；需要已有同步机制或将同一提交推送到实际运行Actions的GitHub仓库。

本次规则已通过Go单元测试，CI实际构建和安装后连接结果仍需等待新工作流与设备验证；不能把版本计算测试当成真机验收。
