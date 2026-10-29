package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/execution/dispatch"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/workflow/engine"
	"autogov1/v2/protocol/compat"
	"autogov1/v2/server/internal/release"
)

// enqueueKernelUpdate 避免在 HTTP 连接内顺序等待上百台设备下载，复用任务容量、取消与审计。
func enqueueKernelUpdate(actor perm.Identity, devices []string, kernel kernel.Info, url, key string) (*dispatch.Batch, error) {
	work := make([]dispatch.WorkJob, 0, len(devices))
	for _, device := range devices {
		snapshot, err := execution.NewSnapshot("kernel_update", map[string]string{"version": kernel.Version, "arch": kernel.Arch, "sha256": kernel.SHA256}, map[string]string{"url": url}, nil)
		if err != nil {
			return nil, err
		}
		input, err := json.Marshal(kernelWorkInput{Device: device, Version: kernel.Version, Arch: kernel.Arch, SHA256: kernel.SHA256, URL: url})
		if err != nil {
			return nil, err
		}
		work = append(work, dispatch.WorkJob{DeviceID: device, Title: "内核更新 " + kernel.Version, Steps: 1, Snapshot: snapshot, Recovery: &dispatch.RecoverableWork{Type: "kernel.update", Version: "1", Input: input}})
	}
	body, err := json.Marshal(struct {
		Devices                                 []string
		Version, SHA256, URL, Actor, Credential string
	}{devices, kernel.Version, kernel.SHA256, url, actor.UserID, actor.CredentialID})
	if err != nil {
		return nil, err
	}
	digest := sha256.Sum256(body)
	return dispatchQ.SubmitWorkForKey(actor, hub.DeviceScopeResolver, "内核更新 "+kernel.Version, work, key, hex.EncodeToString(digest[:]))
}

// kernelWorkInput 固定制品版本与摘要，恢复时不得换成“最新版本”。
type kernelWorkInput struct {
	Device  string `json:"device"`
	Version string `json:"version"`
	Arch    string `json:"arch"`
	SHA256  string `json:"sha256"`
	URL     string `json:"url"`
}

func registerKernelWork() error {
	return dispatchQ.RegisterWork("kernel.update", "1", func(ctx context.Context, p operation.Principal, raw json.RawMessage, gate flows.Gate) (execution.Outcome, error) {
		outcome := execution.Outcome{StopReason: "update_unconfirmed", SuccessBy: "none"}
		var input kernelWorkInput
		if json.Unmarshal(raw, &input) != nil || input.Device == "" || input.URL == "" {
			return outcome, fmt.Errorf("内核更新信封无效")
		}
		actor, err := currentPrincipal(ctx, p)
		if err != nil || !actor.Can(perm.DeviceAdmin) || hub.DeviceScopeResolver == nil {
			return outcome, operation.ErrDenied
		}
		tenant, group := hub.DeviceScopeResolver(input.Device)
		if tenant != p.TenantID || !actor.CanTouchDevice(tenant, group) {
			return outcome, operation.ErrDenied
		}
		artifact, exists := kernel.Get(input.Version, input.Arch)
		if !exists || artifact.SHA256 != input.SHA256 {
			return outcome, fmt.Errorf("固定内核制品不可用或摘要已变化")
		}
		if err := gate(0, 1); err != nil {
			return outcome, err
		}
		oldSession, online := h.DeviceSession(p.TenantID, input.Device)
		if !online {
			// 【旧内核没有连接代次,但它确实在线】。DeviceSession 要求 SessionID 非空,
			// 而 SessionID 是 v2 才有的握手字段 —— 拿它当升级前提,等于又一处
			// "用新版能力卡住升新版"(和写入栅栏同一类错误)。
			// 这里退一步:只要设备此刻真的连着就放行,把旧代次记成空;
			// 升级核对那边会因为"新连接代次 != 空"而正常判定为换了新内核。
			if !h.DeviceOnline(p.TenantID, input.Device) {
				return outcome, fmt.Errorf("设备没有可核对的当前连接，请重新接入")
			}
			oldSession = ""
			log.Printf("[内核] %s 仍是旧内核(未声明连接代次),按引导升级处理", input.Device)
		}
		run, ok := execution.RunFromContext(ctx)
		if !ok || run.TenantID != p.TenantID {
			return outcome, fmt.Errorf("升级缺少持久运行标识")
		}
		downloadURL, err := kernelDownloadURL(p, input)
		if err != nil {
			return outcome, err
		}
		record := execution.KernelUpdate{TenantID: p.TenantID, RunID: run.RunID, DeviceID: input.Device, OldSession: oldSession, Version: input.Version, Arch: input.Arch, SHA256: input.SHA256}
		if err := db.BeginKernelUpdate(ctx, record); err != nil {
			return outcome, err
		}
		verified := false
		defer func() {
			if !verified {
				saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
				defer cancel()
				if err := db.FinishKernelUpdate(saveCtx, p.TenantID, run.RunID, "unknown", ""); err != nil {
					log.Printf("升级未确认状态保存失败，运行 %s 需要核对", run.RunID)
				}
			}
		}()
		reply, err := h.CommandContext(ctx, input.Device, &proto.Cmd{Cmd: "self_update", Val: downloadURL, Text: input.SHA256, Path: input.Version}, 150*time.Second)
		if err != nil {
			return outcome, err
		}
		if !reply.OK {
			return outcome, fmt.Errorf("设备报告内核更新失败，请检查设备日志")
		}
		if err := db.FinishKernelUpdate(ctx, p.TenantID, run.RunID, "acknowledged", ""); err != nil {
			return outcome, err
		}
		session, err := waitKernelRuntime(ctx, record)
		if err != nil {
			return outcome, fmt.Errorf("内核重连核对未完成: %w", hub.ErrExecutionUnknown)
		}
		if err := db.FinishKernelUpdate(ctx, p.TenantID, run.RunID, "verified", session); err != nil {
			return outcome, err
		}
		verified = true
		success := true
		outcome.Success = &success
		outcome.StopReason = "kernel_runtime_verified"
		outcome.SuccessBy = "new_session_runtime_sha256"
		if err := gate(1, 1); err != nil {
			return outcome, err
		}
		return outcome, nil
	})
}
