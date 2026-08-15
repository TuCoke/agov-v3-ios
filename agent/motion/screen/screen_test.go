package screen

import "testing"

// 尺寸必须能在运行时更新 —— 它不是常量,屏幕一转就变。
//
// 真机 bug:尺寸只在 agent 启动时读一次,之后一路用到底。竖屏 1440×3200
// 启动后打开强制横屏的 App(实际 3200×1440),归一化坐标仍按竖屏换算,
// 点全落在错的位置;投屏那边则按竖框编码横屏画面,补出大片黑边。
func TestRotationChangesMapping(t *testing.T) {
	Set(1440, 3200) // 竖屏
	if x, y := Px(0.5, 0.1); x != 720 || y != 320 {
		t.Errorf("竖屏换算 = (%d,%d),期望 (720,320)", x, y)
	}
	Set(3200, 1440) // 转横屏
	if x, y := Px(0.5, 0.1); x != 1600 || y != 144 {
		t.Errorf("横屏换算 = (%d,%d),期望 (1600,144) —— 尺寸没跟着转", x, y)
	}
}

// 非法尺寸不能污染状态。device.Size() 在 ROM 异常/shell 超时时会返回 0,
// 一旦写进去,之后每次点击都算到左上角,而且悄无声息。
func TestRejectsInvalidSize(t *testing.T) {
	Set(1080, 1920)
	for _, bad := range [][2]int{{0, 0}, {-1, 500}, {800, 0}} {
		Set(bad[0], bad[1])
		if cw, ch := Get(); cw != 1080 || ch != 1920 {
			t.Fatalf("非法值 %v 污染了尺寸:%dx%d", bad, cw, ch)
		}
	}
}
