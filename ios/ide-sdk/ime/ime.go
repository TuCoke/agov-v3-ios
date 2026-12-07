package ime

// GetClipText 获取剪贴板文本内容。
func GetClipText() (r0 string) { return }

// SetClipText 设置剪贴板文本内容。
//
// 参数：
//   - text：要设置的文本
func SetClipText(text string) (r0 bool) { return }

// InputText 使用输入法输入文本。安卓虚拟屏仅支持系统按键可映射的文本，不回退到主屏输入法。
//
// 参数：
//   - text：需要输入的文本
//   - displayId：可选，默认 0（主屏幕），虚拟屏传对应的屏幕 ID。
func InputText(text string, displayId ...int) {}

// KeyAction 执行输入法编辑器动作；APK 内置输入法路径发送按键。仅支持安卓。
//
// 参数：
//   - code：动作或按键代码
func KeyAction(code int) {}

// GetIMEList 获取输入法列表。仅支持安卓。
func GetIMEList() (r0 []string) { return }

// SetCurrentIME 设置系统当前输入法。仅支持安卓。
//
// 参数：
//   - packageName：要设置为当前输入法的应用包名，如果为空且当前是APK安装模式在运行会将脚本的输入法设置为当前输入法
func SetCurrentIME(packageName string) {}
