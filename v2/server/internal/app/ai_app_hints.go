package app

// 给 AI 任务准备"应用提示"。
//
// 【为什么需要】
// autoglm-phone 的模型是纯视觉的：它只看得到当前这一帧屏幕，**不知道设备上装了什么**。
// 用户说"记录到笔记中"，它只能按常识猜应用名 —— 真机上就猜成了「小米笔记」「飞书」，
// 而设备上实际装的是「笔记」(com.miui.notes)，飞书根本没装，于是白烧 20 多步。
//
// 【为什么不把 app_list 全量丢给它】
// 一台小米装了 100+ 个包，全量是 5000+ 字符，既烧 token 又把注意力打散
// （tools.go 里 list_apps 的注释已经写过这个教训）。所以：
//   我们自己拉全量 → 用正则/关键词过滤出"和这次任务相关"的那几条 → 只发这几条。
//
// 【喂给谁】
// 模型走的是文本动作协议（不传 tools），没法让它自己去查；所以把结果拼进任务描述，
// 作为一行"已知信息"。这样它看到的就是"本机有：笔记(com.miui.notes)"，
// 而不是靠猜。

import (
	"context"
	"encoding/json"
	"regexp"
	"sort"
	"strings"
	"time"

	"autogov1/v2/protocol"
)

type installedApp struct {
	Pkg   string `json:"pkg"`
	Label string `json:"label"`
}

// 类目关键词 → 期望的应用特征。用户说的是"笔记""天气"这种类目词，
// 而设备上的应用名不一定一样（有的叫"便签"、有的叫"记事本"）。
var appCategoryHints = []struct {
	keywords []string
	// 应用名或包名里出现这些就算命中（正则，小写匹配）
	match string
}{
	{[]string{"笔记", "备忘", "记下来", "记录到", "便签"}, `笔记|便签|备忘|note|memo|keep`},
	{[]string{"天气"}, `天气|weather`},
	{[]string{"浏览器", "网页", "搜索"}, `浏览器|browser`},
	{[]string{"日历", "日程", "提醒"}, `日历|日程|calendar`},
	{[]string{"闹钟", "时钟"}, `时钟|闹钟|clock`},
	{[]string{"相机", "拍照", "截图"}, `相机|camera`},
	{[]string{"相册", "图片", "照片"}, `相册|图库|gallery|photos`},
	{[]string{"地图", "导航"}, `地图|导航|map`},
	{[]string{"音乐", "听歌"}, `音乐|music`},
	{[]string{"微信"}, `微信|wechat|weixin`},
	{[]string{"支付宝", "付款"}, `支付宝|alipay`},
	{[]string{"短信", "消息"}, `短信|消息|message|sms`},
	{[]string{"电话", "拨号", "打电话"}, `拨号|电话|dialer|phone`},
	{[]string{"设置"}, `设置|settings`},
	{[]string{"抖音"}, `抖音|aweme`},
	{[]string{"文件", "文档"}, `文件|文档|file|doc`},
	{[]string{"邮件", "邮箱"}, `邮件|邮箱|mail`},
	{[]string{"计算器"}, `计算器|calculator`},
}

// cjkRun 抓连续中文片段（2~6 字），用来和已安装应用名做双向包含匹配。
var cjkRun = regexp.MustCompile(`[\p{Han}]{2,6}`)

// filterRelevantApps 从已安装应用里挑出和任务相关的几条。
//
// 规则（按优先级）：
//  1. 任务描述里【直接出现】的应用名（双向包含）—— 最可信；
//  2. 任务描述里出现类目词（笔记/天气/浏览器…）→ 按类目正则在名/包里找；
//  3. 都没有 → 返回空，宁可不提示，也不要塞一堆无关的进去。
func filterRelevantApps(prompt string, apps []installedApp, limit int) []installedApp {
	if limit <= 0 {
		limit = 8
	}
	seen := map[string]bool{}
	var out []installedApp
	add := func(a installedApp) {
		if a.Pkg == "" || seen[a.Pkg] || len(out) >= limit {
			return
		}
		seen[a.Pkg] = true
		out = append(out, a)
	}

	// ① 直接命中：描述里出现的名字
	for _, a := range apps {
		name := strings.TrimSpace(a.Label)
		if len([]rune(name)) < 2 {
			continue
		}
		if strings.Contains(prompt, name) {
			add(a)
		}
	}

	// ② 类目命中
	promptLower := strings.ToLower(prompt)
	for _, cat := range appCategoryHints {
		hit := false
		for _, k := range cat.keywords {
			if strings.Contains(prompt, k) {
				hit = true
				break
			}
		}
		if !hit {
			continue
		}
		re, err := regexp.Compile(cat.match)
		if err != nil {
			continue
		}
		for _, a := range apps {
			if len(out) >= limit {
				break
			}
			target := strings.ToLower(a.Label + " " + a.Pkg)
			if re.MatchString(target) {
				add(a)
			}
		}
	}

	// ③ 描述里的中文片段和应用名互相包含（"写到记事本里" vs "记事本"）
	if len(out) < limit {
		for _, seg := range cjkRun.FindAllString(prompt, -1) {
			for _, a := range apps {
				if len(out) >= limit {
					break
				}
				name := a.Label
				if len([]rune(name)) >= 2 && (strings.Contains(name, seg) || strings.Contains(seg, name)) {
					add(a)
				}
			}
		}
	}
	// 用户自己装的排前面（app_list 已经这么排了，这里只做稳定排序，别打乱）
	sort.SliceStable(out, func(i, j int) bool { return false })
	_ = promptLower
	return out
}

// appHintLine 拉一次应用列表，过滤出相关的，拼成一行提示。
// 失败返回空串 —— 这只是"锦上添花"，不能因为它让任务跑不起来。
func appHintLine(ctx context.Context, device, prompt string, limit int) string {
	reply, err := h.QueryContext(ctx, device, &protocol.Cmd{Cmd: "app_list"}, 15*time.Second)
	if err != nil || !reply.OK || len(reply.Data) == 0 {
		return ""
	}
	var apps []installedApp
	if err := json.Unmarshal(reply.Data, &apps); err != nil {
		return ""
	}
	picked := filterRelevantApps(prompt, apps, limit)
	if len(picked) == 0 {
		return ""
	}
	parts := make([]string, 0, len(picked))
	for _, a := range picked {
		if a.Label != "" {
			parts = append(parts, a.Label+"("+a.Pkg+")")
		} else {
			parts = append(parts, a.Pkg)
		}
	}
	return "本机已安装且与本次任务相关的应用：" + strings.Join(parts, "、") +
		"。打开应用时请直接使用这些名字，不要猜测不存在的应用。"
}
