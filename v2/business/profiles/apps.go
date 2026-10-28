// Package profiles 管理随产品分发的应用别名和确定性匹配规则。
package profiles

import (
	"regexp"
	"strings"
)

var packagePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*)+$`)

// ValidPackage 只接受 Android 包标识，避免把网址或任意带点文本当成包名。
func ValidPackage(value string) bool { return len(value) <= 255 && packagePattern.MatchString(value) }

var appAliases = map[string]string{
	"微信": "com.tencent.mm", "qq": "com.tencent.mobileqq", "支付宝": "com.eg.android.AlipayGphone",
	"淘宝": "com.taobao.taobao", "京东": "com.jingdong.app.mall", "抖音": "com.ss.android.ugc.aweme",
	"快手": "com.smile.gifmaker", "微博": "com.sina.weibo", "百度": "com.baidu.searchbox",
	"高德地图": "com.autonavi.minimap", "美团": "com.sankuai.meituan", "拼多多": "com.xunmeng.pinduoduo",
	"bilibili": "tv.danmaku.bili", "哔哩哔哩": "tv.danmaku.bili",
	// 小米 MIUI 内置
	"设置": "com.android.settings", "浏览器": "com.android.browser", "应用商店": "com.xiaomi.market",
	"手机管家": "com.miui.securitycenter", "安全中心": "com.miui.securitycenter", "相册": "com.miui.gallery",
	"相机": "com.android.camera", "音乐": "com.miui.player", "时钟": "com.android.deskclock",
	"日历": "com.android.calendar", "计算器": "com.miui.calculator", "文件管理": "com.android.fileexplorer",
	"主题壁纸": "com.android.thememanager", "主题": "com.android.thememanager", "天气": "com.miui.weather2",
	"电话": "com.android.contacts", "信息": "com.android.mms", "短信": "com.android.mms",
}

// ResolvePackage 只解析合法包标识或产品内置别名；实际安装情况由设备适配器核对。
func ResolvePackage(input string) (string, bool) {
	s := strings.TrimSpace(input)
	if s == "" {
		return "", false
	}
	if ValidPackage(s) {
		return s, true
	}
	key := normalize(s)
	for name, pkg := range appAliases {
		if normalize(name) == key {
			return pkg, true
		}
	}
	return "", false
}

func normalize(s string) string {
	return strings.ToLower(strings.NewReplacer(" ", "", "-", "", "_", "").Replace(strings.TrimSpace(s)))
}

// InstalledApp 是设备实际报告的应用，不携带租户配置或密钥。
type InstalledApp struct {
	Pkg   string `json:"pkg"`
	Label string `json:"label"`
}

// MatchInstalled 只在唯一命中时返回；重复标签和模糊歧义必须由用户指定包名。
func MatchInstalled(input string, apps []InstalledApp) (string, bool) {
	value := strings.TrimSpace(input)
	if value == "" {
		return "", false
	}
	key := normalize(value)
	exact, loose := map[string]bool{}, map[string]bool{}
	known, hasKnown := ResolvePackage(value)
	knownInstalled := false
	for _, app := range apps {
		if !ValidPackage(app.Pkg) {
			continue
		}
		if hasKnown && app.Pkg == known {
			knownInstalled = true
		}
		label := normalize(app.Label)
		if app.Pkg == value || (label != "" && label == key) {
			exact[app.Pkg] = true
		}
		if label != "" && (strings.Contains(label, key) || strings.Contains(key, label)) {
			loose[app.Pkg] = true
		}
	}
	if len(exact) == 1 {
		for pkg := range exact {
			return pkg, true
		}
	}
	if len(exact) > 1 {
		return "", false
	}
	if knownInstalled {
		return known, true
	}
	if len(loose) == 1 {
		for pkg := range loose {
			return pkg, true
		}
	}
	return "", false
}
