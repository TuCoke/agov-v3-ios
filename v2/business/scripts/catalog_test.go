package scripts

import (
	"autogov1/v2/adapters/jsrunner"
	"testing"
)

// 内置模板只保留最新版本。
//
// 【为什么删旧版】同一个模板 ID 挂两个版本时，控制台会并排显示两张卡，
// 用户不知道该点哪个（真机反馈：闲鱼、抖音各出现两张）。旧版的风险在于
// 它对应的是已被修复的旧页面结构，选它等于继续踩已经修过的坑。
//
// 代价必须知道：删除后，仍绑定旧版本的定时任务会以"固定模板版本或摘要不可用"
// 失败——这是有意的，不允许"删了旧版还悄悄换新代码重放"。
func TestEmbeddedTemplatesOnlyKeepLatestVersion(t *testing.T) {
	catalog, err := jsrunner.Load(Files())
	if err != nil {
		t.Fatal(err)
	}
	// 固定工具模板保持 1.0.0；业务模板只保留最新版本。
	for _, want := range []struct{ id, version string }{
		{"device-check", "1.0.0"},
		{"weather-search", "1.0.0"},
		{"douyin-daily-browse", "1.1.0"},
		{"xianyu-daily-research", "1.0.4"},
		{"xhs-daily-nurture", "1.0.0"},
		{"xhs-publish-images", "1.0.0"},
	} {
		if _, ok := catalog.Lookup(want.id, want.version); !ok {
			t.Fatalf("缺少内置模板 %s@%s", want.id, want.version)
		}
	}
	for _, gone := range []struct{ id, version string }{
		{"douyin-daily-browse", "1.0.0"},
		{"xianyu-daily-research", "1.0.1"},
		{"xianyu-daily-research", "1.0.2"},
		{"xianyu-daily-research", "1.0.3"},
	} {
		if _, ok := catalog.Lookup(gone.id, gone.version); ok {
			t.Fatalf("旧版本仍在：%s@%s，应只保留最新版", gone.id, gone.version)
		}
	}
}
