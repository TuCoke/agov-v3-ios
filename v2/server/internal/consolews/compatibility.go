package router

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"autogov1/v2/adapters/agentws"
	mcpgateway "autogov1/v2/adapters/mcp"
	"autogov1/v2/core/ai"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/execution/dispatch"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/workflow/engine"
	"autogov1/v2/protocol/compat"
)

// startLegacyAI 保留旧消息名和结果类型，执行收敛到支持租户、取消和日志的 AI 管理器。
// 原 automation/agentv2 实验实现保留为参考，不再通过云端入口读取全局模型凭据。
func (r *Router) startLegacyAI(c *hub.Client, m *proto.ClientMsg, resultType string, maxSteps int) {
	device, goal := m.DeviceID, m.Instruction
	send := func(result brain.RunResult) {
		message := result.Human()
		if result.Outcome == brain.OutcomeFinished {
			message = "执行结束，业务效果待验证"
		}
		_ = c.Send(proto.ServerMsg{Type: resultType, DeviceID: device, OK: result.OK(), Msg: message, Outcome: string(result.Outcome)})
	}
	if device == "" || goal == "" {
		send(brain.RunResult{Outcome: brain.OutcomeSetupFailed, Err: fmt.Errorf("设备和目标不能为空")})
		return
	}
	cfg, err := brain.PickConfig(c.Tenant(), m.Model)
	if err != nil {
		send(brain.RunResult{Outcome: brain.OutcomeSetupFailed, Err: fmt.Errorf("当前租户没有可用模型")})
		return
	}
	err = r.bm.Start(device, goal, c.Token(), cfg, brain.RunOptions{MaxSteps: maxSteps, Principal: c.Identity().OperationPrincipal()}, func(kind, message string) { r.h.Logf(device, "info", "🧠[%s] %s", kind, message) }, send)
	if err != nil {
		send(brain.RunResult{Outcome: brain.OutcomeSetupFailed, Err: err})
	}
}

// startLegacyVision 将单步识别登记为可取消运行；云端不允许使用返回屏幕中点的调试识别器。
func (r *Router) startLegacyVision(c *hub.Client, m *proto.ClientMsg) {
	device, instruction, tap := m.DeviceID, m.Instruction, m.Tap
	send := func(ok bool, message string, x, y float64) {
		_ = c.Send(proto.ServerMsg{Type: "task_result", DeviceID: device, OK: ok, Msg: message, X: x, Y: y})
	}
	if r.Queue == nil {
		send(false, "执行队列未装配", 0, 0)
		return
	}
	if m.Recognizer != "" && m.Recognizer != "llm" {
		send(false, "云端识别仅使用当前租户配置的视觉模型", 0, 0)
		return
	}
	if device == "" || instruction == "" {
		send(false, "设备和识别目标不能为空", 0, 0)
		return
	}
	actor := c.Identity()
	if tap && !actor.Can(perm.DeviceControl) {
		send(false, "没有设备操作权限", 0, 0)
		return
	}
	snapshot, err := execution.NewSnapshot("recognition", map[string]any{"tap": tap, "recognizer": "tenant-vision"}, map[string]string{"instruction": instruction}, map[string]string{"actorId": actor.UserID})
	if err != nil {
		send(false, "识别快照创建失败", 0, 0)
		return
	}
	job := dispatch.WorkJob{Snapshot: snapshot, DeviceID: device, Title: "视觉识别", Steps: 1, Run: func(parent context.Context, gate flows.Gate) (outcome execution.Outcome, runErr error) {
		outcome = execution.Outcome{StopReason: "recognized", SuccessBy: "none"}
		var x, y float64
		defer func() {
			if runErr != nil {
				send(false, "识别或点击未完成，请查看运行记录", 0, 0)
			} else {
				send(true, "识别完成，点击效果需以设备为准", x, y)
			}
		}()
		ctx, cancel := context.WithTimeout(parent, 55*time.Second)
		defer cancel()
		if tap && r.h.Controls != nil {
			controlled, release, err := r.h.Controls.AcquireWithin(ctx, device, actor.TenantID, "recognize:"+rand.Text(), "tool", 5*time.Second)
			if err != nil {
				return outcome, err
			}
			defer release()
			ctx = controlled
		}
		if err := gate(0, 1); err != nil {
			return outcome, err
		}
		jpeg, err := r.h.CaptureScreenshot(device, 8*time.Second)
		if err != nil {
			return outcome, err
		}
		found, px, py, err := mcpgateway.LocateTarget(ctx, jpeg, instruction)
		if err != nil {
			return outcome, err
		}
		if !found {
			return outcome, fmt.Errorf("未找到识别目标")
		}
		x, y = px, py
		if err := ctx.Err(); err != nil {
			return outcome, err
		}
		if err := gate(0, 1); err != nil {
			return outcome, err
		}
		if tap {
			if flows.RecordStep != nil {
				if err := flows.RecordStep(ctx, device, "视觉识别", 0, "点击识别目标", "requested"); err != nil {
					return outcome, err
				}
			}
			if err := gate(0, 1); err != nil {
				return outcome, err
			}
			if err := ctx.Err(); err != nil {
				return outcome, err
			}
			reply, err := r.h.CommandContext(ctx, device, &proto.Cmd{Cmd: "tap", X: x, Y: y}, 15*time.Second)
			if err != nil {
				return outcome, err
			}
			if !reply.OK {
				return outcome, fmt.Errorf("设备点击未完成")
			}
			if flows.RecordStep != nil {
				if err := flows.RecordStep(ctx, device, "视觉识别", 0, "点击识别目标", "returned"); err != nil {
					_ = r.h.HoldDevice(ctx, device)
					return outcome, fmt.Errorf("%w: 点击结果审计未能保存", hub.ErrExecutionUnknown)
				}
			}
			outcome.StopReason = "dispatched"
		}
		return outcome, nil
	}}
	body, _ := json.Marshal(snapshot)
	digest := sha256.Sum256(body)
	if _, err := r.Queue.SubmitWorkForKey(actor, DeviceScope, "视觉识别", []dispatch.WorkJob{job}, "recognize-"+rand.Text(), hex.EncodeToString(digest[:])); err != nil {
		send(false, "识别任务未能提交", 0, 0)
	}
}
