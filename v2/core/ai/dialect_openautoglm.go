package brain

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// 文本动作协议 —— 对标智谱官方 Open-AutoGLM(github.com/zai-org/Open-AutoGLM)。
//
// 为什么不用 function calling:
// 我们用的就是智谱的模型,而智谱自己做手机 agent 时绕开了自家 FC —— 这不是巧合。
// 实测 glm-4.6v:tool_choice:"required" 收下参数但不遵守(行为与 auto 完全一致,也不报 400);
// 把模型自己的话回灌再问一遍同样叫不动;真机日志反复出现 content="我将点击第一个帖子…"、
// tool_calls 空、finish_reason 不是 length —— 想对了、说对了,就是没调。
//
// 根因是 FC 让"说"和"做"互斥:推理模型思考完顺着惯性继续说话,忘了切到 tool_call 的解码模式。
// 文本协议里思考和动作是同一段连续输出(<think> 之后接 <answer>),没有模式可切,
// 也就没有可掉的分支。Open-AutoGLM 和 Mobile-Agent(ReAct)都是这么做的。
//
// 有【两套】动作协议,按模型分岔(见 usePhoneProtocol):
//
//   - autoglm-phone:逐字用官方 prompt(见 phoneprompt.go),Tap 收千分制坐标
//     element=[499,182]。这模型是配着那段 prompt 调出来的,提示词属于它的接口。
//   - 通用模型(glm-4.6v / qwen-vl):Tap 收 SoM 编号 element=14。编号由我们枚举、
//     查表换算,不受分辨率和滚动影响 —— 没针对手机界面训过的模型自己算坐标会点空。
//
// 两种形式解析器都认(见 element()),所以模型偶尔串味也不会判废。

// waitTool 是"等一会儿"的内部标记,不是 MCP 工具 —— 由编排器本地 sleep 处理。
// 走一趟设备只为了空等没有意义,而且 Open-AutoGLM 的 Wait 也只是本地等待。
const waitTool = "__wait"

// noteTool 是"记一条进度"的内部标记,同样不是 MCP 工具 —— 编排器把它存进 State.Notes。
//
// 【它解决的是"十个视频做成了七个"】。根因不是提示词不好,是没有一个地方存这个数:
// 官方协议首步带一次总目标,之后每轮只发屏幕状态,模型只能从自己二十来轮的历史里
// 重新数一遍,而历史里"看完了一个"和"点进去又退出来"长得一模一样。
//
// 成熟方案的分工是【模型写、程序存】:Manus 让 agent 自己写 todo.md,程序只提供
// 文件读写、不理解内容;Mobile-Agent-v2 让一个角色把历史压成纯文本进度,程序只负责传递。
// 两家都不让程序去猜"什么算完成一个" —— 那需要一堆只对某个 App 成立的启发式。
//
// 于是模型不需要"数":它只做两件容易的事 —— 处理完一个就往清单里【加一行】,
// 下一轮【看一眼清单】就知道还差几个。清单每轮拼在 user 消息末尾(见 phoneturn.go)。
const noteTool = "__note"

// actionSpec 一个动作在协议里的样子 + 怎么落到 MCP 工具上。
type actionSpec struct {
	Name string // 协议里的动作名(大小写不敏感匹配)
	Help string // 写进系统提示词的一行说明
}

// actionSpace 是给【通用模型】(glm-4.6v / qwen-vl 之类)看的动作表。
//
// Tap 收 SoM 编号而不是坐标:通用模型没针对手机界面训过,让它自己算坐标
// 会点空点错;给一份带编号的元素清单、由系统查表换算,稳得多。
var actionSpace = []actionSpec{
	{"Launch", `do(action="Launch", app="小红书") —— 打开 App,直接写中文名。开 App 一律用它,不要去桌面找图标点。`},
	{"Tap", `do(action="Tap", element=14) —— 点击元素清单里编号为 14 的那个。这是点击的默认做法。`},
	{"Type", `do(action="Type", text="你好") —— 在当前输入框输入文字(会先清空原内容)。`},
	{"Swipe", `do(action="Swipe", direction="up") —— 滑动屏幕,direction 取 up/down/left/right。up=向上滑(看下面的内容)。`},
	{"Long Press", `do(action="Long Press", element=14) —— 长按编号为 14 的元素。`},
	{"Back", `do(action="Back") —— 返回上一页。`},
	{"Home", `do(action="Home") —— 回到系统桌面。`},
	{"Wait", `do(action="Wait") —— 页面还在加载时等一会儿。最多连用 3 次。`},
	// Note 在官方那套动作表里本来就有(见 phoneprompt),这里给通用模型补齐 ——
	// 两条协议都能记账,行为才一致。少了它,"处理 N 个"这类任务在通用模型上
	// 又会退回"模型自己从历史里数"的老样子。
	//
	// 【触发条件说"带数量",不说"多个条目"】。真机上踩过:说成"多个条目"时,
	// "滑动 10 次"这种重复同一动作的任务模型一条也不记,继续在心里数,
	// 于是连着四步都说"已完成 6 次,还需 4 次",永远停在 6。详见 phoneturn.go 的 notesGuide。
	{"Note", `do(action="Note", message="能认出这一次的一句话｜完成") —— 每完成一个/一次就记一行。凡是目标里带数量的任务(N 个 / N 次)都必须记,别在心里数;清单会在每轮末尾回显给你。`},
	{"Take_over", `do(action="Take_over", message="需要你手动登录") —— 遇到登录/验证码/支付这类必须由人来做的事,交还给用户。`},
}

// usePhoneProtocol 判断该用哪套动作表。
//
// 按模型名认而不是加配置项:接口形态是模型自身的属性(训练时定死的),
// 不该让用户去配一个"我的模型收编号还是收坐标" —— 配错了现象是模型
// 满嘴幻觉,极难联想到是这里设错了。
func usePhoneProtocol(model string) bool {
	return strings.Contains(strings.ToLower(model), "autoglm-phone")
}

// buildActionPrompt 拼决策者的系统提示词。
// 动作说明由 actionSpace 生成 —— 加动作只改那张表,提示词不会和实现走散。
// buildActionPrompt 按模型拼提示词。
//
// autoglm-phone 用官方那套(千分制坐标),其余通用模型用 SoM 编号 ——
// 两者的差别不是风格偏好,是模型训练时的接口,给错了模型会幻觉。
func buildActionPrompt() string { return buildPromptFor("") }

func buildPromptFor(model string) string {
	if usePhoneProtocol(model) {
		return buildPhonePrompt()
	}
	var b strings.Builder
	b.WriteString(`你是安卓手机自动化任务的「决策者」。你能看到当前手机截图和一份可操作元素清单。
每次只决定下一步的一个动作。

【输出格式 —— 必须严格遵守】
<think>这里写你的思考:现在在哪个界面、下一步该做什么、为什么</think>
<answer>这里写且只写一个动作调用</answer>

两个标签都不能少,<answer> 里只能有一个调用,不要写解释、不要加代码块标记。
<think> 控制在 100 字以内 —— 想太久会把 <answer> 挤掉,那一步就白跑了。先给动作,别纠结。

【可用动作】
`)
	for _, a := range actionSpace {
		b.WriteString(a.Help)
		b.WriteString("\n")
	}
	b.WriteString(`finish(message="已完成…") —— 总目标已经达成时用它收尾。

【点击的正确方式 —— 这条最重要】
每一步都会直接给你"当前可操作元素"清单,每个元素带编号 i、文字 t、类型 k。
要点哪个就写它的编号:do(action="Tap", element=编号)。坐标由系统查表得出,
你不需要、也不应该自己算坐标 —— 屏幕稍有变化坐标就偏,点空点错会让整个任务跑飞。
清单就是这一步屏幕的实况,下一步会给你新的。

【规则】
- 一次只做一个动作,不要一次做多步。
- 元素清单为空(纯图形界面/游戏/控件被屏蔽)时,才考虑用 Swipe 换一屏再看。
- 动作没生效就换个思路,别把同一个动作反复重试。
- 目标已达成就立刻 finish,不要多做无谓操作。

【示例】
<think>当前在小红书发现页,清单里 14 号是第一条笔记,点它就能进入详情页。</think>
<answer>do(action="Tap", element=14)</answer>`)
	return b.String()
}

var (
	// <answer>…</answer>。收尾标签可能缺失(被 max_tokens 截断),所以允许匹配到串尾。
	answerRe = regexp.MustCompile(`(?s)<answer>(.*?)(?:</answer>|$)`)
	// 兜底:全文里直接找 do(...) / finish(...)。模型偶尔忘了包标签,
	// 为这个把整轮判废不值得 —— 动作本身写对了就该认。
	callRe = regexp.MustCompile(`(?s)\b(do|finish)\s*\((.*?)\)`)
	// 命名参数:key=value。value 可以是 "字符串"、'字符串'、[1,2] 或裸数字。
	kwRe = regexp.MustCompile(`(\w+)\s*=\s*("(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*'|\[[^\]]*\]|[^,)\s]+)`)
)

// parsedAction 从模型输出里解出来的一个动作。
type parsedAction struct {
	Fn     string         // "do" 或 "finish"
	Action string         // do 的 action= 值;finish 时为空
	Args   map[string]any // 其余命名参数
	Think  string         // 思考文本,见 extractThinking
	Raw    string         // 动作调用的原文,如 `do(action="Tap", element=[935,58])`
}

// extractThinking 从模型输出里切出思考文本。
//
// 照官方 Open-AutoGLM 的 _parse_response(model/client.py:176)逐条来,顺序不能换:
//
//  1. 含 "finish(message=" → 它【之前】的全部文本就是思考
//  2. 含 "do(action="      → 同上
//  3. 含 "<answer>"        → 才轮到标签解析(官方源码里注为 legacy)
//  4. 都没有               → 没有思考
//
// 关键在【按位置切,不认标签】。我们原来只用 `<think>(.*?)</think>` 正则去找,
// 而这模型实际输出根本不打标签 —— 原始输出长这样:
//
//	用户要求打开小红书。从系统提示来看,当前已经在小红书app中了…我应该确认任务已完成。 finish(message="…")
//
// 于是每一步 Think 都是空的。这不只是日志难看:decidePhone 要拿它拼进对话历史,
// 思考丢了,模型下一轮读到的就是一串没有理由的裸动作,越走越飘 ——
// 真机上表现为滑一下、点一下、按 HOME 回桌面、又点回同一个坐标。
func extractThinking(out string) string {
	for _, marker := range []string{"finish(message=", "do(action="} {
		if i := strings.Index(out, marker); i >= 0 {
			return cleanThink(out[:i])
		}
	}
	if i := strings.Index(out, "<answer>"); i >= 0 {
		return cleanThink(out[:i])
	}
	return ""
}

// cleanThink 去掉思考文本里残留的标签。
//
// 官方规则 1/2 只做 strip、不去标签,于是模型【打了】标签时(<think>…</think><answer>do(…)),
// 切出来的思考会带着 "</think><answer>" 这种尾巴。两种输出我们都见过,统一清掉。
func cleanThink(s string) string {
	for _, tag := range []string{"<think>", "</think>", "<answer>", "</answer>"} {
		s = strings.ReplaceAll(s, tag, "")
	}
	return strings.TrimSpace(s)
}

// parseModelAction 从模型输出里解析出一个动作。
//
// 容错是刻意的:上游 Open-AutoGLM 用 ast.parse,解析失败直接抛 ValueError、不重试 ——
// 对我们太脆。模型的格式噪声(丢标签、套 ```代码块、单引号、动作名大小写不一)
// 都是可预期的,判废一整轮的代价却是几十秒。所以这里能认的都认下来。
func parseModelAction(out string) (parsedAction, error) {
	var p parsedAction
	p.Think = extractThinking(out)

	// 先在 <answer> 里找;没有标签或标签里没有调用,再退回全文搜。
	region := out
	if m := answerRe.FindStringSubmatch(out); len(m) > 1 && strings.Contains(m[1], "(") {
		region = m[1]
	}
	region = strings.ReplaceAll(region, "```", "")

	m := callRe.FindStringSubmatch(region)
	if m == nil {
		if m = callRe.FindStringSubmatch(out); m == nil {
			return p, fmt.Errorf("没找到动作调用")
		}
	}
	p.Fn = strings.ToLower(m[1])
	p.Raw = m[0] // 动作原文,decidePhone 要拿它按官方格式拼回对话历史
	p.Args = map[string]any{}

	for _, kv := range kwRe.FindAllStringSubmatch(m[2], -1) {
		key, raw := strings.ToLower(kv[1]), strings.TrimSpace(kv[2])
		val := parseArgValue(raw)
		if key == "action" {
			if s, ok := val.(string); ok {
				p.Action = s
			}
			continue
		}
		p.Args[key] = val
	}

	if p.Fn == "do" && p.Action == "" {
		return p, fmt.Errorf("do() 缺少 action 参数")
	}
	return p, nil
}

// parseArgValue 把参数右边的字面量转成 Go 值:字符串 / 数字 / 数字数组。
func parseArgValue(raw string) any {
	if len(raw) >= 2 {
		if (raw[0] == '"' && raw[len(raw)-1] == '"') || (raw[0] == '\'' && raw[len(raw)-1] == '\'') {
			s := raw[1 : len(raw)-1]
			s = strings.ReplaceAll(s, `\"`, `"`)
			s = strings.ReplaceAll(s, `\'`, `'`)
			s = strings.ReplaceAll(s, `\n`, "\n")
			return s
		}
	}
	if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, "]") {
		var nums []float64
		for _, part := range strings.Split(raw[1:len(raw)-1], ",") {
			if f, err := strconv.ParseFloat(strings.TrimSpace(part), 64); err == nil {
				nums = append(nums, f)
			}
		}
		return nums
	}
	if f, err := strconv.ParseFloat(raw, 64); err == nil {
		return f
	}
	return raw
}

// toAction 把解析出的协议动作翻成编排器认识的 Action(工具名 + MCP 入参)。
//
// 这里是协议与工具层的唯一接缝:MCP 那 76 个工具一个都不用改,
// 变的只是 brain 内部怎么跟模型说话。
func (p parsedAction) toAction() (Action, error) {
	if p.Fn == "finish" {
		msg, _ := p.Args["message"].(string)
		finalMessage := strings.TrimSpace(msg)
		if msg == "" {
			msg = p.Think
		}
		return Action{Done: true, Reason: msg, FinalMessage: finalMessage}, nil
	}

	// 动作名大小写/空格/下划线都可能飘("Long Press" / "long_press" / "LongPress")
	key := strings.ToLower(strings.NewReplacer(" ", "", "_", "", "-", "").Replace(p.Action))
	a := Action{Args: map[string]any{}, Reason: p.Think}

	switch key {
	case "launch", "launchapp", "open":
		app, _ := p.Args["app"].(string)
		if app == "" {
			app, _ = p.Args["name"].(string)
		}
		if app == "" {
			return a, fmt.Errorf(`Launch 缺少 app 参数(应为 do(action="Launch", app="小红书"))`)
		}
		a.Tool, a.Args["name"] = "launch_app", app

	case "tap", "click", "longpress", "doubletap":
		i, coords, err := p.element()
		if err != nil {
			return a, err
		}
		switch {
		case i > 0 && key == "longpress":
			a.Tool, a.Args["i"] = "long_press_element", i
		case i > 0:
			a.Tool, a.Args["i"] = "tap_element", i
		case key == "longpress":
			a.Tool, a.Args["x"], a.Args["y"] = "long_press", coords[0], coords[1]
		default:
			a.Tool, a.Args["x"], a.Args["y"] = "tap", coords[0], coords[1]
		}

	case "type", "typename", "input", "inputtext":
		text, _ := p.Args["text"].(string)
		if text == "" {
			return a, fmt.Errorf(`Type 缺少 text 参数`)
		}
		a.Tool, a.Args["text"] = "input_text", text

	case "swipe", "scroll":
		x1, y1, x2, y2, err := p.swipeCoords()
		if err != nil {
			return a, err
		}
		// 起点参数名是 x/y 不是 x1/y1 —— 照着直觉写成 x1 会被工具层以"缺少必填参数 x"打回,
		// 而模型看不懂这个错(它压根没写过参数名),只会原样重试到步数耗尽。
		a.Tool = "swipe"
		a.Args["x"], a.Args["y"], a.Args["x2"], a.Args["y2"] = x1, y1, x2, y2
		// 不传 dur:让 agent 按【设备真实分辨率】算 —— 翻页要的是足够的 px/s,
		// 而同一个归一化距离在 720p 和 2K 上像素数差一倍。只有设备侧知道自己多大。
		// 详见 agent/motion 的 flingTargetPxPerSec。
		//
		// 这里曾经照官方公式传过 1000~2000ms,真机对照实验证明是错的:
		// 同一手势 1254ms 翻不动页(我们的桥和系统原生 input swipe 都翻不动),
		// 300ms 一次就切过去了。官方那个公式是为"稳定拖拽"定的,翻页要的恰恰相反。

	case "back":
		a.Tool, a.Args["key"] = "press_key", 4

	case "home":
		a.Tool, a.Args["key"] = "press_key", 3

	case "wait":
		a.Tool = waitTool // 本地等待,不下发设备(见 orchestrator)

	case "takeover", "taskover":
		msg, _ := p.Args["message"].(string)
		if msg == "" {
			msg = p.Think
		}
		return Action{Takeover: true, Reason: msg}, nil

	// Interact:官方语义是"有多个都符合的选项,问用户挑哪个"。
	// 我们没有问答通道,最接近的语义就是交还用户 —— 让人来选,而不是替它猜一个。
	case "interact":
		msg, _ := p.Args["message"].(string)
		if msg == "" {
			msg = "有多个符合条件的选项,需要你来选"
			if p.Think != "" {
				msg += ":" + p.Think
			}
		}
		return Action{Takeover: true, Reason: msg}, nil

	// Note:官方语义是"记录当前页面内容以便后续总结"。我们把这条现成的通道
	// 用作【进度记账】—— 处理完一个条目就记一行,清单每轮回灌给模型。
	//
	// 原来这里把 message 整个丢掉、降级成空操作,等于把官方留好的记账通道浪费了,
	// 而"十个视频做成七个"恰恰缺的就是这个记账。
	case "note":
		msg, _ := p.Args["message"].(string)
		if msg == "" {
			// 模型偶尔只写 do(action="Note") 不带 message。用它这一步的思考兜底,
			// 总比记一条空白强 —— 空白条目会让清单变成一串看不懂的编号。
			msg = strings.TrimSpace(p.Think)
		}
		a.Tool, a.Args["message"] = noteTool, msg

	// Call_API:官方用来"总结或评论已记录的内容"。我们没有这条链路,
	// 但它【本来就没有设备副作用】—— 当成本地空操作往下走即可,
	// 报错反而会打断一个其实正常的任务。
	case "callapi":
		why, _ := describeUnsupported(key)
		a.Tool = waitTool // 复用本地空操作通道,不下发设备
		a.Reason = strings.TrimSpace(p.Think + " (" + why + ")")

	default:
		return a, fmt.Errorf("不认识的动作 %q", p.Action)
	}
	return a, nil
}

// element 取点击目标:优先 SoM 编号,其次千分制坐标(兼容 Open-AutoGLM 的 element=[x,y])。
func (p parsedAction) element() (int, []float64, error) {
	v, ok := p.Args["element"]
	if !ok {
		v, ok = p.Args["i"]
	}
	if !ok {
		return 0, nil, fmt.Errorf(`Tap 缺少 element 参数(应为 do(action="Tap", element=14))`)
	}
	switch t := v.(type) {
	case float64:
		if t < 1 {
			return 0, nil, fmt.Errorf("元素编号 %v 不合法(编号从 1 开始)", t)
		}
		return int(t), nil, nil
	case []float64:
		if len(t) < 2 {
			return 0, nil, fmt.Errorf("坐标要两个数,收到 %v", t)
		}
		return 0, []float64{thousandth(t[0]), thousandth(t[1])}, nil
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(t)); err == nil && n >= 1 {
			return n, nil, nil
		}
	}
	return 0, nil, fmt.Errorf("element 参数看不懂: %v", v)
}

// swipeCoords 把方向或起止点换成归一化起止坐标。
func (p parsedAction) swipeCoords() (x1, y1, x2, y2 float64, err error) {
	if s, ok := p.Args["start"].([]float64); ok {
		if e, ok2 := p.Args["end"].([]float64); ok2 && len(s) >= 2 && len(e) >= 2 {
			return thousandth(s[0]), thousandth(s[1]), thousandth(e[0]), thousandth(e[1]), nil
		}
	}
	dir, _ := p.Args["direction"].(string)
	// 语义按"内容移动方向"理解:up = 手指上滑 = 看下面的内容,和人的直觉一致
	switch strings.ToLower(strings.TrimSpace(dir)) {
	case "up", "上":
		return 0.5, 0.7, 0.5, 0.3, nil
	case "down", "下":
		return 0.5, 0.3, 0.5, 0.7, nil
	case "left", "左":
		return 0.7, 0.5, 0.3, 0.5, nil
	case "right", "右":
		return 0.3, 0.5, 0.7, 0.5, nil
	case "":
		return 0, 0, 0, 0, fmt.Errorf(`Swipe 缺少 direction 参数(up/down/left/right)`)
	}
	return 0, 0, 0, 0, fmt.Errorf("看不懂的滑动方向 %q", dir)
}

// thousandth 把 Open-AutoGLM 的千分制坐标(0..999)折算成我们用的归一化 0..1。
// 已经是 0..1 的值原样放行 —— 模型两种都可能给。
func thousandth(v float64) float64 {
	if v > 1 {
		return v / 999.0
	}
	return v
}
