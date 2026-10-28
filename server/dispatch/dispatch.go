// Package dispatch —— 把「素材」派发到「设备」:选模板 → 按素材展开插槽 → 下发回放。
//
// 这一层存在的意义是把三样东西缝起来,而它们各自都不该知道对方:
//   - materials:只管内容(标题/正文/图),不知道有流程这回事
//   - flows:只管步骤和执行,不知道"素材"是什么
//   - hub:只管把命令送到设备
//
// 缝合点就一个:素材 → SlotData。之前这段逻辑写在 expand.go 的 Go 循环里,
// 相当于把"小红书怎么选图"焊死在代码里;现在规则搬进流程 JSON 的「每项」,
// 这里只负责把素材摊平成插槽数据。
package dispatch

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"autogov1/server/flows"
	"autogov1/server/materials"
)

// 插槽名约定。模板里写哪个名字,这里就要给哪个名字准备数据。
//
// 图片为什么是两个插槽:下载步在流程最开头(要趁 App 还没启动),勾选步在切完
// 相册文件夹之后,中间隔着整段导航。同一批图、两个位置,所以是两个插槽各就各位。
const (
	SlotImageDownload = "图片下载"
	SlotImagePick     = "图片勾选"
)

// Request 一次派发请求。
type Request struct {
	MaterialIDs []string `json:"materialIds"`

	// Flow 直接点名流程。留空则按【平台 + 类型】查(见 resolveFlow)——
	// 挑素材发布走后者:素材标着平台,用户选了类型,不用记流程叫什么名字。
	Flow string `json:"flow"`

	// Type 发布类型:图文 | 文字 | 视频 | 闲置 …… 就是流程的「意图」。
	// 和 Platform 一起当查询键;Flow 非空时忽略。
	Type string `json:"type,omitempty"`

	DeviceIDs []string `json:"deviceIds"`
	Pair      string   `json:"pair"`    // one=一对一(素材依次配设备) | all=每台都发全部
	Preview   bool     `json:"preview"` // true=只展开不下发,给界面看最终步骤

	// Intent 非空 = 走【AI 学/回放】模式(B):不按固定 Flow 派发,而是按 平台+意图 查库,
	// 命中已学流程就回放(+自愈),没学过就让 AI 现场做一遍、把过程编译成 flow 入库。
	// 由 main.handleDispatch 分流到 handleAIPublish;dispatch 包本身不认识 brain。
	Intent   string `json:"intent,omitempty"`
	Platform string `json:"platform,omitempty"` // 空则取素材自带的第一个平台

	// Finish 末尾怎么收:"发布"=真点发笔记(公开)| "草稿"=点存草稿(存草稿箱,可删,不公开)
	// | 空/其它="停"(停在发布页,最安全,默认)。流程里「发笔记」默认禁用,这里按需改。
	Finish string `json:"finish,omitempty"`
}

// resolveFlow 决定这次派发跑哪条流程。两种给法:
//
//   - 显式 flow 名 —— 界面上直接挑流程时用,行为跟以前完全一样
//   - 平台 + 类型 —— 挑素材发布时用:素材自己标着发哪个平台,类型是用户选的
//     (图文/文字/视频/闲置),两个一查就定了流程
//
// 【为什么不继续在前端写那张 类型→流程名 的表】原来就是那么干的
// (ChatPanel 的 TYPE_FLOW),三条小红书流程名写死在前端 —— 挑一条【闲鱼】素材
// 点发布,照样派发「小红书图文」去打开小红书。流程库是数据,不该有一份副本
// 躺在前端;加一个平台也不该去改前端常量。
func resolveFlow(req Request, source planSource) (*flows.Flow, error) {
	if req.Flow != "" {
		f, err := source.getFlow(req.Flow)
		if err != nil {
			return nil, fmt.Errorf("流程「%s」读取失败: %w", req.Flow, err)
		}
		return f, nil
	}
	if req.Type == "" {
		return nil, fmt.Errorf("没选流程,也没给发布类型 —— 两者至少给一个")
	}
	platform := req.Platform
	if platform == "" {
		// 平台没显式给,就问素材自己 —— 它上面本来就标着适用平台。
		//
		// 多个平台时取第一个。这是个【默认】不是规则:一条素材同时标了小红书和闲鱼、
		// 又要批量发到一堆设备时,该发哪个其实取决于设备上登录的是什么账号,
		// 那件事得等设备档案里有"这台机是什么号"才谈得上。在那之前,
		// 要发另一个平台就在派发时显式传 platform,别让它猜。
		m, err := source.getMaterial(req.MaterialIDs[0])
		if err != nil {
			return nil, fmt.Errorf("素材 %s 读取失败: %w", req.MaterialIDs[0], err)
		}
		if len(m.Platforms) == 0 {
			return nil, fmt.Errorf("素材「%s」没标适用平台,不知道该发到哪 —— 去素材里勾一个平台", m.Title)
		}
		platform = m.Platforms[0]
	}
	f, err := source.findFlow(platform, req.Type)
	if err != nil {
		return nil, fmt.Errorf("流程库里没有【%s · %s】这条流程(平台=%s 意图=%s)", platform, req.Type, platform, req.Type)
	}
	return f, nil
}

// Job 一台设备要跑的一份活。
type Job struct {
	Revision   string `json:"flowRevision,omitempty"`
	work       *WorkJob
	DeviceID   string            `json:"deviceId"`
	MaterialID string            `json:"materialId"`
	Title      string            `json:"title"`
	Steps      []flows.Step      `json:"steps"`
	Params     map[string]string `json:"params"`
}

// Plan 派发计划:每台设备一份,展开好、可直接执行。
type Plan struct {
	Flow string `json:"flow"`
	Jobs []Job  `json:"jobs"`
}

// BuildPlan 生成派发计划(不执行)。
//
// 全部校验在这里做完再返回,不做"边发边报错" —— 一半设备跑起来另一半失败,
// 事后要人工分辨谁发了谁没发,比整批拒绝麻烦得多。
//
// token 是设备下载素材图要带的凭证:/materials/img 走了鉴权,而设备端 download_file
// 发的是裸 GET(带不了 Authorization 头),不带凭证必被 401。见 absURL。
func BuildPlan(req Request, baseURL, token string) (*Plan, error) {
	return buildPlan(req, baseURL, token, planSource{flows.Get, flows.FindByIntent, materials.Get})
}

type planSource struct {
	getFlow     func(string) (*flows.Flow, error)
	findFlow    func(string, string) (*flows.Flow, error)
	getMaterial func(string) (*materials.Material, error)
}

// BuildPlanFor 将流程、素材读取固定到同一租户，不能从请求体读取归属。
func BuildPlanFor(tenant string, req Request, baseURL, token string) (*Plan, error) {
	f, err := flows.ForTenant(tenant)
	if err != nil {
		return nil, err
	}
	m, err := materials.ForTenant(tenant)
	if err != nil {
		return nil, err
	}
	return buildPlan(req, baseURL, token, planSource{f.Get, f.FindByIntent, m.Get})
}

func buildPlan(req Request, baseURL, token string, source planSource) (*Plan, error) {
	if len(req.MaterialIDs) == 0 {
		return nil, fmt.Errorf("没选素材")
	}
	if len(req.DeviceIDs) == 0 {
		return nil, fmt.Errorf("没选设备")
	}
	f, err := resolveFlow(req, source)
	if err != nil {
		return nil, err
	}

	pairs, err := pairUp(req.MaterialIDs, req.DeviceIDs, req.Pair)
	if err != nil {
		return nil, err
	}

	plan := &Plan{Flow: f.Name}
	for _, p := range pairs {
		m, err := source.getMaterial(p.material)
		if err != nil {
			return nil, fmt.Errorf("素材 %s 读取失败: %w", p.material, err)
		}
		steps, err := flows.ExpandSlots(f, slotDataOf(m, baseURL, token))
		if err != nil {
			// 把素材名带上:界面上一堆素材,只说"插槽没数据"没法定位是哪条
			return nil, fmt.Errorf("素材「%s」展开失败: %w", m.Title, err)
		}
		steps = applyFinish(steps, req.Finish) // 按请求把末尾收成 发布 / 草稿 / 停(见下)
		plan.Jobs = append(plan.Jobs, Job{
			Revision:   f.Revision,
			DeviceID:   p.device,
			MaterialID: m.ID,
			Title:      m.Title,
			Steps:      steps,
			Params:     paramsOf(m),
		})
	}
	return plan, nil
}

type pair struct{ material, device string }

// pairUp 把素材和设备配对成一份份"活"。
//
//   - each(依次发):选中的每条素材都发给每台设备。同一台设备上的多份活【按顺序排队】,
//     一条发完再发下一条 —— 这是"多选素材发给一个号"的常用形态。
//   - one(一对一):第 i 条素材发给第 i 台设备,每个号发不同内容(养号铺量)。
//
// 顺序很关键:同一台设备的活必须按【选择顺序】连续排列,执行层才能照着这个次序
// 一条条跑。所以外层循环是设备、内层是素材 —— 反过来的话同台设备的活会被
// 其它设备的活隔开,排队顺序就乱了。
func pairUp(mats, devs []string, mode string) ([]pair, error) {
	var out []pair
	switch mode {
	case "", "each", "all": // all 是旧名字,保留兼容已保存的请求
		for _, d := range devs {
			for _, m := range mats {
				out = append(out, pair{m, d})
			}
		}
	case "one":
		if len(mats) > len(devs) {
			return nil, fmt.Errorf("一对一派发:素材 %d 条多于设备 %d 台,多出来的没设备可发(想都发给同一台请改用「依次发」)",
				len(mats), len(devs))
		}
		for i, m := range mats {
			out = append(out, pair{m, devs[i]})
		}
	default:
		return nil, fmt.Errorf("未知的配对方式 %q(可用:each 依次发 | one 一对一)", mode)
	}
	return out, nil
}

// slotDataOf 把素材摊平成插槽数据。
//
// 图片 URL 必须补成【设备能访问的绝对地址】:agent 在手机上跑,
// "/materials/img/x.jpg" 这种相对路径它请求不到 —— 表现为下载失败,
// 而错误信息只会说"下载失败",看不出是地址没补全。
func slotDataOf(m *materials.Material, baseURL, token string) flows.SlotData {
	// 下载顺序要【倒着来】。
	//
	// 相册按 date_modified 倒序显示(最新的排第一格),而下载是一张张落地的,
	// 最后下的那张时间最新 —— 顺着下的话素材的最后一张会占据第一格,
	// 我们勾「第 1 张」勾到的就是它,它还会成为笔记封面。真机实测:
	//   p1=1786430840  p2=…842  p3=…844  p4=…847   界面第一格是 p4
	//
	// 倒着下就正过来了:素材第一张最后落地、时间最新、排在第一格。
	// 也可以改成"按位置反向勾选",但那要依赖相册的排序规则不变;
	// 控制落地时间只依赖"后写的更新"这一条,稳得多。
	// 主图排到最前:小红书拿第一张当封面。素材里指定了哪张是主图,
	// 它就该是封面 —— 而不是"当初上传时排在最前的那张"。
	order := coverFirst(m)

	n := len(order)
	imgs := make([]flows.SlotItem, 0, n)
	for i := n - 1; i >= 0; i-- {
		imgs = append(imgs, flows.SlotItem{
			"url": absURL(order[i], baseURL, token),
			// 文件名带【素材里的序号】而不是下载序号:倒着下的话两者正好相反,
			// 文件名跟着下载序号走会变成 p1.jpg 是最后一张,排查时极易看错。
			"序": strconv.Itoa(i + 1),
		})
	}

	// 勾选仍按【正序】:此时相册第一格已经是素材第一张,
	// 依次勾 1、2、3 得到的就是素材本来的顺序,而小红书按勾选顺序排版。
	picks := make([]flows.SlotItem, 0, n)
	for range m.Images {
		picks = append(picks, flows.SlotItem{})
	}
	return flows.SlotData{
		SlotImageDownload: imgs,
		SlotImagePick:     picks,
	}
}

// absURL 把素材图的相对地址补成设备够得着的绝对地址,并给【我们自己服务器】的图追加下载凭证。
//
// 为什么要 token:/materials/img 走了鉴权,而设备端 download_file 发的是裸 GET
// (带不了 Authorization 头),不带凭证必被 401。凭证只以 ?token= 追加到我们自己的地址上;
// http(s):// 的公网直链原样放行 —— 那不是我们的服务器,既不需要、也不该带上我们的 token。
func absURL(src, base, token string) string {
	if src == "" || strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
		return src
	}
	u := strings.TrimSuffix(base, "/") + "/" + strings.TrimPrefix(src, "/")
	if token != "" {
		sep := "?"
		if strings.Contains(u, "?") {
			sep = "&"
		}
		u += sep + "token=" + url.QueryEscape(token)
	}
	return u
}

// paramsOf 素材内容 → 变量槽的值。
//
// 同一份内容给出多个别名,让不同业务的流程各按自己的说法取:
//
//	发布流程要「标题」「正文」;种草流程要「关键词」「话术」。
//
// 为什么不是给素材加字段:素材本身就是"一段文字 + 可选的图",
// 叫什么取决于用在哪儿 —— 同一条"露营装备"在发布流程里是标题、
// 在种草流程里是搜索词。加字段等于把用途焊进数据结构,
// 以后每来一个业务就要加一对字段,而它们存的其实是同一个东西。
func paramsOf(m *materials.Material) map[string]string {
	p := map[string]string{
		// 发布流程用
		"标题": m.Title,
		"正文": m.Body,
		// 种草流程用(同一份内容的另一种叫法)
		"关键词": m.Title,
		"话术":  m.Body,
	}
	// 商品属性(价格/成色/库存…)按【原名】进变量槽:流程里写 "变量":"价格" 就能取到。
	//
	// 放在内置别名【之后】是有意的 —— 同名时以素材自己填的为准。
	// 上面那几个是我们替用户猜的映射(标题→关键词),extras 是用户明确填的,
	// 猜的不该盖过明确写的。
	for k, v := range m.Extras {
		if k != "" {
			p[k] = v
		}
	}
	return p
}

// coverFirst 返回把主图挪到首位后的图片列表。
//
// 小红书拿第一张当封面,所以"哪张是主图"必须能由用户指定 ——
// 而不是只能靠调整上传顺序来间接控制。Cover 越界或没设时按原顺序。
// applyFinish 按请求改流程末尾的「发笔记」这一步(种子里它默认禁用=停在发布页)。
//
//	"发布" → 真点发笔记(笔记公开到账号,不可逆)
//	"草稿" → 改成点「存草稿」(存进草稿箱,可删,不公开)
//	其它   → 保持禁用(停在发布页,最安全)
//
// 【怎么找到那一步】按 Step.Submit 标记找,不按按钮文字找。
// 按文字找的老写法只认「发笔记」,而闲鱼的提交按钮叫「发布」—— 加一个平台
// 就得回来补一个字符串,漏了不会报错,只会让那条流程的安全开关静默失效。
// 老模板没有标记,所以「发笔记」仍然认,不用回头改数据。
//
// 找不到提交步就什么都不做(纯浏览类流程本来就没有)。
func applyFinish(steps []flows.Step, finish string) []flows.Step {
	for i := range steps {
		if !steps[i].Submit && steps[i].Val != "发笔记" {
			continue
		}
		switch finish {
		case "发布":
			steps[i].Off = false // 真点发笔记(小红书发笔记是直接发,无二次确认)
			return steps
		case "草稿":
			// 点「存草稿」会弹「确认保存笔记至草稿箱吗?」→ 必须再点【确定】才真存(真机实测)。
			// 所以把这一步换成两步:存草稿 → 确定。确定标可选,个别版本不弹时不至于卡死。
			//
			// 【这两步是照小红书实测写的,闲鱼没验过】闲鱼的「存草稿」在顶栏,
			// 点下去弹不弹确认框未知。确定那步标了可选,所以不弹也不会卡住;
			// 真要把闲鱼的草稿路径做扎实,得像发布流程那样上真机走一遍。
			draft := []flows.Step{
				{Do: "控件点", Val: "存草稿", By: "text"},
				{Do: "等", Sec: 1},
				{Do: "控件点", Val: "确定", By: "text", Opt: true},
			}
			out := append([]flows.Step{}, steps[:i]...)
			out = append(out, draft...)
			return append(out, steps[i+1:]...)
		default:
			steps[i].Off = true // 停在发布页(默认,最安全)
			return steps
		}
	}
	return steps
}

func coverFirst(m *materials.Material) []string {
	out := make([]string, len(m.Images))
	copy(out, m.Images)
	c := m.Cover
	if c <= 0 || c >= len(out) {
		return out // 0 或越界 = 第一张就是主图,不用动
	}
	cover := out[c]
	rest := append(out[:c:c], out[c+1:]...)
	return append([]string{cover}, rest...)
}
