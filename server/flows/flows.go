// Package flows —— 服务端 flow 模板库 + 回放引擎(带变量替换)。
//
// 设计(与 biz 录制器同一份 flow.json 互通):
//   - flow = 结构骨架 + 变量槽;内容(变量值)运行时注入,每次可不同。
//   - 输入类动作用「变量」字段引用变量名(内容槽);导航类用字面值(固定结构)。
//   - 回放引擎经 hub 下发到设备,不调 LLM、确定性。多租户预留 owner 字段(现恒 default)。
package flows

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Step 一步动作。JSON tag 用中文,和 biz/flow.go 的「动作」互通;额外加 变量/可选。
type Step struct {
	// 条件只读取运行变量，不执行表达式代码；工具输出可绑定为后续条件的变量。
	When *Condition `json:"条件,omitempty"`
	Tool *ToolCall  `json:"工具,omitempty"`
	Do   string     `json:"动作"`           // 打开App|点坐标|找字点|控件点|下载文件|输入中文|输入|滑动坐标|按键|等
	Val  string     `json:"值,omitempty"`  // 字面值(导航步)
	Var  string     `json:"变量,omitempty"` // 引用变量名(内容槽);非空时优先取 params[Var]
	X    float64    `json:"x,omitempty"`
	Y    float64    `json:"y,omitempty"`
	X2   float64    `json:"x2,omitempty"`
	Y2   float64    `json:"y2,omitempty"`
	Sec  float64    `json:"秒,omitempty"`
	Opt  bool       `json:"可选,omitempty"` // true=找不到/失败不中断(如权限框"取消")

	// Off=true 时【整步跳过】,连试都不试。
	//
	// 和「可选」是两回事,别混:可选是"失败了不中断",该点还是会点。
	// 发布这类不可逆动作必须用 Off —— 曾经在模板里写"可选=true 所以不会真发",
	// 那是错的:点得到就发出去了,而笔记公开在账号上只能手动删。
	Off bool `json:"禁用,omitempty"`

	// ---- 控件点(按无障碍选择器,比 OCR 找字稳:认的是控件属性不是屏幕像素)----
	By string `json:"by,omitempty"` // text|textContains|desc|descContains|id|idContains

	// Class 是【附加】过滤:在 By/Val 命中的基础上再要求控件类型匹配(后缀匹配,
	// 写 "TextView" 即可匹配 android.widget.TextView)。
	//
	// 为什么需要它:同一个页面上同样的文字可能出现两次,含义完全不同。
	// 小红书相册页就有两个「全部」—— 顶部的文件夹下拉(TextView)和标签栏的
	// 内容类型筛选(Button)。只按文字找必然点错一个,而 id 是混淆的
	// (0_resource_name_obfuscated)指望不上,class 是这里唯一能区分两者的属性。
	//
	// 之前这一处是用硬编码坐标绕过去的,换分辨率/字号就偏 —— 有跨机型硬性要求,不能留。
	Class string `json:"class,omitempty"`

	// Nth 取第几个命中(从 1 开始;留空和 "1" 都是第一个)。
	//
	// 为什么需要它:相册网格里每张图的勾选圈,选择器【完全一样】——
	// 闲鱼是 desc="选择",小红书那边干脆什么都没有。而多图发布恰恰要
	// "第 1 张、第 2 张、第 3 张"按顺序勾。光有选择器分不出第几个。
	//
	// 命中的节点按【阅读顺序】(先行后列)排,所以「第 N 个」就是人眼看到的第 N 个,
	// 而不是控件树的遍历顺序 —— 后者取决于视图层级,跟屏幕位置没有必然关系。
	//
	// 【为什么是字符串不是 int】它要能写成 "{{序号}}" 让插槽展开时填 ——
	// 插槽的占位符替换只作用于字符串字段,int 字段塞占位符连 JSON 都解析不过去。
	// 同样的取舍在「点网格图」的序号上已经做过一次(见 slot.go 末尾)。
	Nth string `json:"序号,omitempty"`

	// Submit 标记这一步是【提交步】—— 按下去内容就公开出去的那一步。
	//
	// 派发的「收尾方式」按这个标记找它(见 dispatch.applyFinish),而不是按按钮文字:
	// 小红书叫「发笔记」、闲鱼叫「发布」、抖音又是别的,每加一个平台就去 Go 里
	// 补一个字符串,迟早漏掉一个 —— 漏掉的后果不是报错,是那条流程的安全开关【静默失效】,
	// 默认就把东西发出去了。
	//
	// 提交步在模板里必须同时写 "禁用": true:标记只是让收尾逻辑找得到它,
	// 拦住它的是禁用。
	Submit bool `json:"提交,omitempty"`

	// Hit 是「控件点」的【点法】。留空 = 坐标点(默认),见 replay.go 那一段的说明。
	//
	// 只有一种情况该显式写 "动作":坐标点不到的控件 —— 被别的视图遮挡、
	// 尺寸为 0 但可点、或者在滚动容器的可视区之外。这些 performAction 照样能点,
	// 因为它压根不经过触摸分发。代价是那一步没有触摸事件(见下)。
	Hit string `json:"点法,omitempty"`

	// Note 是步骤备注(流程 JSON 里的「备注」)—— 【只给人看】。
	//
	// 它曾经兼任"喂给视觉模型的目标描述",真机上翻车了:闲鱼模板的备注写的是
	// "★ 屏幕上写的是「+添加优质」,而控件描述是「添加图片」—— 两者对不上,
	// 这就是为什么这条流程以 OCR 为准" —— 这是讲给维护者听的设计理由。
	// 模型收到后以为在跟人讨论方案,回了一整段"我需要更多信息才能帮助完成这个任务"
	// 的独白,一个 JSON 都没有,兜底直接失效(日志:🛟 AI 兜底不可用: 视觉输出无 JSON)。
	//
	// 注释解释"为什么这么写",指令描述"要点哪个东西",两者天然不是一句话。
	// 要给模型消歧信息,写下面的 Hint。
	Note string `json:"备注,omitempty"`

	// Hint 是【专门写给视觉模型】的目标描述,AI 兜底时用它(没写才退回 Val)。
	//
	// 只写"长什么样、在哪、和谁容易混",别写设计理由。比如:
	//   "页面上有两个「全部」,要顶部那个文件夹下拉,不是标签栏那个"
	//   "底部中间的黄色相机按钮"
	Hint string `json:"AI提示,omitempty"`

	// ---- 下载文件(素材图下发到设备相册)----
	URL  string `json:"url,omitempty"`
	Path string `json:"路径,omitempty"`
	Scan bool   `json:"入库,omitempty"` // true=通知媒体库扫描,相册里立刻可见

	// ---- 重试(对标 test.js:每步重试 6 次,不重试的脚本在真机上跑不过三次)----
	// 0 = 用默认值(见 replay.defaultTries),1 = 只做一次不重试。
	Tries int `json:"重试,omitempty"`

	// Prob 这一步的执行概率(0~1)。0 或省略 = 必定执行。
	//
	// 种草这类互动场景需要它:不能每条笔记都点赞、每条都评论 —— 一个真人不会
	// 见帖就赞、逢帖必评。写 0.6 就是六成概率点赞,剩下的跳过。
	// 几台设备跑同一条流程,做出来的动作组合各不相同,这比统一行为自然得多。
	//
	// 注意它和「可选」的区别:可选是"做了但失败也不中断",概率是"压根不做"。
	Prob float64 `json:"概率,omitempty"`

	// SecMax 配合 Sec 表示【随机区间】:实际等待在 [秒, 秒最大] 之间取。
	//
	// 固定间隔是最容易被聚类的特征之一 —— 几十台设备都以"每 8 秒一步"的节奏动作,
	// 时序上完全同步,而真人的停顿长短不一。留空则按固定值等。
	SecMax float64 `json:"秒最大,omitempty"`

	// Wait 这一步最多等多久(秒),0 = 用默认值(见 wait.go 的 waitTimeout)。
	//
	// 控件类动作会【轮询等待】目标出现,而不是查一次就判失败 —— 低配机、
	// 冷启动、后台压力大的时候,页面加载慢半拍是常态。个别天然更慢的步骤
	// (冷启后的首个控件、图片处理页)可以单独放宽,不必把全局值调大:
	// 全局调大意味着每个真正的失败都要多拖十几秒才暴露。
	Wait float64 `json:"等待,omitempty"`

	// ---- 插槽(动作 = "插槽" 时生效)----
	//
	// 变量槽解决的是"换个值",插槽解决的是"换个【数量】":素材有几张图,
	// 就要几条「下载文件」和几次「点网格图」,而这在变量槽里表达不出来。
	//
	// 展开方式:对素材的每一项,把 Each 里的步骤复制一份,替换其中的占位符。
	// 关键是【展开规则写在流程 JSON 里,不在 Go 代码里】—— 换个平台(抖音选图
	// 方式不同)只改模板,不动代码不重编译。原先这段逻辑是 expand.go 里的
	// for 循环,加个平台就得改 Go,流程长什么样在界面上也看不见。
	//
	// 同一个素材可以驱动【多个】插槽:图片的下载步在流程最开头,勾选步在切完
	// 文件夹之后,中间隔着导航 —— 所以不是"一个插槽塞一段",而是各就各位。
	Slot string `json:"插槽,omitempty"` // 插槽名,如 "图片下载" / "图片勾选"
	Each []Step `json:"每项,omitempty"` // 每一项要展开成的步骤(内含占位符)
}

// 点法取值。写中文是跟着这份 JSON 的其它字段走(动作名/值都是中文);
// 同时认英文 "action",免得从别处抄配置的人卡在一个字上。
const (
	HitCoord  = "坐标" // 默认:找到控件 → 取中心 → tap(带完整触摸指纹)
	HitAction = "动作" // performAction:无障碍动作,不产生 MotionEvent
)

// IsActionHit 判断这一步是否显式要求走 performAction。
func IsActionHit(hit string) bool { return hit == HitAction || hit == "action" }

// Flow 一个流程模板。
type Flow struct {
	Revision string   `json:"revision,omitempty"`
	Name     string   `json:"名称"`
	App      string   `json:"应用,omitempty"`
	Owner    string   `json:"owner,omitempty"` // 私有归属由服务端覆盖；内置模板使用 default。
	Vars     []string `json:"变量,omitempty"`    // 变量槽名(供 UI 生成填写表单)
	Steps    []Step   `json:"步骤"`

	// ---- 意图键 + 来源(进库后用;见 store/flow.go 与 B 方案)----
	// Platform+Intent 是"这条意图学过没"的查询键;Source=human|ai|template;
	// Status=draft|verified(AI 学出来先 draft,回放验证通过才 verified)。
	Platform string `json:"平台,omitempty"`
	Intent   string `json:"意图,omitempty"`
	Status   string `json:"状态,omitempty"`
	Source   string `json:"来源,omitempty"`
}

var (
	mu        sync.RWMutex
	dataDir   = "./data/flows" // 相对服务端工作目录(未注入 Store 时的磁盘回退)
	flowStore Store            // 注入后走库;nil = 走磁盘(测试/无库)
)

// ErrFlowNotFound 库/磁盘里没这条流程(Store 实现用它表示 not-found,替代 sql.ErrNoRows)。
var ErrFlowNotFound = errors.New("流程不存在")

// Store 是注入的流程持久化后端(main 接到 DB)。
//
// 旧方法由租户仓库工厂绑定范围；VersionedStore 扩展携带上下文和并发版本。
// 全局 UseStore 仅保留启动模板及本地兼容用途，云端请求使用 ForTenant。
// body 是整条 flow 的 JSON。GetFlow/FindFlowByIntent 找不到时返回 ErrFlowNotFound。
type Store interface {
	SaveFlow(name, platform, intent, body, status, source string) error
	GetFlow(name string) (body string, err error)
	ListFlowBodies() (bodies []string, err error)
	DeleteFlow(name string) error
	FindFlowByIntent(platform, intent string) (body string, err error)
}

// UseStore 注入持久化后端(main 起库后调)。传 nil 保持磁盘模式。
func UseStore(s Store) { mu.Lock(); flowStore = s; mu.Unlock() }

// SetDir 覆盖磁盘存储目录(测试/部署用;仅磁盘模式下生效)。
func SetDir(d string) { mu.Lock(); dataDir = d; mu.Unlock() }

func path(name string) string {
	safe := strings.NewReplacer("/", "_", "\\", "_", "..", "_").Replace(name)
	return filepath.Join(dataDir, safe+".json")
}

// List 列出全部流程(按名称排序)。owner 过滤预留(现全返回)。
func List() ([]*Flow, error) {
	mu.RLock()
	s, dir := flowStore, dataDir
	mu.RUnlock()
	if s != nil {
		bodies, err := s.ListFlowBodies()
		if err != nil {
			return nil, err
		}
		out := make([]*Flow, 0, len(bodies))
		for _, b := range bodies {
			var f Flow
			if json.Unmarshal([]byte(b), &f) == nil {
				out = append(out, &f)
			}
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
		return out, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []*Flow{}, nil
		}
		return nil, err
	}
	var out []*Flow
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var f Flow
		if json.Unmarshal(b, &f) == nil {
			out = append(out, &f)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Get 读一个流程。
func Get(name string) (*Flow, error) {
	mu.RLock()
	s := flowStore
	p := path(name)
	mu.RUnlock()
	var b []byte
	if s != nil {
		body, err := s.GetFlow(name)
		if err != nil {
			return nil, err
		}
		b = []byte(body)
	} else {
		var err error
		if b, err = os.ReadFile(p); err != nil {
			return nil, err
		}
	}
	var f Flow
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	return &f, nil
}

// FindByIntent 按 平台+意图 找一条流程 —— "小红书的图文发布"、"闲鱼的发闲置"
// 各是一条,派发时据此挑流程,不用在前端写死一张 类型→流程名 的表。
//
// 库模式走 Store 的意图索引;磁盘模式(测试/无库)退回扫全表 ——
// 两种模式【行为必须一致】,否则加一条流程在真机上能派、在测试里查不到,
// 这种差异排查起来比功能本身还费时间。流程总共几十条,扫一遍不值得优化。
func FindByIntent(platform, intent string) (*Flow, error) {
	mu.RLock()
	s := flowStore
	mu.RUnlock()
	if s != nil {
		body, err := s.FindFlowByIntent(platform, intent)
		if err != nil {
			return nil, err
		}
		var f Flow
		if err := json.Unmarshal([]byte(body), &f); err != nil {
			return nil, err
		}
		return &f, nil
	}
	list, err := List()
	if err != nil {
		return nil, err
	}
	for _, f := range list {
		if f.Platform == platform && f.Intent == intent {
			return f, nil
		}
	}
	return nil, ErrFlowNotFound
}

// Save 写一个流程(名称为主键)。
func Save(f *Flow) error {
	if f.Name == "" {
		return fmt.Errorf("流程缺少名称")
	}
	if f.Owner == "" {
		f.Owner = "default"
	}
	b, _ := json.MarshalIndent(f, "", "  ")
	mu.Lock()
	s := flowStore
	mu.Unlock()
	if s != nil {
		return s.SaveFlow(f.Name, f.Platform, f.Intent, string(b), f.Status, f.Source)
	}
	mu.Lock()
	defer mu.Unlock()
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return err
	}
	return os.WriteFile(path(f.Name), b, 0644)
}

// Delete 删一个流程。
func Delete(name string) error {
	mu.Lock()
	s := flowStore
	mu.Unlock()
	if s != nil {
		return s.DeleteFlow(name)
	}
	mu.Lock()
	defer mu.Unlock()
	return os.Remove(path(name))
}

//go:embed templates/*.json
var builtinTemplates embed.FS

// SeedDefaults 把内置模板补进流程库:【缺哪条补哪条,已有的一律不动】。
//
// 原来是"库空才写,写一条示例",于是 templates/ 目录里那几条真机跑通的模板
// 从来没有被任何代码读过 —— 它们只服务于测试和手工导入,新装一台服务端
// 根本看不到闲鱼流程。而只要库里有过任意一条流程,后续版本新增的模板也永远进不来。
//
// 不覆盖已有的同名流程,是因为用户很可能改过它(调过等待、加过步骤)。
// 版本升级顺手把人家的改动冲掉,比少一条模板糟得多。要强制刷新就先删掉那条。
func SeedDefaults() {
	entries, err := builtinTemplates.ReadDir("templates")
	if err != nil {
		log.Printf("[flows] 内置模板读不出来: %v", err)
		return
	}
	existing := map[string]bool{}
	if list, err := List(); err == nil {
		for _, f := range list {
			existing[f.Name] = true
		}
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := builtinTemplates.ReadFile("templates/" + e.Name())
		if err != nil {
			continue
		}
		var f Flow
		if json.Unmarshal(b, &f) != nil || f.Name == "" {
			log.Printf("[flows] 内置模板 %s 解析失败,跳过", e.Name())
			continue
		}
		if existing[f.Name] {
			continue
		}
		if err := Save(&f); err != nil {
			log.Printf("[flows] 内置模板「%s」入库失败: %v", f.Name, err)
			continue
		}
		log.Printf("[flows] 已装入内置模板「%s」(%s·%s)", f.Name, f.Platform, f.Intent)
	}
	// 代码里那条纯文字示例:模板目录没有对应文件,单独补。
	if !existing["小红书发文字"] {
		_ = Save(xhsTextFlow())
	}
}

// xhsTextFlow 小红书"写想法"纯文字帖模板(正文/标题为变量槽)。
// 步骤实机验证过;导航步固定,输入步用变量。发布步默认带上(供真跑)。
func xhsTextFlow() *Flow {
	return &Flow{
		Name:     "小红书发文字",
		App:      "com.xingin.xhs",
		Owner:    "default",
		Platform: "xhs",
		Intent:   "文字", // 和 平台 一起当派发查询键(见 dispatch.resolveFlow)
		Status:   "verified",
		Source:   "human",
		Vars:     []string{"正文", "标题"},
		Steps: []Step{
			{Do: "亮屏"}, // 先点亮(否则黑屏上跑、OCR 全黑)
			{Do: "等", Sec: 1},
			{Do: "强停App", Val: "com.xingin.xhs"}, // 杀掉旧任务,保证冷启到首页
			{Do: "等", Sec: 1},
			{Do: "打开App", Val: "com.xingin.xhs"},
			{Do: "等", Sec: 6},
			{Do: "点坐标", X: 0.5, Y: 0.955}, // + 发布
			{Do: "等", Sec: 3},
			{Do: "找字点", Val: "写文字"},
			{Do: "等", Sec: 3},
			{Do: "点坐标", X: 0.5, Y: 0.4}, // 聚焦正文
			{Do: "等", Sec: 1},
			{Do: "输入中文", Var: "正文"}, // ← 变量槽
			{Do: "等", Sec: 1},
			{Do: "找字点", Val: "下一步"}, // → 卡片预览
			{Do: "等", Sec: 3},
			{Do: "找字点", Val: "下一步"}, // → 发布页
			{Do: "等", Sec: 3},
			{Do: "找字点", Val: "取消", Opt: true}, // 关权限框(仅首次;没有则跳过)
			{Do: "等", Sec: 1},
			// ⚠️ 安全起见种子模板到"发布页"即止(不含"发布笔记",避免误发真账号)。
			// 需真发布时,在此追加一步:{Do:"找字点", Val:"发布笔记"}。
		},
	}
}
