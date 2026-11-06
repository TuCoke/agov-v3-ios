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
	for _, id := range []string{"device-check", "weather-search", "douyin-daily-browse"} {
		if _, ok := catalog.Lookup(id, "1.0.0"); !ok {
			t.Fatal("缺少内置模板", id)
		}
	}
}
