package vdisplay

const (
	ActionDown   = 0
	ActionUp     = 1
	ActionMove   = 2
	ActionCancel = 3
)

type previewEvent struct{}

type Vdisplay struct {
}

type VdisplayInfo = struct {
	DisplayId  int    `json:"displayId"`
	TopPackage string `json:"topPackage"`
}

// GetList 获取当前虚拟屏幕列表。
//
// 返回值：
// []VdisplayInfo：DisplayId 为屏幕 ID，TopPackage 为前台应用包名。
//
// 安卓需要 Android 10 及以上。
func GetList() (r0 []VdisplayInfo) { return }

// Create 创建一个虚拟屏幕。
//
// 参数：
//   - width：屏幕宽度
//   - height：屏幕高度
//   - dpi：屏幕的像素密度，iOS 忽略此参数
//
// 返回值：
// - *Vdisplay 虚拟屏幕对象，如果创建失败则返回 nil
//
// 安卓需要 Android 10 及以上。
// 注意：
// - 安卓可以通过Scrcpy执行命令查看虚拟屏幕的实时画面：scrcpy --display-id=虚拟屏幕ID
func Create(width, height, dpi int) (r0 *Vdisplay) { return }

// GetDisplayId 获取虚拟屏幕的ID。
//
// 安卓需要 Android 10 及以上。
func (v *Vdisplay) GetDisplayId() (r0 int) { return }

// LaunchApp 在虚拟屏幕中启动指定的应用程序。
//
// 参数：
//   - packageName：要启动的应用包名
//
// 安卓需要 Android 10 及以上。
func (v *Vdisplay) LaunchApp(packageName string) (r0 bool) { return }

// SetTitle 设置虚拟屏预览窗口的标题。
//
// 参数：
//   - title：标题
//
// 安卓需要 Android 10 及以上。
func (v *Vdisplay) SetTitle(title string) {}

// SetTouchCallback 设置一个点击回调。
//
// 参数：
//   - callback：当用户点击虚拟屏预览窗口时调用的函数，格式为 func(x, y, action, displayId int)，如果传入 nil，则会移除当前设置的回调
//
// 安卓需要 Android 10 及以上。
func (v *Vdisplay) SetTouchCallback(callback func(x, y, action, displayId int)) {}

// ShowPreviewWindow 显示原生预览窗口，展示虚拟屏幕实时画面并支持触摸操作。
//
// 安卓需要 Android 10 及以上。
func (v *Vdisplay) ShowPreviewWindow() {}

// HidePreviewWindow 隐藏虚拟屏幕的预览窗口。
//
// 安卓需要 Android 10 及以上。
func (v *Vdisplay) HidePreviewWindow() {}

// SetPreviewWindowSize 设置预览窗口的大小，默认 50。显示前调用会保存设置，显示时生效。
//
// 参数：
//   - percent：小于 10 最小化，10～99 按虚拟屏分辨率的百分比缩放，100 及以上最大化。
//
// 安卓需要 Android 10 及以上。
func (v *Vdisplay) SetPreviewWindowSize(percent int) {}

// SetPreviewWindowPos 设置预览窗口的位置。显示前调用会保存设置，显示时生效。
//
// 参数：
//   - x：预览窗口X坐标
//   - y：预览窗口Y坐标
//
// 安卓需要 Android 10 及以上。
func (v *Vdisplay) SetPreviewWindowPos(x, y int) {}

// Destroy 销毁虚拟屏幕，释放相关资源。
//
// 安卓需要 Android 10 及以上。
func (v *Vdisplay) Destroy() {}
