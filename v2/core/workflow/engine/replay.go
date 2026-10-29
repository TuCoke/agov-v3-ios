package flows

import (
	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	hub "autogov1/v2/core/devices"
	"autogov1/v2/protocol/compat"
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
func Run(h hub.Driver, f *Flow, deviceID string, params map[string]string, gate Gate) error {
	return RunContext(context.Background(), h, f, deviceID, params, gate)
}

// RunContext 为整个流程保留可信身份与取消信号，参数使用私有副本保存工具结果。
func RunContext(ctx context.Context, h hub.Driver, f *Flow, deviceID string, params map[string]string, gate Gate) (resultErr error) {
	if f == nil {
		return fmt.Errorf("流程不能为空")
	}
	values := make(map[string]string, len(params))
	for k, v := range params {
		values[k] = v
	}
	params = values
	var start int
	var restoreErr error
	ctx, start, params, restoreErr = restoreCheckpoint(ctx, f, deviceID, params)
	if restoreErr != nil {
		return restoreErr
	}
	runKey := "f" + rand.Text()
	if runtime, ok := ctx.Value(checkpointKey{}).(*checkpointRuntime); ok {
		runKey = "flow:" + runtime.lease.RunID
	}
	if AuthorizeRun != nil {
		if err := AuthorizeRun(ctx, deviceID); err != nil {
			return err
		}
	}
	if h.Controller() != nil {
		tenant := ""
		if principal, ok := operation.PrincipalFromContext(ctx); ok {
			tenant = principal.TenantID
		}
		controlled, release, err := h.Controller().Acquire(ctx, deviceID, tenant, runKey, "flow")
		if err != nil {
			return err
		}
		defer release()
		ctx = controlled
	}
	defer func() {
		if recover() != nil {
			resultErr = fmt.Errorf("%w: 流程执行器异常", hub.ErrExecutionUnknown)
			_ = h.HoldDevice(ctx, deviceID)
		}
	}()
	// 🧠 前缀 → 对话面板也解析得到(它只认 🧠 行)。关键节点(开始/完成/失败/自愈)进对话,
	// 39 条逐步细节仍留在「本机日志」,不刷屏。
	h.Logf(deviceID, "info", "🧠 ▶ 回放「%s」开始(%d 步)", f.Name, len(f.Steps))
	for i, s := range f.Steps {
		if i < start {
			continue
		}
		resuming := false
		if runtime, ok := ctx.Value(checkpointKey{}).(*checkpointRuntime); ok && runtime.resume != nil && runtime.resume.Step == i {
			resuming = true
		}
		if AuthorizeRun != nil {
			if err := AuthorizeRun(ctx, deviceID); err != nil {
				return err
			}
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		// 禁用的步骤整步跳过,连试都不试。发布这类不可逆动作靠它兜底 ——
		// 「可选」只是"失败不中断",拦不住任何事。
		if s.Off && !resuming {
			h.Logf(deviceID, "info", "  [%d/%d] %s 已禁用,跳过", i+1, len(f.Steps), s.Do)
			continue
		}
		matches, conditionErr := true, error(nil)
		if !resuming {
			matches, conditionErr = Evaluate(s.When, params)
		}
		if conditionErr != nil {
			return conditionErr
		}
		if !matches {
			h.Logf(deviceID, "info", "  [%d/%d] 条件不满足，跳过", i+1, len(f.Steps))
			continue
		}
		// 概率步:掷一次决定做不做。种草这类互动必须这样 ——
		// 见帖就赞、逢帖必评不是真人行为,几十台设备做出一样的动作组合更是明摆着。
		if !resuming && !shouldRun(s.Prob) {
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
		// 提交和工具调用不能套用设备观察步骤的自动重试。
		if s.Submit || s.Do == "调用工具" || s.Do == "创建等待" || s.Do == "等待事件" || s.Do == "人工确认" {
			tries = 1
		}
		for attempt := 1; attempt <= tries; attempt++ {
			if AuthorizeRun != nil {
				if err := AuthorizeRun(ctx, deviceID); err != nil {
					return err
				}
			}
			if errors.Is(err, hub.ErrExecutionUnknown) || errors.Is(err, operation.ErrUncertain) {
				return err
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if attempt > 1 && gate != nil {
				if err := gate(i, len(f.Steps)); err != nil {
					return err
				}
			}
			if RecordStep != nil {
				if auditErr := RecordStep(ctx, deviceID, f.Name, i, s.Do, "requested"); auditErr != nil {
					return fmt.Errorf("步骤审计不可写入，未执行该步骤")
				}
			}
			switch s.Do {
			case "创建等待", "等待事件", "人工确认":
				err = runWaitingStep(ctx, s, params, i)
			case "调用工具":
				err = runTool(ctx, s, params, fmt.Sprintf("%s-%d", runKey, i))
			case "等":
				timer := time.NewTimer(pickSec(s.Sec, s.SecMax))
				select {
				case <-ctx.Done():
					timer.Stop()
					return ctx.Err()
				case <-timer.C:
				}
				err = nil
			default:
				if !h.IsOnline(deviceID) {
					return fmt.Errorf("设备不在线，停止执行")
				}
				err = runStepContext(ctx, h, deviceID, s, params)
			}
			if errors.Is(err, execution.ErrWorkflowWaiting) {
				return err
			}
			if RecordStep != nil {
				phase := "returned"
				if err != nil {
					phase = "failed"
				}
				if errors.Is(err, hub.ErrExecutionUnknown) || errors.Is(err, operation.ErrUncertain) {
					phase = "unknown"
				}
				if auditErr := RecordStep(ctx, deviceID, f.Name, i, s.Do, phase); auditErr != nil {
					_ = h.HoldDevice(ctx, deviceID)
					return fmt.Errorf("%w: 步骤结果审计未能保存", hub.ErrExecutionUnknown)
				}
			}
			if errors.Is(err, hub.ErrExecutionUnknown) || errors.Is(err, operation.ErrUncertain) {
				return err
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err == nil {
				if attempt > 1 {
					h.Logf(deviceID, "ok", "  [%d/%d] %s 第 %d 次尝试成功", i+1, len(f.Steps), s.Do, attempt)
				}
				break
			}
			if errors.Is(err, hub.ErrExecutionUnknown) || errors.Is(err, operation.ErrUncertain) || errors.Is(err, operation.ErrDenied) || ctx.Err() != nil {
				return err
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
				timer := time.NewTimer(back)
				select {
				case <-ctx.Done():
					timer.Stop()
					return ctx.Err()
				case <-timer.C:
				}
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
	if err := ctx.Err(); err != nil {
		return err
	}
	if AuthorizeRun != nil {
		if err := AuthorizeRun(ctx, deviceID); err != nil {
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
func withAIFallback(h hub.Driver, id string, s Step, do func() error) error {
	return withAIFallbackContext(context.Background(), h, id, s, do)
}

func withAIFallbackContext(ctx context.Context, h hub.Driver, id string, s Step, do func() error) error {
	guard := func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if AuthorizeRun != nil {
			return AuthorizeRun(ctx, id)
		}
		return nil
	}
	if err := guard(); err != nil {
		return err
	}
	err := do()
	// s.Opt(可选步骤)不兜底:它【本来就可能不存在】(草稿提示、权限框不是每次都出),
	// 缺席是正常情况。给它兜底等于每次它合法缺席都白跑一次截图+模型 —— 又慢又费钱。
	// 可选步骤维持老行为:找不到就快速跳过。
	if err == nil || Assist == nil || s.Opt || errors.Is(err, hub.ErrExecutionUnknown) || errors.Is(err, operation.ErrDenied) {
		return err
	}
	if err := guard(); err != nil {
		return err
	}
	goal := aiGoal(s)
	// 最多兜底 3 轮:一个弹窗关掉后可能还叠着下一个
	for k := 0; k < 3; k++ {
		var act string
		var aerr error
		if contextual, ok := Assist.(ContextAIAssist); ok {
			act, aerr = contextual.RecoverContext(ctx, id, goal, guard)
		} else if AuthorizeRun != nil {
			return fmt.Errorf("AI兜底器不支持当前授权及取消契约")
		} else {
			act, aerr = Assist.Recover(id, goal)
		}
		if aerr != nil {
			if errors.Is(aerr, hub.ErrExecutionUnknown) || errors.Is(aerr, operation.ErrUncertain) || errors.Is(aerr, operation.ErrDenied) || ctx.Err() != nil {
				return aerr
			}
			// 兜底本身出错(没配模型/网络)—— 别掩盖真正的失败原因
			h.Logf(id, "warn", "  🛟 AI 兜底不可用: %v", aerr)
			return err
		}
		switch act {
		case "dismiss":
			h.Logf(id, "info", "🧠 🛟 兜底:关掉挡路的弹窗,重试「%s」", s.Val)
			timer := time.NewTimer(800 * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
			if err := guard(); err != nil {
				return err
			}
			if err = do(); err == nil {
				return nil
			}
			if errors.Is(err, hub.ErrExecutionUnknown) || errors.Is(err, operation.ErrDenied) {
				return err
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

func runStep(h hub.Driver, id string, s Step, params map[string]string) error {
	return runStepContext(context.Background(), h, id, s, params)
}
func runStepContext(ctx context.Context, h hub.Driver, id string, s Step, params map[string]string) error {
	guard := func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if AuthorizeRun != nil {
			return AuthorizeRun(ctx, id)
		}
		return nil
	}
	var sendErr error
	send := func(cmd *proto.Cmd) {
		if sendErr != nil {
			return
		}
		if sendErr = guard(); sendErr == nil {
			var reply hub.Reply
			reply, sendErr = h.CommandContext(ctx, id, cmd, 2*time.Minute)
			if errors.Is(sendErr, hub.ErrAcknowledgmentUnsupported) {
				sendErr = fmt.Errorf("%w: %v", operation.ErrDenied, sendErr)
			}
			if sendErr == nil && !reply.OK {
				sendErr = fmt.Errorf("设备动作返回失败")
			}
		}
	}
	query := func(cmd *proto.Cmd, timeout time.Duration) (hub.Reply, error) {
		if sendErr != nil {
			return hub.Reply{}, sendErr
		}
		if err := guard(); err != nil {
			return hub.Reply{}, err
		}
		return h.CommandContext(ctx, id, cmd, timeout)
	}
	sleep := func(sec float64) {
		timer := time.NewTimer(time.Duration(sec*1000) * time.Millisecond)
		defer timer.Stop()
		select {
		case <-ctx.Done():
		case <-timer.C:
		}
	}
	switch s.Do {
	case "亮屏":
		send(&proto.Cmd{Cmd: "wake"})
		sleep(0.6)
	case "强停App": // 冷启前先杀,保证从首页干净进入(不复用旧任务栈的中间页)
		if pkg, ok := resolveApplication(ctx, id, value(s, params)); ok {
			send(&proto.Cmd{Cmd: "app_stop", Pkg: pkg})
			sleep(0.8)
		}
	case "打开App":
		pkg, ok := resolveApplication(ctx, id, value(s, params))
		if !ok {
			return fmt.Errorf("无法识别应用 %q", value(s, params))
		}
		send(&proto.Cmd{Cmd: "open_app", Pkg: pkg})
		sleep(1)
	case "点坐标":
		send(&proto.Cmd{Cmd: "tap", X: s.X, Y: s.Y})
		sleep(0.5)
	case "滑动坐标":
		dur := 300
		send(&proto.Cmd{Cmd: "swipe", X: s.X, Y: s.Y, X2: s.X2, Y2: s.Y2, Dur: dur})
		sleep(0.5)
	case "按键":
		key := 4 // back
		if value(s, params) == "home" {
			key = 3
		}
		send(&proto.Cmd{Cmd: "key", Key: key})
		sleep(0.5)
	case "输入":
		send(&proto.Cmd{Cmd: "text", Text: value(s, params)})
		sleep(0.5)
	case "输入中文":
		txt := value(s, params)
		if strings.TrimSpace(txt) == "" {
			return nil // 空内容(如未填标题)→ 跳过,不粘空
		}
		// ① 剪贴板 + 粘贴。最快,而且【不动系统输入法】——
		// 切输入法这件事对真人是有感的(切走之后他自己打字就没键盘了),能不切就不切。
		send(&proto.Cmd{Cmd: "set_clipboard", Text: txt})
		sleep(0.4)
		rep, err := query(&proto.Cmd{Cmd: "ui_paste"}, 15*time.Second)
		if err != nil {
			return err
		}
		if err == nil && rep.OK {
			sleep(0.5)
			return nil
		}
		// ② 粘贴不成 → 走键入(agent 侧按 IME → 桥 → shell 依次兜底)。
		//
		// 粘贴走的是无障碍 ACTION_PASTE,而【自绘 / WebView 输入框根本不实现它】:
		// 闲鱼的描述框是 FrameLayout、editable=false,粘贴当场被 refused
		// (真机日志:"焦点控件拒绝了这个动作")。commitText 和真人打字同一条路径,
		// 这类框都吃得下。
		//
		// 【这里【不】自己切输入法】—— 切过一次才知道:切 IME 会让当前输入框
		// 失去焦点(系统 restart input),于是键入立刻报"屏幕上没有获得焦点的输入框",
		// 重试三次全一样。正确顺序是【先切好输入法,再点输入框】,
		// 那是流程的编排问题,得用「开输入法」/「关输入法」两个动作显式表达,
		// 不能藏在这一步里事后补救。
		h.Logf(id, "info", "  粘贴不被接受(多半是自绘/WebView 输入框),改走键入")
		rep2, err2 := query(&proto.Cmd{Cmd: "text", Text: txt}, 20*time.Second)
		if err2 != nil {
			return fmt.Errorf("键入失败: %w", err2)
		}
		if !rep2.OK {
			return fmt.Errorf("键入失败: %s —— 若这是自绘/WebView 输入框,在【点它之前】加一步「开输入法」"+
				"(切输入法会让已聚焦的框丢焦点,所以必须先切后点),输完再「关输入法」", rep2.Msg)
		}
		sleep(0.5)
	case "找字点", "找字并点":
		// OCR 找字同样要轮询:文字要等页面渲染出来才认得到,
		// 慢机上首次 OCR 往往扫到的还是上一屏。
		//
		// 【这一步同样挂 AI 兜底】原来只有控件类动作有,而以 OCR 为主的流程
		// (闲鱼那条几乎全是找字点)等于整条路没有兜底 —— 一个没预料到的弹窗
		// 就把整条流程判死。找不到文字的原因和找不到控件是同一批:
		// 改版把字改了、插屏挡住了、页面还停在上一屏。AI 能处理的正是这些。
		find := func() error {
			return waitForContext(ctx, stepTimeout(s), func() error {
				rep, err := query(&proto.Cmd{Cmd: "find_text", Val: value(s, params), Tap: true}, 15*time.Second)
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
			})
		}
		if err := withAIFallbackContext(ctx, h, id, s, find); err != nil {
			return err
		}
		sleep(0.5)
	case "控件点", "控件点坐标":
		// 按选择器定位控件(认 text/desc/id 而不是屏幕像素,不受字体、渲染、缩放影响),
		// 然后【点它中心的坐标】。两个动作名是同一件事 —— "控件点坐标"是老模板的写法,
		// 留着当别名,库里存的流程不用迁。
		//
		// 【为什么默认是坐标点,不是 performAction】
		//
		// ① 坐标点(默认):tap → 桥构造 MotionEvent → injectInputEvent。事件带真触摸屏
		//    deviceId、TOOL_TYPE_FINGER、逐帧 pressure/size(见 Utils.java 的 build),
		//    App 侧读到的就是一次真手指触摸。
		// ② performAction:无障碍动作,【根本不构造 MotionEvent】(Utils.java uiAct 末尾
		//    那行 ACTION_CLICK)。我们那套触摸指纹在这条路上没有载体 —— 一次点击零触摸
		//    事件,对读物理指纹的风控反而是更明显的信号。
		//
		// 坐标点还顺手修掉一个老坑:uiAct 遇到自身不可点的节点会一路向上找可点祖先,
		// 在列表/下拉这类结构里往往爬到整个容器 —— performAction 返回 true、引擎报成功、
		// 界面却纹丝不动。小红书相册切文件夹就栽在这:文件夹名节点 clickable=false,
		// 爬到 RecyclerView,一路 ok,结果没切文件夹,按位置勾中了别人的截图。
		// 坐标点由触摸分发决定命中谁,不存在"点到容器上"这回事。
		//
		// 代价是每步要把整棵控件树拉回服务端匹配(nodeCenter),而 performAction 是
		// 桥内找+点、零传输。真机实测控件树恒在 104~126 个节点(RecyclerView 会回收),
		// 一次几十 KB,这个代价换完整指纹 + 不再假成功是划算的。
		//
		// 点法="动作" 退回 performAction —— 留给坐标点不到的控件:被遮挡、尺寸为 0
		// 但可点、在滚动容器可视区之外。这些 performAction 照样能点,因为它不经过触摸分发。
		by := s.By
		if by == "" {
			by = "text"
		}
		val := value(s, params)
		// 定位 + 点整个作为一个闭包,这样 AI 兜底成功与否都以"点没点成"为准,
		// 不会出现"AI 已经点过了、这里又拿旧坐标点一次"。
		// 轮询等待:控件树里还没有这个控件,多半是页面没渲染完而不是它不存在。
		click := func() error {
			if IsActionHit(s.Hit) {
				return waitForContext(ctx, stepTimeout(s), func() error {
					rep, err := query(&proto.Cmd{Cmd: "ui_click", By: by, Val: val}, 15*time.Second)
					if err != nil {
						return err
					}
					if !rep.OK {
						return fmt.Errorf("%s", rep.Msg)
					}
					return nil
				})
			}
			// 序号在 JSON 里是字符串(要能写 "{{序号}}" 让插槽填),这里转成数字。
			// 转不动就当场报错:留着它按"第 1 个"处理的话,多图发布会一直勾同一张,
			// 而流程从头到尾都报成功 —— 那种错最难查。
			nth := 1
			if v := strings.TrimSpace(s.Nth); v != "" {
				n, err := strconv.Atoi(v)
				if err != nil {
					return fmt.Errorf("序号 %q 不是数字(插槽占位符没被替换?)", s.Nth)
				}
				nth = n
			}
			var x, y float64
			if err := waitForContext(ctx, stepTimeout(s), func() error {
				var e error
				x, y, e = nodeCenter(h, id, by, val, s.Class, nth)
				return e
			}); err != nil {
				return err
			}
			send(&proto.Cmd{Cmd: "tap", X: x, Y: y})
			return nil
		}
		if err := withAIFallbackContext(ctx, h, id, s, click); err != nil {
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
		if err := waitForContext(ctx, stepTimeout(s), func() error {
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
		send(&proto.Cmd{Cmd: "tap", X: x, Y: y})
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
		if err := waitForContext(ctx, 5*time.Second, func() error {
			got, ok := selectedCount(h, id)
			if !ok || got == idx+1 {
				return nil // 读不到计数就不判(有些页面没有那个按钮)
			}
			return fmt.Errorf("点了第 %d 张但已选中 %d 张(点击落空,布局可能刚变过)", idx+1, got)
		}); err != nil {
			return err
		}

	case "开输入法", "关输入法":
		// 会话式 IME:切到 ADBKeyBoard(开)/ 切回原来的输入法(关)。
		//
		// 【为什么要在流程里显式写,而不是让「输入中文」自己临时切】
		// 切输入法会让当前已聚焦的输入框【丢掉焦点】(系统 restart input)。
		// 所以顺序必须是:开输入法 → 点输入框 → 输入 → 关输入法。
		// 反过来(点完框再切)必然报"屏幕上没有获得焦点的输入框",真机上重试三次全一样。
		//
		// 【关一定要写】留着 ADBKeyBoard 不切回去,机主拿起手机会对着一个
		// 没有可见键盘的输入法,自己一个字都打不了。流程中途失败时它可能来不及执行,
		// 所以这一步也标「可选」比较稳 —— 关不上不该让整条流程失败。
		cmd := "ime_on"
		if s.Do == "关输入法" {
			cmd = "ime_off"
		}
		rep, err := query(&proto.Cmd{Cmd: cmd}, 15*time.Second)
		if err != nil {
			return err
		}
		if !rep.OK {
			return fmt.Errorf("%s", rep.Msg)
		}
		sleep(0.4) // 切换有动画/重建输入连接,给它一点时间再往下点

	case "等文字":
		// 等某段文字出现,【只等不点】。
		//
		// 【为什么必须单独一个动作】「找字点」的 tap 是写死 true 的,拿它当
		// "等页面就绪"的判据会真的把那个字点下去。闲鱼流程里就这么栽过:
		// 用「找字点 存草稿」等图片上传完(上传完顶部才从「草稿箱·N」变成「存草稿」),
		// 结果它把存草稿点了 —— 发布页关闭、后面十几步全在首页上找不到东西,
		// 还给账号留了一条垃圾草稿。加一个 back 也退不掉,因为草稿【已经存了】。
		//
		// 等待某个状态出现,和点击某个东西,是两种意图。共用一个动作迟早出这种事。
		if err := waitForContext(ctx, stepTimeout(s), func() error {
			rep, err := query(&proto.Cmd{Cmd: "find_text", Val: value(s, params), Tap: false}, 15*time.Second)
			if err != nil {
				return err
			}
			if !rep.OK {
				return fmt.Errorf("%s", rep.Msg)
			}
			var r struct {
				Found bool `json:"found"`
			}
			_ = json.Unmarshal(rep.Data, &r)
			if !r.Found {
				return fmt.Errorf("还没出现 %q", value(s, params))
			}
			return nil
		}); err != nil {
			return err
		}

	case "按位输入":
		// 【自定义数字键盘】:一位一位点数字按钮,而不是往输入框塞文本。
		//
		// 闲鱼的价格面板就是这样 —— 它自带一个九宫格数字键盘,不走系统输入法,
		// 所以 input_text / 剪贴板 / commitText 全都塞不进去,只能点。
		// (test.js 当年在「价格设置」这步退回找图,根因就是这个,不是页面定位不了。)
		//
		// 为什么做成一个动作而不是让派发层把价格拆成插槽数据:价格在素材里
		// 就是一个值,拆成 ['9','9'] 是【这个键盘】的实现细节,不该泄漏到素材和派发层。
		// 换个不用自定义键盘的平台,同一条素材、同一个「价格」变量,改流程就行。
		//
		// 每一位走 OCR 找字点:数字键在屏幕上就是写着的数字,认字最直接;
		// 页面每点一位都可能重排(输入区变宽把键盘挤动),所以每位都重新找一次,
		// 不缓存坐标。
		digits := value(s, params)
		if strings.TrimSpace(digits) == "" {
			return fmt.Errorf("按位输入没给内容(变量 %q 是空的?)", s.Var)
		}
		for i, ch := range digits {
			key := string(ch)
			if err := waitForContext(ctx, stepTimeout(s), func() error {
				rep, err := query(&proto.Cmd{Cmd: "find_text", Val: key, Tap: true}, 15*time.Second)
				if err != nil {
					return err
				}
				if !rep.OK {
					return fmt.Errorf("%s", rep.Msg)
				}
				var r struct {
					Found bool `json:"found"`
				}
				_ = json.Unmarshal(rep.Data, &r)
				if !r.Found {
					return fmt.Errorf("键盘上没找到 %q", key)
				}
				return nil
			}); err != nil {
				// 报第几位:输了一半失败时,屏幕上已经有前几位了,
				// 直接重试整步会把它们再输一遍(变成 9999)。错误里说清楚到哪一位断的。
				return fmt.Errorf("按位输入 %q 的第 %d 位(%q)失败: %w", digits, i+1, key, err)
			}
			sleep(0.25) // 键与键之间留一点间隔,连点太快真机上会吞键
		}

	case "清空目录":
		// 派发前清空图片落地目录。必须有这一步:勾选是按【位置】点的,
		// 目录里留着上次的图,位置就全错 —— 真机上因此发出过一张陌生截图。
		// 只删该目录下的文件,不递归、不碰子目录。
		if s.Path == "" {
			return fmt.Errorf("清空目录没写路径")
		}
		rep, err := query(&proto.Cmd{Cmd: "clear_dir", Path: s.Path}, 20*time.Second)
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
		rep, err := query(&proto.Cmd{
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
	if sendErr != nil {
		return sendErr
	}
	return ctx.Err()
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
func nodeCenter(h hub.Driver, id, by, val, class string, nth int) (float64, float64, error) {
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
	if n, hits, ok := PickNth(nodes, by, val, class, nth); ok {
		return n.CX, n.CY, nil
	} else if hits > 0 {
		// 【命中了但不够数】和"一个都没命中"是两回事,错误信息必须分开:
		// 前者多半是页面只渲染出了前几项(网格还没滚到/还没加载完),重试有意义;
		// 后者是选择器本身不对,重试多少次都一样。
		return 0, 0, fmt.Errorf("要第 %d 个 [%s=%q] 但只匹配到 %d 个(页面可能没加载完)", nth, by, val, hits)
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
func gridNodes(h hub.Driver, id string) ([]GridNode, error) {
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
