package tasks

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

// createRuns 在派发前保存本次尝试，人工重试创建新运行，不覆盖旧终态。
// 调用方持有管理器锁，保证任务视图与运行标识一起更新。
func (m *Manager) createRuns(job *Job, tasks []*Task) error {
	if m.Journal == nil || job.TenantID == "" {
		return nil
	}
	batch := "task-" + rand.Text()
	runs := make([]execution.Run, 0, len(tasks))
	for _, task := range tasks {
		inputs := map[string]string{}
		if job.VarName != "" {
			inputs[job.VarName] = task.Content
		}
		snapshot, err := execution.NewSnapshot("workflow", job.snapshot, inputs, map[string]string{"flowRevision": job.snapshot.Revision, "actorId": job.principal.ActorID})
		if err != nil {
			return err
		}
		runs = append(runs, execution.Run{Snapshot: snapshot, ID: "r" + rand.Text(), TenantID: job.TenantID, BatchID: batch, DeviceID: task.DeviceID, Title: task.Name, Flow: job.Flow, Steps: task.Steps})
	}
	body, err := json.Marshal(struct {
		Flow  any
		Tasks []*Task
	}{job.snapshot, tasks})
	if err != nil {
		return err
	}
	digest := sha256.Sum256(body)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, created, err := m.Journal.CreateBatch(ctx, runs, batch, hex.EncodeToString(digest[:]))
	if err != nil {
		return err
	}
	if !created {
		return fmt.Errorf("任务运行标识冲突")
	}
	for i, task := range tasks {
		task.RunID = runs[i].ID
		task.runTenant = job.TenantID
	}
	return nil
}

func (m *Manager) persistTask(task *Task, state execution.State, step int) error {
	if m.Journal == nil || task.runTenant == "" || task.RunID == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return m.Journal.Transition(ctx, task.runTenant, task.RunID, state, step)
}
