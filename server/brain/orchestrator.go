package brain

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// Brain 编排"规划 → 感知 → 决策 → 执行 → 反思"循环(方案 B)。
type Brain struct {
	Model     ModelClient
	Bridge    ToolBridge
	Planner   *Planner
	Decider   *Decider
	Reflector *Reflector
	MaxSteps  int
	Log       func(kind, msg string) // 打点:CLI 打印;服务端接到 hub.Logf → 控制台本机日志
}

// New 组装 Brain(三角色共用同一个模型客户端)。
func New(cfg Config, model ModelClient, bridge ToolBridge, log func(kind, msg string)) *Brain {
	if log == nil {
		log = func(string, string) {}
	}
	steps := cfg.MaxSteps
	if steps <= 0 {
		steps = 15
	}
	return &Brain{
		Model:     model,
		Bridge:    bridge,
		Planner:   &Planner{model: model},
		Decider:   &Decider{model: model},
		Reflector: &Reflector{model: model},
		MaxSteps:  steps,
		Log:       log,
	}
}

// Run 执行一次任务(默认模式,无暂停/周期),供 CLI 等直接调用。
func (b *Brain) Run(ctx context.Context, task Task) error {
	return b.RunControlled(ctx, task, RunOptions{}, nil)
}

// RunControlled 带控制的执行:支持 ctx 取消、暂停(paused 非空时每步检查)、周期模式。
// 卡死判定改为「连续无进展」——反思判 correct 清零,ineffective/erroneous 累加;周期模式不因此中止。
func (b *Brain) RunControlled(ctx context.Context, task Task, opts RunOptions, paused func() bool) error {
	tools := b.Bridge.ActionTools()
	st := &State{Task: task}
	noProgress := 0
	planDirty := true // 首步必规划;之后仅当有新动作生效时才重算进度

	// 首次感知;之后每步复用"动作后"截图作为下一步感知,省一半截图。
	obs, err := b.Bridge.Perceive(ctx, task.DeviceID)
	if err != nil {
		return fmt.Errorf("感知失败: %w", err)
	}

	for st.Step = 1; st.Step <= b.MaxSteps; st.Step++ {
		if err := waitIfPaused(ctx, paused, b.Log); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err // 被停止
		}
		b.Log("step", fmt.Sprintf("第 %d 步", st.Step))

		// ① 规划(压缩历史 → 任务进度)。上一步无效/出错时没有新动作入账,输入与上次完全相同,
		// 结果必然等价 —— 跳过省一次模型调用(纠正信息走 st.LastReflection 直达决策者)。
		if planDirty {
			if prog, e := b.Planner.Update(ctx, st); e == nil {
				st.Progress = prog
				b.Log("plan", prog)
			}
			planDirty = false
		}

		// ② 决策(看当前屏,选一个动作,或判定完成)
		act, err := b.Decider.Decide(ctx, st, obs, tools)
		if err != nil {
			// 模型调用失败(网络抖动 / 限流 / 超时)同样不该让整个任务陪葬。
			// 退避后重试,连续多次才收场 —— 云端 API 偶发失败是常态,不是终局。
			noProgress++
			b.Log("err", fmt.Sprintf("决策调用失败(累计 %d 次),重试: %v", noProgress, err))
			if !opts.Periodic && noProgress >= 3 {
				return fmt.Errorf("连续 %d 次决策调用失败: %w", noProgress, err)
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(2 * time.Second): // 退避,别把限流打得更死
			}
			continue
		}
		if act.Done {
			b.Log("done", "任务判定完成: "+act.Reason)
			return nil
		}
		if act.Tool == "" {
			// 模型这一轮没给出工具调用。通用模型偶尔就是只吐一段描述而不调工具,
			// 为此把【整个任务】判死太脆了 —— 当成一次"无进展"重试,并明确顶回去要求调工具;
			// 连续多次仍不产出,才由下面同一套「连续无进展」阈值收场。
			noProgress++
			b.Log("warn", fmt.Sprintf("第 %d 步未产出动作(累计 %d 次),重试: %s",
				st.Step, noProgress, truncate(act.Reason, 200)))
			st.LastReflection = "上一步你没有调用任何工具。必须调用一个工具来推进任务,不要只描述计划。"
			if !opts.Periodic && noProgress >= 3 {
				return fmt.Errorf("连续 %d 步未产出可执行动作,停止", noProgress)
			}
			continue
		}
		b.Log("decide", act.Tool+argsBrief(act.Args)+" — "+act.Reason)

		// ③ 执行(经 MCP 下发)。返回内容必须留给下一步的决策者 —— 查询类工具的结果就是决策依据。
		out, e := b.Bridge.CallAction(ctx, task.DeviceID, act.Tool, act.Args)
		st.LastAction = act.Tool
		if e != nil {
			b.Log("err", "执行失败: "+e.Error())
			st.LastResult = "执行失败: " + e.Error()
		} else {
			st.LastResult = out
			if out != "" {
				b.Log("act", act.Tool+" → "+truncate(out, 300))
			}
		}
		time.Sleep(1500 * time.Millisecond) // 等界面稳定

		// ④ 反思(比动作前 obs 与动作后 after)
		after, _ := b.Bridge.Perceive(ctx, task.DeviceID)
		v, _ := b.Reflector.Judge(ctx, act, obs, after, task.Goal)
		b.Log("reflect", v.Status+": "+v.Note)
		switch v.Status {
		case "erroneous":
			st.LastReflection = "上一步出错: " + v.Note
			_, _ = b.Bridge.CallAction(ctx, task.DeviceID, "press_key", map[string]any{"key": 4}) // 回退:返回键
			time.Sleep(1200 * time.Millisecond)
			if fresh, e := b.Bridge.Perceive(ctx, task.DeviceID); e == nil {
				after = fresh // 回退后重新感知,避免下一步看到过时画面
			}
		case "ineffective":
			st.LastReflection = "上一步无效: " + v.Note // 决策据此重试
		default: // correct
			st.History = append(st.History, act.Tool+" ✓ "+act.Reason)
			if len(st.History) > historyWindow {
				st.History = st.History[len(st.History)-historyWindow:] // 早期动作已折叠进 Progress,裁掉
			}
			st.LastReflection = ""
			planDirty = true
		}

		// 卡死判定:看「有没有进展」而非「动作像不像」。反思 correct 清零,否则累加;周期模式不中止。
		if v.Status == "correct" {
			noProgress = 0
		} else {
			noProgress++
		}
		if !opts.Periodic && noProgress >= 3 {
			return fmt.Errorf("连续 %d 步无进展,停止(若为周期性任务请勾选周期模式)", noProgress)
		}

		obs = after // 复用为下一步感知
	}
	return fmt.Errorf("超过最大步数(%d)未完成", b.MaxSteps)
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
