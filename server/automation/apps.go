package automation

import "strings"

// 常见应用「显示名 -> 包名」表(直接拉起 App 用)。以小米 MIUI + 大厂 App 为主;
// 表里没有的,填包名(含 "." 当包名透传)。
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

// ResolvePackage 把用户输入解析成包名:含 "." 视作包名直接用;否则查别名表(忽略大小写/空格)。
func ResolvePackage(input string) (string, bool) {
	s := strings.TrimSpace(input)
	if s == "" {
		return "", false
	}
	if strings.Contains(s, ".") {
		return s, true
	}
	key := strings.ToLower(strings.ReplaceAll(s, " ", ""))
	for name, pkg := range appAliases {
		if strings.ToLower(name) == key {
			return pkg, true
		}
	}
	return "", false
}
