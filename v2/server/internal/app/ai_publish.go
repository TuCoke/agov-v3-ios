package app

import (
	"autogov1/v2/server/internal/campaign"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/core/ai"
	"autogov1/v2/core/artifact/materials"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/execution/dispatch"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/workflow/engine"
)

// handleAIPublish 先校验全部资源，再以同一队列预约运行；预览不创建运行或连接模型。
func handleAIPublish(w http.ResponseWriter, r *http.Request, req campaign.Request) {
	actor := identityOf(r.Context())
	if len(req.MaterialIDs) == 0 || len(req.DeviceIDs) == 0 || len(req.MaterialIDs) > 100 || len(req.DeviceIDs) > 100 || len(req.MaterialIDs)*len(req.DeviceIDs) > 100 {
		http.Error(w, "请提供设备和素材，单批最多100个执行项", http.StatusBadRequest)
		return
	}
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if len(key) > 96 {
		http.Error(w, "幂等键过长", 400)
		return
	}
	matLib, err := materials.ForTenantContext(r.Context(), actor.TenantID)
	if err != nil {
		http.Error(w, "素材库不可用", 503)
		return
	}
	flowLib, err := flows.ForTenant(actor.TenantID)
	if err != nil {
		http.Error(w, "流程库不可用", 503)
		return
	}
	type prepared struct {
		device   string
		material *materials.Material
		platform string
		flow     *flows.Flow
	}
	var preparedJobs []prepared
	var preview []dispatch.Job
	for _, mid := range req.MaterialIDs {
		mat, err := matLib.Get(mid)
		if err != nil {
			http.Error(w, "素材不存在或无权访问", 404)
			return
		}
		platform := req.Platform
		if platform == "" && len(mat.Platforms) > 0 {
			platform = mat.Platforms[0]
		}
		// 当前学习目标和编译器仅实现小红书，不将其他平台默默发送给小红书。
		if platform != "小红书" && platform != "xiaohongshu" && platform != "xhs" {
			http.Error(w, "当前AI发布学习仅支持小红书", 400)
			return
		}
		flow, lookupErr := flowLib.FindByIntent(platform, req.Intent)
		if lookupErr != nil && !errors.Is(lookupErr, flows.ErrFlowNotFound) {
			http.Error(w, "流程查询失败，未开始学习", 503)
			return
		}
		if flow == nil && !actor.Can(perm.FlowEdit) {
			http.Error(w, "尚无已验证流程，需要有流程编辑权限的成员执行学习", 403)
			return
		}
		for _, device := range req.DeviceIDs {
			preparedJobs = append(preparedJobs, prepared{device, mat, platform, flow})
			preview = append(preview, dispatch.Job{DeviceID: device, MaterialID: mid, Title: mat.Title})
		}
	}
	if req.Preview {
		_ = json.NewEncoder(w).Encode(map[string]any{"mode": "ai", "preview": true, "jobs": preview})
		return
	}
	cfg, err := brain.PickConfig(actor.TenantID, "")
	if err != nil {
		http.Error(w, "当前租户没有可用的模型配置", 400)
		return
	}
	token := credOf(r)
	base := "http://" + r.Host
	if r.Header.Get("X-Forwarded-Proto") == "https" {
		base = "https://" + r.Host
	}
	work := make([]dispatch.WorkJob, 0, len(preparedJobs))
	for _, item := range preparedJobs {
		job := item
		snapshot, snapshotErr := execution.NewSnapshot("ai-publish", map[string]any{"flow": job.flow, "platform": job.platform, "intent": req.Intent, "model": cfg.Model, "modelId": cfg.ModelID, "baseUrl": cfg.BaseURL, "maxSteps": 45}, job.material, map[string]string{"actorId": actor.UserID})
		if snapshotErr != nil {
			http.Error(w, "运行快照创建失败", 400)
			return
		}
		work = append(work, dispatch.WorkJob{Snapshot: snapshot, DeviceID: job.device, MaterialID: job.material.ID, Title: job.material.Title, Steps: 3,
			Run: func(ctx context.Context, gate flows.Gate) (execution.Outcome, error) {
				return aiPublishOne(ctx, actor, job.device, job.material, job.flow, job.platform, req.Intent, base, token, cfg, gate)
			}})
	}
	payload, _ := json.Marshal(req)
	digest := sha256.Sum256(payload)
	batch, err := dispatchQ.SubmitWorkForKey(actor, hub.DeviceScopeResolver, "AI发布学习", work, key, hex.EncodeToString(digest[:]))
	if err != nil {
		log.Printf("AI任务预约失败: %v", err)
		if errors.Is(err, dispatch.ErrOverloaded) {
			w.Header().Set("Retry-After", "3")
			http.Error(w, "任务队列已满，请稍后重试", http.StatusTooManyRequests)
			return
		}
		if errors.Is(err, execution.ErrMaterialBusy) {
			http.Error(w, "同一素材和设备已有未结束任务，请先核对原任务", 409)
			return
		} else if errors.Is(err, execution.ErrConflict) {
			http.Error(w, "幂等键已用于其他请求", http.StatusConflict)
			return
		}
		http.Error(w, "任务提交未完成，请查询运行记录后再重试", 503)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "mode": "ai", "jobCount": len(work), "batchId": batch.ID})
}

// aiPublishOne 只运行到发布准备页。三个进度阶段为素材准备、导航、保存学习结果。
func aiPublishOne(parent context.Context, actor perm.Identity, device string, mat *materials.Material, flow *flows.Flow, platform, intent, base, token string, cfg brain.Config, gate flows.Gate) (outcome execution.Outcome, err error) {
	outcome = execution.Outcome{StopReason: "setup_failed", SuccessBy: "none"}
	ctx, cancel := context.WithTimeout(parent, 8*time.Minute)
	defer cancel()
	runCtx := ctx
	if err = gate(0, 3); err != nil {
		return outcome, err
	}
	// 下载与确定性回放保留同一控制权，人工接管会取消等待及后续动作。
	var release func()
	if h.Controls != nil {
		ctx, release, err = h.Controls.Acquire(ctx, device, actor.TenantID, "ai-publish:"+mat.ID, "flow")
		if err != nil {
			return outcome, err
		}
		defer func() {
			if release != nil {
				release()
			}
		}()
	}
	if err = aiDownloadImages(ctx, device, mat.Images, base, token); err != nil {
		return outcome, err
	}
	if err = gate(1, 3); err != nil {
		return outcome, err
	}
	params := map[string]string{"标题": mat.Title, "正文": mat.Body}
	if flow != nil {
		err = flows.RunContext(ctx, h, flow, device, params, func(_, _ int) error { return gate(1, 3) })
		if err == nil {
			err = gate(2, 3)
			outcome.StopReason = "prepared"
		}
		return outcome, err
	}
	// MCP 为每次实际写工具取得控制权；父会话在远程调用前释放，避免跨 HTTP 重入死锁。
	if release != nil && brain.LocalBridgeFactory == nil {
		release()
		release = nil
		ctx = runCtx
	}
	goal := fmt.Sprintf("把素材准备成小红书图文笔记。图片已下载到相册flowImage，共%d张。标题：%s；正文：%s。打开小红书，从flowImage按顺序选图并填写标题正文。不要点击发布，停在发布页。", len(mat.Images), mat.Title, mat.Body)
	logf := func(kind, msg string) { h.Logf(device, "info", "🧠[%s] %s", kind, msg) }
	trace, result := brain.RunOnceResult(ctx, cfg, token, device, goal, brain.RunOptions{MaxSteps: 45, Principal: actor.OperationPrincipal()}, logf)
	outcome = execution.Outcome{StopReason: string(result.Outcome), Success: result.Success, SuccessBy: result.SuccessBy}
	if result.Err != nil {
		return outcome, result.Err
	}
	if result.Outcome != brain.OutcomeFinished {
		return outcome, fmt.Errorf("学习未完成: %s", result.Outcome)
	}
	if err = gate(2, 3); err != nil {
		return outcome, err
	}
	steps := flows.Compile(trace, flows.CompileOpts{Title: mat.Title, Body: mat.Body})
	if len(steps) == 0 {
		return outcome, fmt.Errorf("学习轨迹没有可复用步骤")
	}
	fresh, e := currentPrincipal(ctx, actor.OperationPrincipal())
	if e != nil || !fresh.Can(perm.FlowEdit) {
		return outcome, fmt.Errorf("流程编辑权限已变化")
	}
	library, e := flows.ForTenant(actor.TenantID)
	if e != nil {
		return outcome, e
	}
	err = library.SaveContext(ctx, &flows.Flow{Name: platform + "·" + intent, Vars: []string{"标题", "正文"}, Steps: steps, Platform: platform, Intent: intent, Status: "draft", Source: "ai"}, "*")
	if err == nil {
		h.Logf(device, "info", "🧠 学习结果已保存为草稿，验证后才能自动复用")
	}
	return outcome, err
}
