package profiles

import "testing"

func TestIOSNamesDoNotUseAndroidFallback(t *testing.T) {
	apps := []InstalledApp{{Pkg: "com.apple.purplebuddy", Label: "设置"}, {Pkg: "com.apple.Preferences", Label: "设置"}, {Pkg: "com.example.my-app", Label: "示例"}}
	for _, name := range []string{"设置", "系统设置"} {
		if id, ok := MatchIOSInstalled(name, apps); !ok || id != "com.apple.Preferences" {
			t.Fatal("iOS 同名应用没有选中实际系统设置", id, ok)
		}
	}
	if id, ok := MatchIOSInstalled("com.example.my-app", apps); !ok || id != "com.example.my-app" {
		t.Fatal("合法 iOS bundleId 被 Android 格式误拦")
	}
	if _, ok := MatchIOSInstalled("设置", nil); ok {
		t.Fatal("iOS 名称解析猜测了未安装的应用")
	}
	if id, ok := ResolvePackage("设置"); !ok || id != "com.android.settings" {
		t.Fatal("安卓原有名称映射被改变")
	}
}
