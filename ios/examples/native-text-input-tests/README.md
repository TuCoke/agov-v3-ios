# 副屏文字路由与原生键盘验收

在已连接、正常解锁的 iPhone 上，用本项目自己的 CLI 执行 `agov ios run`。
无需安装第三方 App，也不重启、编辑其他 App。本例使用 SDK 内部原生测试入口，不增加公开 Go API。

`text_probe.m` 为两个 displayId 注入独立的假 AX 编辑器，检查 Unicode、屏间隔离、错误 context、旧代次、失效键盘租约、销毁来源、提交前后来源改变、未确认不重发，以及主线程不能执行阻塞 AX 操作。随后在真实 UIKit 浮窗中打开键盘，通过编辑框和发送按钮验证异步路由。输出 JSON、主屏 PNG 和明确的 PASS/FAIL；结束会收起本例键盘。

假编辑器断言不能代替其他 App 的 AX 验证；本例额外通过系统 digitizer 点按自己的嵌入键盘 Q 键，并确认本地编辑框收到 q/Q；该点按检查只适用于已核对布局的本机英文键盘，不能代替所有语言和输入法的人工验收。真实 App 的 `ime.InputText(text, displayId)`、标题栏键盘按钮和发送结果，应结合目标节点的文字及截图另行核验。当前设备结果记录在 `ios/VDISPLAY-keyboard-20261208.md`。

测试依赖 CLI 同时编译 `runtime/app/text_input.m`、`keyboard_panel.m`、`display_host.m`。只复制这个例子而使用旧 CLI/旧平台运行源码，无法验证新功能。

`ax_structure_probe.m` 直接包含真正的 AX 解析编译单元，并重命名其 C 导出，验证空、屏外和非法边界父节点仍保留有效子节点。三项同时核对结构、可见性和像素坐标，不调用真实系统 AX，也不会替换 SDK 的正式注册表。
