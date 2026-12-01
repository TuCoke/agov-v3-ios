module testdemoSDK

go 1.25.1

require gomaton.dev/sdk v0.0.0

// 桌面/IDE:指向纯 Go 空壳;agov build 时临时改指真身 + agent(见 tools/agov-build.ps1)
replace gomaton.dev/sdk => ../../../sdk/stub
