package brain

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"autogov1/v2/core/execution"
)

func (m *Manager) createRun(task *runningTask, device, goal string, cfg Config, opts RunOptions) error {
	if m.Journal == nil {
		return nil
	}
	if opts.Principal.TenantID == "" {
		return fmt.Errorf("AI运行缺少可信租户")
	}
	id := "ai" + rand.Text()
	task.run = execution.Run{ID: id, TenantID: opts.Principal.TenantID, BatchID: id, DeviceID: device, Title: "AI任务", Flow: "AI", Steps: pickSteps(opts, cfg)}
	snapshot, snapshotErr := execution.NewSnapshot("ai", map[string]any{"model": cfg.Model, "modelId": cfg.ModelID, "baseUrl": cfg.BaseURL, "maxSteps": task.run.Steps, "periodic": opts.Periodic}, map[string]string{"goal": goal}, map[string]string{"actorId": opts.Principal.ActorID})
	if snapshotErr != nil {
		return snapshotErr
	}
	task.run.Snapshot = snapshot
	// 指纹不存储目标正文或模型凭据；运行表只保留生命周期元数据。
	body, err := json.Marshal(struct {
		Device, Goal, Model string
		Steps               int
	}{device, goal, cfg.Model, task.run.Steps})
	if err != nil {
		return err
	}
	digest := sha256.Sum256(body)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, created, err := m.Journal.CreateBatch(ctx, []execution.Run{task.run}, id, hex.EncodeToString(digest[:]))
	if err != nil {
		return err
	}
	if !created {
		return fmt.Errorf("AI运行标识冲突")
	}
	return nil
}

func (m *Manager) startRun(task *runningTask) error {
	if m.Journal == nil || task.run.ID == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return m.Journal.Transition(ctx, task.run.TenantID, task.run.ID, execution.Running, 0)
}

func (m *Manager) finishRun(task *runningTask, result RunResult) error {
	if m.Journal == nil || task.run.ID == "" {
		return nil
	}
	state := execution.Failed
	switch result.Outcome {
	case OutcomeFinished:
		// 模型说完成不等于业务效果验证成功，单独保留待验证终态。
		state = execution.Completed
		if result.Success != nil && *result.Success && result.SuccessBy == "verify" {
			state = execution.Succeeded
		}
	case OutcomeCanceled:
		state = execution.Canceled
	case OutcomeTakeover:
		state = execution.Interrupted
	}
	step := result.Steps
	if step < 0 {
		step = 0
	}
	if step > task.run.Steps {
		step = task.run.Steps
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return m.Journal.FinishRun(ctx, task.run.TenantID, task.run.ID, state, step, execution.Outcome{StopReason: string(result.Outcome), Success: result.Success, SuccessBy: result.SuccessBy, Output: result.journalOutput()})
}

// journalOutput 持久保存公开答复和进度记录，不能再只留下“执行完成”。
// 超长内容明确标记截断，避免超过运行记录 16KiB 的契约而导致收尾失败、设备无法交接。
func (r RunResult) journalOutput() json.RawMessage {
	if r.FinalMessage == "" && len(r.Notes) == 0 {
		return nil
	}
	payload := struct {
		Summary   string   `json:"summary,omitempty"`
		Notes     []string `json:"notes,omitempty"`
		Truncated bool     `json:"truncated,omitempty"`
	}{Summary: r.FinalMessage, Notes: r.Notes}
	for {
		out, _ := json.Marshal(payload)
		if len(out) <= 16<<10 {
			return out
		}
		payload.Truncated = true
		if len(payload.Notes) > 0 {
			payload.Notes = payload.Notes[:len(payload.Notes)-1]
		} else {
			payload.Summary = truncate(payload.Summary, len(payload.Summary)/2)
		}
	}
}
