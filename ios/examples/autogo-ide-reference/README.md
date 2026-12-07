# 用 AutoGo 2.0.5 验证 v3 iOS SDK

把本目录复制到新的空项目目录，用 AutoAgent IDE 打开。安装原版 OpenIDEA，设置 AUTOGO_CLI 指向 autogo.exe。如果使用单独的更新包，设置 AUTOGO_RESOURCE_ROOT 指向含 go 和 ios 工具链的安装目录。AGOV_V3_ROOT 指向自己的 agent-cgo v3 检出。项目使用本机 Go 更新模块映射。

1. 在运行配置中选「初始化原版 iOS 项目」。它调用 autogo init -t ios，保留原版展示包和运行资源。指定 v3 时，示例 main.go 改用 gomaton.dev/sdk/utils。
2. 「编译 iOS 可执行文件」调用 autogo build -t ios。产物是 build/ios。「打包 IPA」是独立命令。
3. 在已安装的 AutoGo iOS 宿主开启调试，将手机显示的设备地址写入本机项目的 device.local.txt。在 IDE 依次选择「连接 iPhone」「同步资源」「原生运行」。修改 main.go 后再点「原生运行」。
4. 「停止脚本」对同一设备调用 stop。源码运行入口调用 run -d，使用原版解释器；自有模块的解释器支持需另行验证。

这个示例调用原版 CLI 和宿主协议。已验证原生编译的组合为 2.0.5 CLI、Windows OpenIDEA 工具链及 v3 utils.Toast/Sleep。iPhone 运行、USB 单线连接及自有宿主的协议兼容性仍需验证。
