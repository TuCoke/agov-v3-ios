package brain

import (
	"context"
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

		// ① 规划(压缩历史 → 任务进度)
		if prog, e := b.Planner.Update(ctx, st); e == nil {
			st.Progress = prog
			b.Log("plan", prog)
		}

		// ② 决策(看当前屏,选一个动作,或判定完成)
		act, err := b.Decider.Decide(ctx, st, obs, tools)
		if err != nil {
			return fmt.Errorf("决策失败: %w", err)
		}
		if act.Done {
			b.Log("done", "任务判定完成: "+act.Reason)
			return nil
		}
		if act.Tool == "" {
			return fmt.Errorf("决策未产出可执行动作: %s", act.Reason)
		}
		b.Log("decide", act.Tool+" — "+act.Reason)

		// ③ 执行(经 MCP 下发)
		if _, e := b.Bridge.CallAction(ctx, task.DeviceID, act.Tool, act.Args); e != nil {
			b.Log("err", "执行失败: "+e.Error())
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
			st.LastReflection = ""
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
