package main

import (
	"fmt"
	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/files"
	"path/filepath"
	"sort"
	"strings"
)

func resolveTargets() []target {
	list := app.GetList(false)
	sort.Slice(list, func(i, j int) bool { return list[i].PackageName < list[j].PackageName })
	specs := []struct {
		name, bundle, process string
		aliases               []string
		restart               bool
	}{
		 {"计算器", "com.apple.calculator", "Calculator", nil, true},
		  {"时钟", "com.apple.mobiletimer", "MobileTimer", nil, false},
		{"抖音", "com.ss.iphone.ugc.Aweme", "Aweme", []string{"抖音"}, false},
		 {"小红书", "com.xingin.discover", "", []string{"小红书"}, false},
		{"红果短视频", "", "", []string{"红果短剧", "红果免费短剧", "红果短视频", "红果"}, false},
	}
	var out []target
	for _, s := range specs {
		t := target{name: s.name, bundle: s.bundle, process: s.process, restart: s.restart}
		if t.bundle == "" || !app.IsInstalled(t.bundle) {
			var matches []app.AppInfo
			for _, a := range list {
				for _, alias := range s.aliases {
					if strings.Contains(a.AppName, alias) {
						matches = append(matches, a)
						break
					}
				}
			}
			if len(matches) == 1 {
				t.bundle = matches[0].PackageName
			} else {
				fmt.Printf("[应用匹配] %s：匹配到%d个候选，不猜包名；请修改 targets.go 指定Bundle ID\n", s.name, len(matches))
				for _, a := range matches {
					fmt.Printf("[候选] %s %s\n", a.AppName, a.PackageName)
				}
				t.bundle = ""
			}
		}
		if t.bundle != "" {
			t.installPath = app.GetInstallPath(t.bundle)
			if t.installPath != "" {
				if n, ok := files.GetPlistValue(filepath.Join(t.installPath, "Info.plist"), "CFBundleExecutable").(string); ok && n != "" {
					t.process = n
				}
			}
		}
		fmt.Printf("[目标] %s bundle=%s executable=%s\n", t.name, t.bundle, t.process)
		out = append(out, t)
	}
	return out
}
