package scripts

import (
	"autogov1/v2/adapters/jsrunner"
	"testing"
)

func TestEmbeddedTemplatesAreValid(t *testing.T) {
	catalog, err := jsrunner.Load(Files())
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"device-check", "weather-search", "douyin-daily-browse", "xianyu-daily-research"} {
		if _, ok := catalog.Lookup(id, "1.0.0"); !ok {
			t.Fatal("缺少内置模板", id)
		}
	}
	// 新旧版本同时保留；已有计划仍可解析旧摘要，新任务可明确选择随机区间版。
	oldTemplate, _ := catalog.Lookup("douyin-daily-browse", "1.0.0")
	randomTemplate, ok := catalog.Lookup("douyin-daily-browse", "1.1.0")
	if !ok || randomTemplate.Digest() == oldTemplate.Digest() {
		t.Fatal("缺少随机区间新版或未形成独立摘要")
	}
}
