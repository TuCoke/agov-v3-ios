package brain

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	hub "autogov1/v2/core/devices"
	"autogov1/v2/core/workflow/engine"
)

// Brain 编排"感知 → 决策 → 执行"循环。
//
// 每步只调一次模型:规划和反思都内化进决策的 <think>,对齐 Open-AutoGLM。
// "上一步生效没"这类客观事实由确定性判定给出(describeEffect),不再花一次多模态往返去问。
type Brain struct {
	Model    ModelClient
	Bridge   ToolBridge
	Decider  *Decider
	MaxSteps int
	Log      func(kind, msg string) // 打点:CLI 打印;服务端接到 hub.Logf → 控制台本机日志

	// lastTrace 是上一次 RunControlled 攒到的成功轨迹(供 B 学习后编译成 flow)。
	// 放这儿而不是改 RunControlled 的返回值 —— 后者要改所有调用方和每个 return 点,
	// 而每次学习都新建一个 Brain(见 RunOnce),这个字段天然是每次运行独立的。
	lastTrace []flows.TraceStep

	// lastResult 是上一次 RunControlled 的结构化结局(为什么停)。和 lastTrace 同理:
	// 挂结构体上让 manager 事后来取,避免改 RunControlled 的返回签名牵连所有调用方。
	lastResult RunResult
}

// New 组装 Brain。
func New(cfg Config, model ModelClient, bridge ToolBridge, log func(kind, msg string)) *Brain {
	if log == nil {
		log = func(string, string) {}
	}
	steps := cfg.MaxSteps
	if steps <= 0 {
		steps = 15
	}
	return &Brain{
		Model:    model,
		Bridge:   bridge,
		Decider:  newDecider(cfg, model),
		MaxSteps: steps,
		Log:      log,
	}
}

// Run 执行一次任务(默认模式,无暂停/周期),供 CLI 等直接调用。
func (b *Brain) Run(ctx context.Context, task Task) error {
	return b.RunControlled(ctx, task, RunOptions{}, nil)
}

// RunControlled 带控制的执行:支持 ctx 取消、暂停(paused 非空时每步检查)、周期模式。
// 卡死判定改为「连续无进展」——反思判 correct 清零,ineffective/erroneous 累加;周期模式不因此中止。
func (b *Brain) RunControlled(ctx context.Context, task Task, opts RunOptions, paused func() bool) (err error) {
	// 不再取 Bridge.ActionTools():动作空间写在决策者的系统提示词里,不作为 function 定义下发。
	// MCP 工具本身一个没少,只是模型不再直接看见它们 —— 它给动作名,由 actproto 映射过去。
	st := &State{Task: task}
	// 结局标签:每个 return 出口用 tag(...) 贴一个 outcome。默认 stuck —— 万一哪个出口
	// 漏贴,也绝不谎报成 finished(宁可误报"卡住",不能把放弃说成成功)。
	outcome := OutcomeStuck
	var finalMessage string
	tag := func(o Outcome) { outcome = o }
	// 无论从哪个 return 出去,都把这一趟的轨迹 + 结局留在 Brain 上(manager/RunOnce 取)。
	defer func() {
		b.lastTrace = st.Trace
		// Notes 要跟着结果一起带出去。
		//
		// 它是模型用 Note 动作记下的"这次做了什么"（完成/跳过都记）。之前只活在
		// State 里，运行一结束就没了：用户说"记录到笔记中"，模型就算照规矩记了，
		// 也没有任何界面能看到 —— 典型的"能力有、产物没有"。
		b.lastResult = RunResult{
			Outcome: outcome, Err: err, Steps: st.Step, SuccessBy: "none",
			Notes: append([]string(nil), st.Notes...), FinalMessage: finalMessage,
		}
	}()

	// IME 会话:整段任务先切到 ADBKeyBoard —— 之后所有输入走 commitText,评论框(底部弹层)
	// 不会被"中途切输入法"收起,搜索框联想也触发;结束/停止/异常都切回原输入法。
	// 设备没装 ADBKeyBoard 时 ime_on 会失败,忽略即可(input_text 自动退回粘贴,见 agent inputText)。
	if inputSession, err := b.Bridge.CallAction(ctx, task.DeviceID, "ime_on", nil); err != nil {
		if errors.Is(err, hub.ErrExecutionUnknown) {
			tag(OutcomeTakeover)
			return err
		}
		// 【别把真实原因丢掉】
		//
		// 这里原来只打一句"可能没装 ADBKeyBoard" —— 而真机上 ADBKeyBoard 明明装着、
		// 也启用着（settings 和 dumpsys 都指向它）。那句话把人往"去重装输入法"上带，
		// 排查方向直接错。ime_on 失败的原因有很多种：设备被隔离、控制权被占、切输入法超时、
		// 系统不让改…… 每一种的处理方式都不一样，必须原样打出来。
		b.Log("warn", "设备输入会话准备失败: "+err.Error()+"；后续输入以设备实际能力为准")
	} else {
		b.Log("info", "设备输入会话已准备: "+inputSession)
		defer func() {
			// 独立 ctx:任务被停止时 ctx 已取消,但输入法【必须】切回去,否则人对着无键盘的
			// ADBKeyBoard 打不了字。
			offCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			if _, offErr := b.Bridge.CallAction(offCtx, task.DeviceID, "ime_off", nil); offErr != nil {
				b.Log("warn", "输入法收尾未确认，请人工检查输入法状态")
				if errors.Is(offErr, hub.ErrExecutionUnknown) {
					err = offErr
					tag(OutcomeTakeover)
				}
			} else {
				b.Log("info", "设备输入会话已结束")
			}
		}()
	}

	noProgress := 0
	var recent []string // 最近若干步的动作指纹,用来发现原地打转

	obs, err := b.Bridge.Perceive(ctx, task.DeviceID)
	if err != nil {
		tag(OutcomePerceiveFailed)
		return fmt.Errorf("感知失败: %w", err)
	}
	prev := obs // 上一步动作【之前】的屏幕,用来确定性地判断动作有没有生效

	for st.Step = 1; st.Step <= b.MaxSteps; st.Step++ {
		if err := waitIfPaused(ctx, paused, b.Log); err != nil {
			tag(OutcomeCanceled)
			return err
		}
		if err := ctx.Err(); err != nil {
			tag(OutcomeCanceled)
			return err // 被停止
		}
		b.Log("step", fmt.Sprintf("第 %d 步", st.Step))

		// ⓪ 重新感知 —— 每步都要,不复用上一步的那份。
		// UI-TARS 的做法就是每步重新感知:省下的只是一次设备本地往返(毫秒级),
		// 换来的却是决策依据陈旧。首步除外:循环外刚感知过。
		if st.Step > 1 {
			if fresh, e := b.Bridge.Perceive(ctx, task.DeviceID); e == nil {
				obs = fresh
			}
		}

		// ① 上一步生效了没 —— 用确定性信号判,不问模型。
		//
		// 前台 App 变了、或可操作元素清单变了,就是界面确实动了;两者都没动,动作就是没生效。
		// 这比让模型比对两张截图更硬,也更省:原来那一问要传两张图(~230KB)、实测单次 14~182 秒,
		// 而这里是两个字符串比较。模型的判断留给"变得对不对",客观事实交给代码。
		if st.Step > 1 {
			st.LastEffect = describeEffect(prev, obs, st.LastAction)
		}
		// 原地打转的检测。
		//
		// "界面变了"不等于"有进展":真机上见过模型在「点 #1 → 返回 → 点 #1 → 返回」之间
		// 来回振荡九步,每一步界面都确实变了,于是 noProgress 一直被清零、卡死判定永远不触发。
		// 所以另设一条:同一个动作在最近几步里反复出现,就直接顶回去要求换做法。
		if warn := loopWarning(recent); warn != "" {
			st.LastEffect += warn
		}

		// ② 决策(看当前屏 + 上一步效果,选一个动作,或判定完成)。
		// 每步只调这一次模型 —— 规划和反思都内化进 <think> 了,对齐 Open-AutoGLM。
		act, err := b.Decider.Decide(ctx, st, obs)
		if err != nil {
			// 用户点了停止 → ctx 被取消,进行中的模型请求随之返回 "context canceled"。
			// 这是正常操作,不是"决策失败":别当失败去重试、更别把 context canceled 这种
			// 底层错误甩给用户。直接干净收场(manager 会显示"已停止")。
			if ctx.Err() != nil {
				tag(OutcomeCanceled)
				return ctx.Err()
			}
			// 模型调用失败(网络抖动 / 限流 / 超时)同样不该让整个任务陪葬。
			// 退避后重试,连续多次才收场 —— 云端 API 偶发失败是常态,不是终局。
			noProgress++
			b.Log("err", fmt.Sprintf("决策调用失败(累计 %d 次),重试: %v", noProgress, err))
			if !opts.Periodic && noProgress >= 3 {
				tag(OutcomeModelFailed)
				return fmt.Errorf("连续 %d 次决策调用失败: %w", noProgress, err)
			}
			select {
			case <-ctx.Done():
				tag(OutcomeCanceled)
				return ctx.Err()
			case <-time.After(2 * time.Second): // 退避,别把限流打得更死
			}
			continue
		}
		if ctx.Err() != nil {
			tag(OutcomeCanceled)
			return ctx.Err()
		}
		// 人工暂停期间返回的模型动作已失去观察时效；恢复后重新感知，不执行旧动作。
		if paused != nil && paused() {
			if e := waitIfPaused(ctx, paused, b.Log); e != nil {
				tag(OutcomeCanceled)
				return e
			}
			continue
		}
		if act.Done {
			finalMessage = act.FinalMessage
			b.Log("done", "任务判定完成: "+act.Reason)
			tag(OutcomeFinished)
			return nil
		}
		if act.Takeover {
			// 登录/验证码/支付这类只能由人来做。硬闯的结果是在同一个页面空转到步数耗尽,
			// 不如当场交还 —— 对标 Open-AutoGLM 的 Take_over。
			b.Log("takeover", "需要人工接管: "+act.Reason)
			tag(OutcomeTakeover)
			return fmt.Errorf("需要人工接管: %s", act.Reason)
		}
		if act.Tool == "" {
			// 模型这一轮没给出可执行动作(格式没解析出来,或参数不对)。
			// 为此把【整个任务】判死太脆 —— 当成一次"无进展"重试,把具体哪里不对顶回去;
			// 连续多次仍不产出,才由下面同一套「连续无进展」阈值收场。
			noProgress++
			b.Log("warn", fmt.Sprintf("第 %d 步未产出动作(累计 %d 次),重试: %s",
				st.Step, noProgress, truncate(act.Reason, 200)))
			st.LastEffect = "上一步没解析出可执行动作。必须严格按 <think>…</think><answer>do(action=\"…\", …)</answer> 的格式输出,<answer> 里只写一个动作。"
			if !opts.Periodic && noProgress >= 3 {
				tag(OutcomeNoAction)
				return fmt.Errorf("连续 %d 步未产出可执行动作,停止", noProgress)
			}
			continue
		}
		b.Log("decide", act.Tool+logArgsBrief(act.Args))

		// ③ 执行。Wait 和 Note 都是本地动作,不下发设备。
		var out string
		var e error
		switch act.Tool {
		case waitTool:
			time.Sleep(2500 * time.Millisecond)
			out = "已等待 2.5 秒"

		case noteTool:
			// 进度记账。模型处理完一个条目(做完了、或判断该跳过)就记一行,
			// 清单每轮回灌到 user 消息末尾 —— 它因此不需要从二十轮历史里数。
			//
			// 【跳过也要记】。不记的话模型下一轮又滑到同一个东西前面,再纠结一次,
			// 来回打转 —— 那正是 loopWarning 在打的补丁。Manus 的经验也是这条:
			// 失败和跳过的记录不要从上下文里删掉,留着模型才不会重复踩。
			msg := strings.TrimSpace(fmt.Sprint(act.Args["message"]))
			if msg == "" {
				msg = "(没写内容)"
			}
			st.Notes = append(st.Notes, msg)
			out = fmt.Sprintf("已记录第 %d 条", len(st.Notes))
			// 单独打一条 ok 级日志:这是"进度"这件事在控制台上唯一看得见的地方。
			// 没有它,任务跑完报"完成了 7 个"时,你无从知道另外 3 个是没找到、
			// 跳过了、还是它自己以为做完了。
			b.Log("ok", fmt.Sprintf("📝 第 %d 条:%s", len(st.Notes), truncate(msg, 80)))

		default:
			out, e = b.Bridge.CallAction(ctx, task.DeviceID, act.Tool, act.Args)
		}
		st.LastAction = act.Tool
		if errors.Is(e, hub.ErrExecutionUnknown) {
			tag(OutcomeTakeover)
			return fmt.Errorf("设备操作结果未知，已停止自动执行，请先核对: %w", e)
		}
		if e != nil {
			b.Log("err", "执行失败: "+e.Error())
			st.LastResult = "执行失败: " + e.Error()
		} else {
			st.LastResult = out
			if out != "" {
				if act.Tool == "input_text" || act.Tool == "set_clipboard" || act.Tool == "ui_paste" {
					b.Log("act", act.Tool+" → 已返回，输入内容已隐藏")
				} else {
					b.Log("act", act.Tool+" → "+truncate(out, 300))
				}
			}
		}
		time.Sleep(1500 * time.Millisecond) // 等界面稳定

		// ④ 记账。
		//
		// 进历史的是【执行结果】而不是模型的想法 —— 这条很要紧:
		// tap_element 的返回带着被点元素的标题(「视频 红烧猪蹄…」),而模型的 <think> 只会说
		// "我要点第一个"。原先只记后者,于是"浏览几个视频"变成反复进出同一个视频:
		// 模型无从知道自己看过哪条。对标 Mobile-Agent-v2 的 memory unit —— 记事实,不记打算。
		note := act.Tool
		if e != nil {
			note += " ✗ " + truncate(e.Error(), 120)
		} else if out != "" {
			note += " ✓ " + truncate(out, 160)
		} else {
			note += " ✓"
		}
		st.History = append(st.History, fmt.Sprintf("第%d步 %s", st.Step, note))
		if len(st.History) > historyWindow {
			st.History = st.History[len(st.History)-historyWindow:]
		}
		// 记轨迹:成功执行的设备动作(Note 是本地记账、无设备副作用,不进)。obs 是这一步
		// 动作【之前】的屏幕(模型据它决策),坐标点靠它反查控件。供跑通后 flows.Compile 编译成 flow。
		if e == nil && act.Tool != noteTool {
			st.Trace = append(st.Trace, flows.TraceStep{Tool: act.Tool, Args: act.Args, UITree: obs.UITree})
		}
		recent = append(recent, act.Tool+argsBrief(act.Args))
		if len(recent) > loopWindow {
			recent = recent[len(recent)-loopWindow:]
		}

		// 卡死判定:执行报错、或界面根本没动,才算无进展。
		//
		// Wait 和 Note 天然不改变界面,都要豁免:
		//   Wait 不豁免的话,等页面加载会被误判成卡死;
		//   Note 不豁免的话,连记三条进度就把任务判死 —— 而那恰恰是任务【正在推进】的证据。
		if e != nil {
			noProgress++
		} else if act.Tool != waitTool && act.Tool != noteTool && !screenChanged(prev, obs) {
			// 注意这里比的是"动作前 prev"和"本步开头感知到的 obs",下一轮开头会再算一次真正的效果
			noProgress++
		} else {
			noProgress = 0
		}
		if !opts.Periodic && noProgress >= 3 {
			tag(OutcomeStuck)
			return fmt.Errorf("连续 %d 步无进展,停止(若为周期性任务请勾选周期模式)", noProgress)
		}

		prev = obs // 本步动作之前的屏幕,下一轮开头拿它和新画面比,判断这步生效没
	}
	// 把"怎么办"写进错误里 —— 光说"超过最大步数"会让人以为是模型不听话,
	// 而真实情况往往是任务本身就需要更多步(看 10 个视频 × 每个 3~4 步 = 30~40 步)。
	tag(OutcomeMaxSteps)
	return fmt.Errorf("超过最大步数(%d)未完成 —— 任务需要的步数可能本来就更多,"+
		"可设环境变量 BRAIN_MAX_STEPS 调大", b.MaxSteps)
}

// loopWindow 看最近多少步来判断是否在原地打转。
// 取 6 是为了盖住 A→B→A→B→A→B 这种两步一循环的振荡。
const loopWindow = 6

// loopRepeatLimit 同一动作在窗口内出现几次就算打转。
// 3 次:两次可能是合理重试(等加载、滑到底),三次几乎必然是循环。
const loopRepeatLimit = 3

// loopWarning 发现原地打转时,给决策者一句明确的顶回去的话。
func loopWarning(recent []string) string {
	if len(recent) == 0 {
		return ""
	}
	last := recent[len(recent)-1]
	n := 0
	for _, fp := range recent {
		if fp == last {
			n++
		}
	}
	if n < loopRepeatLimit {
		return ""
	}
	return fmt.Sprintf("\n【你在原地打转】最近 %d 步里你把「%s」做了 %d 次,任务没有推进。"+
		"不要再重复它,也不要在两个界面之间来回切换。换一个完全不同的做法:"+
		"滑动看新内容、点别的元素、或者判断目标其实已经达成就 finish。",
		len(recent), truncate(last, 80), n)
}

// screenChanged 判断界面是否真的动了。
//
// 两个信号:前台 App 换了(跳了应用/页面),或可操作元素清单变了(内容刷新、弹窗、键盘弹起)。
// 都是确定性事实,不需要模型。清单是过滤+编号后的文本,界面一动它必然跟着动。
func screenChanged(before, after Observation) bool {
	if before.FgApp != after.FgApp {
		return true
	}
	return before.Elems != after.Elems
}

// describeEffect 把"上一步做了什么、界面有没有因此变化"讲给决策者听。
//
// 这段话顶替了原来那个独立的反思 Agent:它要传两张截图(~230KB)问模型"变了没",
// 实测单次 14~182 秒,而答案本就是确定的。模型该判断的是"变得对不对、下一步做什么",
// 不是"变没变" —— 后者代码比它更清楚。对齐 Open-AutoGLM 的单次调用循环。
func describeEffect(before, after Observation, lastAction string) string {
	if lastAction == "" {
		return ""
	}
	if screenChanged(before, after) {
		s := "上一步(" + lastAction + ")之后界面已变化"
		if before.FgApp != after.FgApp {
			s += ":前台 App 由 " + orNone(before.FgApp) + " 变为 " + orNone(after.FgApp)
		}
		return s + "。请核对这是否是你要的结果,再决定下一步。"
	}
	return "上一步(" + lastAction + ")之后界面【没有任何变化】(前台 App 和可操作元素都一样)—— " +
		"多半没生效。别原样重试,换个做法:检查是不是点错了元素、需要先滚动、或该等页面加载。"
}

func orNone(s string) string {
	if s == "" {
		return "(未知)"
	}
	return s
}

// argsBrief 把动作参数压成一行附在日志里。只记工具名的话,出了问题根本看不出模型
// 到底传了什么 —— 排查"launch_app 连试三次"时就卡在这:三次调用日志长得一模一样。
func argsBrief(args map[string]any) string {
	if len(args) == 0 {
		return ""
	}
	b, err := json.Marshal(args)
	if err != nil {
		return ""
	}
	return " " + truncate(string(b), 200)
}

// logArgsBrief 仅用于公开日志；内部循环判断仍使用原参数，避免脱敏后误判重复动作。
func logArgsBrief(args map[string]any) string {
	safe := make(map[string]any, len(args))
	for key, value := range args {
		if text, ok := value.(string); ok {
			safe[key] = fmt.Sprintf("[已隐藏，%d字]", len([]rune(text)))
		} else {
			switch value.(type) {
			case float64, int, bool:
				safe[key] = value
			default:
				safe[key] = "[已隐藏]"
			}
		}
	}
	return argsBrief(safe)
}

// waitIfPaused 若处于暂停态,阻塞直到继续或被取消。
func waitIfPaused(ctx context.Context, paused func() bool, log func(kind, msg string)) error {
	if paused == nil || !paused() {
		return nil
	}
	log("pause", "已暂停,等待继续…")
	for paused() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(300 * time.Millisecond):
		}
	}
	log("resume", "已继续")
	return nil
}

// WithDeviceContext 为不同入口统一补充设备平台约束，不改变模型动作协议。
func WithDeviceContext(goal, platform, version string) string {
	if platform != "ios" {
		return goal
	}
	return goal + "\n\n设备环境：iOS " + version + "。点击、滑动和输入由 iOS SDK 实现，不使用 ADB、shell 或 Android 输入法。启动应用请采用本机实际列表中的名称或 bundleId，不要猜 com.android.*。iOS 没有 Android 全局 Back 键，返回请点击截图中的返回按钮或使用应用支持的边缘返回手势。"
}
