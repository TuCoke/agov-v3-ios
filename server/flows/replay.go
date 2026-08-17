package flows

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"autogov1/server/automation"
	"autogov1/server/hub"
	"autogov1/server/proto"
)

// Gate 是每一步开始前的闸门,供任务编排层控制回放进程:
//   - 返回非 nil:立即中止本次回放(人工接管 / 手动停止 / 整批取消)
//   - 内部阻塞:实现"暂停",恢复后返回 nil 继续
//
// 为什么要它:回放本身是个同步 for 循环,一旦开跑就只能等它跑完。
// "人一碰画面就暂停任务"这类需求必须能在**步与步之间**插入检查点。
// 传 nil 表示不设闸门(单台手动回放就是这种)。
type Gate func(step, total int) error

// defaultTries 每步默认尝试次数(含首次)。
// 取 3 而不是 test.js 的 6:我们的失败信息比它精确(能区分"没找到"和"设备离线"),
// 而且 3 次配合递增间隔已经覆盖了"界面还没加载完"这个主因;
// 次数太多会让真正的错误(比如元素根本不存在)拖很久才暴露。
const defaultTries = 3

// Run 在一台设备上回放一个流程,params 提供变量槽的值(内容)。
// 确定性、不调 LLM;经 hub 下发。找字点(OCR)走 Query 等结果;其余即发。
// 每步进度经 h.Logf 打到「本机日志」(控制台可见)。
func Run(h *hub.Hub, f *Flow, deviceID string, params map[string]string, gate Gate) error {
	// 🧠 前缀 → 对话面板也解析得到(它只认 🧠 行)。关键节点(开始/完成/失败/自愈)进对话,
	// 39 条逐步细节仍留在「本机日志」,不刷屏。
	h.Logf(deviceID, "info", "🧠 ▶ 回放「%s」开始(%d 步)", f.Name, len(f.Steps))
	for i, s := range f.Steps {
		// 禁用的步骤整步跳过,连试都不试。发布这类不可逆动作靠它兜底 ——
		// 「可选」只是"失败不中断",拦不住任何事。
		if s.Off {
			h.Logf(deviceID, "info", "  [%d/%d] %s 已禁用,跳过", i+1, len(f.Steps), s.Do)
			continue
		}
		// 概率步:掷一次决定做不做。种草这类互动必须这样 ——
		// 见帖就赞、逢帖必评不是真人行为,几十台设备做出一样的动作组合更是明摆着。
		if !shouldRun(s.Prob) {
			h.Logf(deviceID, "info", "  [%d/%d] %s 按概率 %.0f%% 跳过", i+1, len(f.Steps), s.Do, s.Prob*100)
			continue
		}
		if gate != nil {
			if err := gate(i, len(f.Steps)); err != nil {
				h.Logf(deviceID, "warn", "  [%d/%d] 回放中止: %v", i+1, len(f.Steps), err)
				return err
			}
		}
		// 每步带重试。真机上界面加载慢、弹窗随机插队是常态,
		// 一次失败就把整条流程判死太脆 —— test.js 每步重试 6 次正是这个原因。
		// 重试间隔递增(1s/2s/3s…):失败多半是"还没加载出来",等久一点比立刻重试有用。
		tries := s.Tries
		if tries <= 0 {
			// 可选步骤少试一次:它等的东西可能压根不存在,三轮下来全是空等。
			// 但不能不试 —— 弹窗有时会被动画盖住、或二次渲染才挂上来,
			// 漏判一个权限框/草稿提示,它就会一直挡着,后面每步都点不到。
			if s.Opt {
				tries = optionalTries
			} else {
				tries = defaultTries
			}
		}
		var err error
		for attempt := 1; attempt <= tries; attempt++ {
			if err = runStep(h, deviceID, s, params); err == nil {
				if attempt > 1 {
					h.Logf(deviceID, "ok", "  [%d/%d] %s 第 %d 次尝试成功", i+1, len(f.Steps), s.Do, attempt)
				}
				break
			}
			if attempt < tries {
				h.Logf(deviceID, "warn", "  [%d/%d] %s 第 %d/%d 次失败,重试: %v",
					i+1, len(f.Steps), s.Do, attempt, tries, err)
				// 退避改成翻倍(2s/4s/8s…)而不是线性(1s/2s/3s)。
				//
				// 走到重试说明这一步已经【轮询等到超时】了(控件类动作最多等 15 秒),
				// 页面显然不只是慢半拍 —— 更可能是还卡在上一屏、或者有个弹窗压着。
				// 这种情况下再等 1 秒毫无意义,给它足够时间缓过来才有机会成功。
				// 封顶 8 秒:再长就该判定为真失败了,拖下去只是推迟暴露问题。
				back := time.Duration(1<<uint(attempt)) * time.Second
				if back > 8*time.Second {
					back = 8 * time.Second
				}
				time.Sleep(back)
			}
		}
		if err != nil {
			if s.Opt {
				h.Logf(deviceID, "warn", "  [%d/%d] %s 可选失败,跳过", i+1, len(f.Steps), s.Do)
				continue
			}
			h.Logf(deviceID, "err", "🧠 ❌ 回放「%s」第 %d 步「%s」失败:%v", f.Name, i+1, s.Do, err)
			return err
		}
	}
	h.Logf(deviceID, "ok", "🧠 ✅ 回放「%s」完成", f.Name)
	return nil
}

// value 取一步的实际值:有变量槽优先取 params[Var],否则用字面 Val。
func value(s Step, params map[string]string) string {
	if s.Var != "" {
		return params[s.Var]
	}
	return s.Val
}

// withAIFallback 先跑确定性老办法(do);失败且注入了 AI 兜底(见 assist.go)时,
// 让 AI 看屏幕把这一步往前推:
//   - 关掉挡路的无关弹窗 → 重试老办法(更新弹窗背后可能还叠着活动弹窗/权限框,循环几次)
//   - 否则按语义找到目标并点(交给下一步自然验证到没到位)
//
// AI 也无能为力时,保留老办法的原始错误,交给外层的按步重试/中止。
// 【顺的时候一次模型都不调】—— 只有卡住了才花 AI 的钱和时间,这是"确定性为主、AI 兜底"的落点。
func withAIFallback(h *hub.Hub, id string, s Step, do func() error) error {
	err := do()
	// s.Opt(可选步骤)不兜底:它【本来就可能不存在】(草稿提示、权限框不是每次都出),
	// 缺席是正常情况。给它兜底等于每次它合法缺席都白跑一次截图+模型 —— 又慢又费钱。
	// 可选步骤维持老行为:找不到就快速跳过。
	if err == nil || Assist == nil || s.Opt {
		return err
	}
	goal := aiGoal(s)
	// 最多兜底 3 轮:一个弹窗关掉后可能还叠着下一个
	for k := 0; k < 3; k++ {
		act, aerr := Assist.Recover(id, goal)
		if aerr != nil {
			// 兜底本身出错(没配模型/网络)—— 别掩盖真正的失败原因
			h.Logf(id, "warn", "  🛟 AI 兜底不可用: %v", aerr)
			return err
		}
		switch act {
		case "dismiss":
			h.Logf(id, "info", "🧠 🛟 兜底:关掉挡路的弹窗,重试「%s」", s.Val)
			time.Sleep(800 * time.Millisecond) // 等关闭动画,别在弹窗淡出途中就重试
			if err = do(); err == nil {
				return nil
			}
		case "tap":
			h.Logf(id, "info", "🧠 🛟 兜底:按语义找到并点了「%s」", s.Val)
			return nil
		default: // "" —— 屏幕上既没无关弹窗,也没找到目标
			return err
		}
	}
	return err
}

func runStep(h *hub.Hub, id string, s Step, params map[string]string) error {
	sleep := func(sec float64) { time.Sleep(time.Duration(sec*1000) * time.Millisecond) }
	switch s.Do {
	case "亮屏":
		h.SendCmd(id, &proto.Cmd{Cmd: "wake"})
		sleep(0.6)
	case "强停App": // 冷启前先杀,保证从首页干净进入(不复用旧任务栈的中间页)
		if pkg, ok := automation.ResolveOnDevice(h, id, value(s, params)); ok {
			h.SendCmd(id, &proto.Cmd{Cmd: "app_stop", Pkg: pkg})
			sleep(0.8)
		}
	case "打开App":
		pkg, ok := automation.ResolveOnDevice(h, id, value(s, params))
		if !ok {
			return fmt.Errorf("无法识别应用 %q", value(s, params))
		}
		h.SendCmd(id, &proto.Cmd{Cmd: "open_app", Pkg: pkg})
		sleep(1)
	case "点坐标":
		h.SendCmd(id, &proto.Cmd{Cmd: "tap", X: s.X, Y: s.Y})
		sleep(0.5)
	case "滑动坐标":
		dur := 300
		h.SendCmd(id, &proto.Cmd{Cmd: "swipe", X: s.X, Y: s.Y, X2: s.X2, Y2: s.Y2, Dur: dur})
		sleep(0.5)
	case "按键":
		key := 4 // back
		if value(s, params) == "home" {
			key = 3
		}
		h.SendCmd(id, &proto.Cmd{Cmd: "key", Key: key})
		sleep(0.5)
	case "输入":
		h.SendCmd(id, &proto.Cmd{Cmd: "text", Text: value(s, params)})
		sleep(0.5)
	case "输入中文":
		txt := value(s, params)
		if strings.TrimSpace(txt) == "" {
			return nil // 空内容(如未填标题)→ 跳过,不粘空
		}
		h.SendCmd(id, &proto.Cmd{Cmd: "set_clipboard", Text: txt})
		sleep(0.4)
		h.SendCmd(id, &proto.Cmd{Cmd: "ui_paste"})
		sleep(0.5)
	case "找字点", "找字并点":
		// OCR 找字同样要轮询:文字要等页面渲染出来才认得到,
		// 慢机上首次 OCR 往往扫到的还是上一屏。
		if err := waitFor(stepTimeout(s), func() error {
			rep, err := h.Query(id, &proto.Cmd{Cmd: "find_text", Val: value(s, params), Tap: true}, 15*time.Second)
			if err != nil {
				return err
			}
			if !rep.OK {
				// 用 %s 包一层:rep.Msg 是设备回传的内容,里面若带 % 会被当成格式动词
				return fmt.Errorf("%s", rep.Msg)
			}
			// data: {found,cx,cy,text}
			var r struct {
				Found bool `json:"found"`
			}
			_ = json.Unmarshal(rep.Data, &r)
			if !r.Found {
				return fmt.Errorf("未找到文字 %q", value(s, params))
			}
			return nil
		}); err != nil {
			return err
		}
		sleep(0.5)
	case "控件点":
		// 按无障碍选择器点击,比 OCR 找字稳:认的是控件属性(text/desc/id),
		// 不受字体、渲染、遮挡影响。选图这类"网格里挑第 N 个"必须用它 ——
		// 相册缩略图没有文字可认,OCR 无从下手。
		by := s.By
		if by == "" {
			by = "text"
		}
		// 轮询等控件出现,而不是查一次就判失败。低配机上页面慢半拍是常态,
		// 查一次的做法等于拿运气赌"这会儿刚好加载完了"。
		// 找不到(改版挪位/被弹窗挡)才叫 AI 兜底,见 withAIFallback。
		click := func() error {
			return waitFor(stepTimeout(s), func() error {
				rep, err := h.Query(id, &proto.Cmd{Cmd: "ui_click", By: by, Val: value(s, params)}, 15*time.Second)
				if err != nil {
					return err
				}
				if !rep.OK {
					return fmt.Errorf("%s", rep.Msg)
				}
				return nil
			})
		}
		if err := withAIFallback(h, id, s, click); err != nil {
			return err
		}
		sleep(0.5)

	case "控件点坐标":
		// 找到控件,点它的中心【坐标】,而不是 performAction。
		//
		// 为什么要有这个动作:ui_click 走 performAction,遇到自身不可点的节点会
		// 一路向上找可点祖先(Utils.java uiAct),在列表/下拉这类结构里往往爬到整个
		// 容器 —— performAction 返回 true,引擎报成功,界面却纹丝不动。
		// 小红书相册切文件夹就栽在这:文件夹名节点 clickable=false,爬到 RecyclerView,
		// 一路 ok,结果没切文件夹,按位置点选中了别人的截图。
		//
		// 坐标点由触摸分发决定命中谁,不存在"点到容器上"这回事。test.js 里选图同样
		// 走 bounds().centerX() —— 成熟脚本对这类场景的一致选择。
		by := s.By
		if by == "" {
			by = "text"
		}
		val := value(s, params)
		// 老办法整个作为一个闭包(找到坐标 + 点),这样 AI 兜底成功与否都以
		// "点没点成"为准,不会出现"AI 已经点过了、这里又拿旧坐标点一次"。
		// 同样轮询等待:控件树里还没有这个控件,多半是页面没渲染完而不是它不存在。
		click := func() error {
			var x, y float64
			if err := waitFor(stepTimeout(s), func() error {
				var e error
				x, y, e = nodeCenter(h, id, by, val, s.Class)
				return e
			}); err != nil {
				return err
			}
			h.SendCmd(id, &proto.Cmd{Cmd: "tap", X: x, Y: y})
			return nil
		}
		if err := withAIFallback(h, id, s, click); err != nil {
			return err
		}
		sleep(0.5)

	case "点网格图":
		// 勾选相册网格里的第 N 张。序号优先取「值」(插槽展开时填 {{序号}}),
		// 没写才退回 x —— x 是 float64,JSON 里塞不进占位符字符串。
		// 定位靠形状识别而非硬编码坐标,见 grid.go 的说明。
		idx := int(s.X) - 1
		if v := value(s, params); v != "" {
			n, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil {
				return fmt.Errorf("点网格图的序号 %q 不是数字(插槽占位符没被替换?)", v)
			}
			idx = n - 1
		}
		if idx < 0 {
			idx = 0
		}
		// 相册网格也要等:图刚下完、媒体库刚扫过,缩略图未必立刻渲染出来。
		// 慢机上这一步尤其容易撞上"只识别到 0 张"。
		var nodes []GridNode
		var x, y float64
		var ok bool
		if err := waitFor(stepTimeout(s), func() error {
			var e error
			nodes, e = gridNodes(h, id)
			if e != nil {
				return e
			}
			x, y, ok = PickGridItem(nodes, idx)
			if !ok {
				return fmt.Errorf("相册里没有第 %d 张图(只识别到 %d 张缩略图;是不是文件夹没切过去)",
					idx+1, GridCount(nodes))
			}
			return nil
		}); err != nil {
			return err
		}
		// 把识别结果打出来:选图出问题时,"识别到几张、点了哪个坐标"是唯一能定位的线索。
		// 之前靠外挂脚本重现,脚本本身反复出错,比排查对象还费时间。
		before, hadBefore := selectedCount(h, id)
		h.Logf(id, "info", "  选图: 第 %d 张 → 缩略图 %d 张,点 (%.3f, %.3f),点前已选 %d",
			idx+1, GridCount(nodes), x, y, before)
		h.SendCmd(id, &proto.Cmd{Cmd: "tap", X: x, Y: y})
		sleep(0.8)
		_ = hadBefore

		// 点完【核对选中数】,不能假设点下去就选上了。
		// tap 是即发不等回执的,选中与否从来没人验证 —— 真机上第 1 张选中后底部
		// 弹出预览条、布局有个瞬时变化,第 2 次点击就落空了,而流程一路报成功,
		// 最后只选中 1 张。这里对不上就返回错误,交给外层重试(重试会重新 dump,
		// 那时布局已经稳定)。
		// 核对也要给界面反应时间:低配机上勾选后计数要过一会儿才更新,
		// 点完立刻查会把"还没刷新"误判成"点击落空",于是白白重试三次。
		// 轮询到数对上为止,最多等 5 秒 —— 真落空的话这 5 秒也省不掉,
		// 但不会再把慢机上正常的点击错杀。
		if err := waitFor(5*time.Second, func() error {
			got, ok := selectedCount(h, id)
			if !ok || got == idx+1 {
				return nil // 读不到计数就不判(有些页面没有那个按钮)
			}
			return fmt.Errorf("点了第 %d 张但已选中 %d 张(点击落空,布局可能刚变过)", idx+1, got)
		}); err != nil {
			return err
		}

	case "清空目录":
		// 派发前清空图片落地目录。必须有这一步:勾选是按【位置】点的,
		// 目录里留着上次的图,位置就全错 —— 真机上因此发出过一张陌生截图。
		// 只删该目录下的文件,不递归、不碰子目录。
		if s.Path == "" {
			return fmt.Errorf("清空目录没写路径")
		}
		rep, err := h.Query(id, &proto.Cmd{Cmd: "clear_dir", Path: s.Path}, 20*time.Second)
		if err != nil {
			return err
		}
		if !rep.OK {
			return fmt.Errorf("%s", rep.Msg)
		}

	case "下载文件":
		// 素材图下发到设备相册。入库=通知媒体扫描,否则相册里看不到这张图,
		// 后面的选图步骤自然也找不到它。
		url := s.URL
		if url == "" {
			url = value(s, params) // 也允许用变量槽传 URL
		}
		// 下载超时【必须显式传给 agent】—— 不传它按 15s 默认(见 agent/https.client),
		// 慢源(尤其国外 CDN,如 picsum→fastly)连响应头都等不到就超时,
		// 现象是「HTTP 0 / awaiting headers」而不是 404,极易误判成"手机没网"。
		// 素材图/视频几 MB 很常见,给足;可被步骤的「等待」覆盖。
		// Query 的等待要比 agent 的下载超时更长,免得服务端先于 agent 放弃。
		to := int(s.Wait)
		if to <= 0 {
			to = 50
		}
		rep, err := h.Query(id, &proto.Cmd{
			Cmd: "download", Val: url, Path: s.Path, On: s.Scan, Value: to,
		}, time.Duration(to+15)*time.Second)
		if err != nil {
			return err
		}
		if !rep.OK {
			return fmt.Errorf("%s", rep.Msg)
		}

	case "等":
		// 写了「秒最大」就在区间内随机 —— 固定停顿会让几十台设备的时序完全同步,
		// 那是比任何单点特征都好认的机器签名。
		time.Sleep(pickSec(s.Sec, s.SecMax))
	default:
		// 不能静默跳过。动作名写错(或引擎版本旧、还不认识这个动作)时静默略过,
		// 整条流程会"全部成功"地什么都没做 —— 真机上撞过:11 步全过、手机纹丝未动。
		// 宁可当场失败,也不要让调用方以为跑成了。
		return fmt.Errorf("未知动作 %q(引擎不认识;检查动作名或服务端版本)", s.Do)
	}
	return nil
}

// ---- 轨迹 → 语义 flow 编译(B:AI 学一遍 → 自动写成 flow)----

// TraceStep 是 brain 跑一趟里的一步实录:做了什么动作(Tool+Args)+ 该步动作【之前】的
// 控件树(模型看着它决策的那一屏)。编译器拿它把坐标动作反查成语义控件步。
// brain 负责填(见 orchestrator 记账处)。
type TraceStep struct {
	Tool   string
	Args   map[string]any
	UITree string
}

// CompileOpts 参数化线索:把这一趟打过的这些文本换成变量槽,让学出的 flow 能换素材复用。
type CompileOpts struct {
	Title string // 素材标题 —— 命中就写成 变量=标题
	Body  string // 素材正文 —— 命中就写成 变量=正文
}

// Compile 把 brain 的一趟轨迹编译成语义化 flow 步骤(B 的"AI 写 flow"那一步)。
//
// 规则(对标 Playwright codegen 的定位优先级:语义优先、坐标兜底):
//   - 坐标点 → NodeAt 反查控件 → 控件点坐标 by=desc/text(认不出才回退「点坐标」,跨机型会偏)
//   - 输入命中标题/正文 → 变量槽;否则字面
//   - 其余动作一一对应(见 material-dispatch-chat-design 记的映射表)
//
// ⚠️ 第一版【不做图片选取的插槽化】:选图那几步会编成字面的控件点/坐标点,换素材数量就不对。
// 要真正可复用,需识别"下载+勾选"模式抠成插槽 —— 那是下一步。
func Compile(trace []TraceStep, opts CompileOpts) []Step {
	var out []Step
	for _, t := range trace {
		switch t.Tool {
		case "launch_app":
			out = append(out, Step{Do: "打开App", Val: argStr(t.Args, "name")})
		case "tap", "long_press", "tap_element", "long_press_element":
			x, y := argF(t.Args, "x"), argF(t.Args, "y")
			if n, ok := NodeAt(t.UITree, x, y); ok && n.Desc != "" {
				out = append(out, Step{Do: "控件点坐标", By: "desc", Val: n.Desc, Class: n.Class})
			} else if ok && n.Text != "" {
				out = append(out, Step{Do: "控件点坐标", By: "text", Val: n.Text, Class: n.Class})
			} else {
				out = append(out, Step{Do: "点坐标", X: x, Y: y})
			}
		case "input_text":
			text := argStr(t.Args, "text")
			switch {
			case opts.Title != "" && text == opts.Title:
				out = append(out, Step{Do: "输入中文", Var: "标题"})
			case opts.Body != "" && text == opts.Body:
				out = append(out, Step{Do: "输入中文", Var: "正文"})
			default:
				out = append(out, Step{Do: "输入中文", Val: text})
			}
		case "swipe":
			out = append(out, Step{Do: "滑动坐标",
				X: argF(t.Args, "x"), Y: argF(t.Args, "y"), X2: argF(t.Args, "x2"), Y2: argF(t.Args, "y2")})
		case "press_key":
			if argF(t.Args, "key") == 3 {
				out = append(out, Step{Do: "按键", Val: "home"})
			} else {
				out = append(out, Step{Do: "按键"})
			}
		case "__wait":
			out = append(out, Step{Do: "等", Sec: 2})
		default:
			// __note(进度记账,无设备副作用)及未知动作:跳过,不产步骤
		}
	}
	return out
}

func argStr(m map[string]any, k string) string {
	if v, ok := m[k].(string); ok {
		return v
	}
	return ""
}

func argF(m map[string]any, k string) float64 {
	switch v := m[k].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	}
	return 0
}

// nodeCenter 找到首个匹配控件,返回其中心的归一化坐标。
// class 为附加过滤(可空),用于区分同名不同类的控件 —— 见 Step.Class 的说明。
//
// 独立于 ui_click 的存在意义:ui_click 只回 ok/err,拿不到位置,
// 也就没法退化成坐标点。这里直接读控件树自己算,顺带把"到底匹配上了几个"
// 这个信息留在错误里 —— 之前查相册切文件夹,就是因为 ui_click 只说 ok
// 而不说点中了谁,白白多跑了三轮真机。
func nodeCenter(h *hub.Hub, id, by, val, class string) (float64, float64, error) {
	if !KnownBy(by) {
		return 0, 0, fmt.Errorf("不支持的选择器 by=%q(可用:%v)", by, SupportedBy())
	}
	// 控件树【不走 op_result 通道】—— agent 回的是 uitree 消息,hub 有专门的
	// CaptureUITree 在等它。用 h.Query 发 ui_dump 会一直等一个永远不来的 op_result,
	// 表现为"查询超时: ui_dump",看着像设备慢,其实是等错了信箱。
	data, err := h.CaptureUITree(id, 10*time.Second)
	if err != nil {
		return 0, 0, fmt.Errorf("取控件树失败: %w", err)
	}
	var nodes []Node
	if err := json.Unmarshal(data, &nodes); err != nil {
		return 0, 0, fmt.Errorf("控件树解析失败: %w", err)
	}
	for _, n := range nodes {
		if MatchNode(n, by, val, class) {
			return n.CX, n.CY, nil
		}
	}
	// 报出总数:控件树只有二三十个节点时基本是页面还没加载完(冷启动常见),
	// 和"页面对了但没这个控件"是两回事,值得一眼分清。
	where := fmt.Sprintf("%s=%q", by, val)
	if class != "" {
		where += fmt.Sprintf(" class=%q", class)
	}
	return 0, 0, fmt.Errorf("未找到控件 [%s](共 %d 个控件)", where, len(nodes))
}

// gridNodes 取控件树里参与网格识别的字段。
// 单独一个函数是为了让 PickGridItem 保持纯函数 —— 网格识别的逻辑能用
// 真机 dump 的样本离线跑测试,不用每改一次就上一趟真机(这轮为了校准坐标
// 反复上真机,代价太大了)。
func gridNodes(h *hub.Hub, id string) ([]GridNode, error) {
	data, err := h.CaptureUITree(id, 10*time.Second) // 同 nodeCenter:控件树走 uitree 通道,不是 op_result
	if err != nil {
		return nil, fmt.Errorf("取控件树失败: %w", err)
	}
	var raw []struct {
		CX, CY    float64 `json:"-"`
		Clickable bool    `json:"clickable"`
		X         float64 `json:"cx"`
		Y         float64 `json:"cy"`
		W         float64 `json:"w"`
		H         float64 `json:"h"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("控件树解析失败: %w", err)
	}
	out := make([]GridNode, 0, len(raw))
	for _, n := range raw {
		out = append(out, GridNode{CX: n.X, CY: n.Y, W: n.W, H: n.H, Clickable: n.Clickable})
	}
	return out, nil
}
