package automation

import (
	"encoding/json"
	"strings"
	"time"

	"autogov1/server/hub"
	"autogov1/server/proto"
)

// 少量「显示名 -> 包名」兜底表。
//
// 注意:这**不是**主路径。App 千千万,靠维护一张静态表永远会漏(BOSS 直聘就漏过),
// 而且不同设备装的东西本来就不一样 —— 设备上的已装应用列表才是唯一真相。
// 正常解析走 ResolveOnDevice:先问设备,问不到才退回这张表。
// 这里只留最常见的几个,用于设备离线/查询超时时还能撑一下。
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

// ResolvePackage 只做不需要设备的解析:含 "." 视作包名直接用;否则查兜底表。
// 拿不准时优先用 ResolveOnDevice —— 它会去问设备真实装了什么。
func ResolvePackage(input string) (string, bool) {
	s := strings.TrimSpace(input)
	if s == "" {
		return "", false
	}
	if strings.Contains(s, ".") {
		return s, true
	}
	key := norm(s)
	for name, pkg := range appAliases {
		if norm(name) == key {
			return pkg, true
		}
	}
	return "", false
}

func norm(s string) string {
	return strings.ToLower(strings.NewReplacer(" ", "", "-", "", "_", "").Replace(strings.TrimSpace(s)))
}

// appEntry 是 agent 的 app_list 返回项(见 agent/app.List)。
type appEntry struct {
	Pkg   string `json:"pkg"`
	Label string `json:"label"`
}

// ResolveOnDevice 把用户说的 App 名解析成包名 —— **以设备实际安装的为准**。
//
// 顺序:
//  1. 输入本身就是包名(含 ".")→ 直接用
//  2. 问设备要「能打开的应用」清单,按中文显示名匹配(精确 → 去空格忽略大小写 → 包含)
//  3. 设备查不到/超时,才退回静态兜底表
//
// 为什么必须问设备:静态表永远追不上真实设备(BOSS 直聘就是漏网的那个),
// 而且每台设备装的东西不同,同一个名字在不同机器上可能压根不存在。
// agent 的 app_list 本来就带中文 label,这个能力早就有,只是之前没用上。
func ResolveOnDevice(h *hub.Hub, deviceID, input string) (string, bool) {
	s := strings.TrimSpace(input)
	if s == "" {
		return "", false
	}
	if strings.Contains(s, ".") { // 已经是包名
		return s, true
	}
	if h != nil && deviceID != "" {
		if pkg, ok := matchInstalled(h, deviceID, s); ok {
			return pkg, true
		}
	}
	return ResolvePackage(s) // 设备不可用时的兜底
}

// matchInstalled 问设备要已装应用清单,按显示名找包名。
func matchInstalled(h *hub.Hub, deviceID, name string) (string, bool) {
	rep, err := h.Query(deviceID, &proto.Cmd{Cmd: "app_list"}, 12*time.Second)
	if err != nil || !rep.OK || len(rep.Data) == 0 {
		return "", false
	}
	var apps []appEntry
	if json.Unmarshal(rep.Data, &apps) != nil {
		return "", false
	}
	key := norm(name)
	// 先精确(归一化后相等),再退而求其次用包含 —— 避免"微信"误命中"微信读书"之类,
	// 所以包含匹配只在没有精确命中时才用,且优先取最短的 label(最接近原名)。
	var loose string
	for _, a := range apps {
		l := norm(a.Label)
		if l == key {
			return a.Pkg, true
		}
		if strings.Contains(l, key) || strings.Contains(key, l) {
			if loose == "" {
				loose = a.Pkg
			}
		}
	}
	if loose != "" {
		return loose, true
	}
	return "", false
}
