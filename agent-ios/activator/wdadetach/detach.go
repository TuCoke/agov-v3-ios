// Package wdadetach 是 go-ios(MIT)`ios/testmanagerd` 包的【vendored 副本 + 脱离补丁】。
//
// 为什么整包拷进来:go-ios 的 XCUITest 拉起逻辑(RunTestWithConfig → runXUITestWithBundleIdsXcode15Ctx)
// 在收工时会**显式 killTestRunner** 把 WDA 杀掉(见 xcuitestrunner.go),而这些是包内不可导出的函数,
// 外部改不了。ascript-ios-active 的做法就是把 go-ios 拷进自己模块改这一处。我们照做:整包拷贝、只加
// 一个开关 KeepRunnerAlive 门住那处 kill,其余原样(便于日后对齐上游)。
//
// 上游许可证:MIT(github.com/danielpaulus/go-ios)。本副本仅为改 killTestRunner 一处而存在。
package wdadetach

// KeepRunnerAlive 为 true 时,拉起 WDA 的函数在控制会话结束(ctx 取消/连接断开/Done)后
// **不再主动 killTestRunner**,让 WDA 尽量存活——这是"脱机"(激活后离开电脑,WDA 仍在设备上跑)的前提。
//
// ⚠️ 诚实:去掉主动 kill 只是必要条件。WDA 能否真的在控制会话彻底断开后存活,取决于 iOS 的
// testmanagerd 是否回收 runner——这一点**只能在 iOS 真机上验证**,我们现在没有设备,故本开关的效果
// 属于"编译通过、行为待真机确认"。iOS17 的连接走隧道(可 WiFi),是存活机会最大的路径。
var KeepRunnerAlive bool
