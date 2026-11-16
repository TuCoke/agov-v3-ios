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
	"autogov1/v2/protocol"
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
		// 【系统身份要单独放行】自动升级由服务端发起,principal 是 system:kernel-policy,
		// 它在 users 表里不存在,走 currentPrincipal 一定 ErrDenied —— 自动升级就永远失败。
		// 这里按同一个常量换成租户内最高权限身份,后面的设备范围校验照旧执行。
		var actor perm.Identity
		if p.ActorID == kernelSystemActor {
			actor = systemIdentityFor(p.TenantID)
		} else {
			resolved, err := currentPrincipal(ctx, p)
			if err != nil {
				return outcome, operation.ErrDenied
			}
			actor = resolved
		}
		if !actor.Can(perm.DeviceAdmin) || hub.DeviceScopeResolver == nil {
			return outcome, operation.ErrDenied
		}
		tenant, group := hub.DeviceScopeResolver(input.Device)
		if tenant != p.TenantID || !actor.CanTouchDevice(tenant, group) {
			return outcome, operation.ErrDenied
		}
		if h.DevicePlatform(input.Device) == "ios" {
			outcome.StopReason = "unsupported_platform"
			return outcome, fmt.Errorf("%w: iOS 必须使用独立 SDK 发布通道，不能安装安卓内核包", operation.ErrNotExecuted)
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
			return outcome, fmt.Errorf("设备没有可核对的 V2 连接代次，请重新接入")
		}
		// 以当前连接的运行身份确认重复更新，避免给旧内核下发无意义的安装命令。
		if _, identity, _, known := h.KernelConnection(p.TenantID, input.Device); known && identity.Version == input.Version {
			if identity.Arch != input.Arch || identity.SHA256 != input.SHA256 {
				return outcome, fmt.Errorf("同版本内核的架构或摘要不同，请使用新版本号发布")
			}
			if err := gate(1, 1); err != nil {
				return outcome, err
			}
			success := true
			outcome.Success = &success
			outcome.StopReason = "kernel_already_current"
			outcome.SuccessBy = "current_session_runtime_sha256"
			h.Logf(input.Device, "info", "已是目标内核版本 %s，跳过更新（不重启）", input.Version)
			return outcome, nil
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
			// 【失败要记账】自动升级靠 device_kernel_state.fail_count 判断"这台升不动了"。
			// 不记的话,一台永远升不上的设备会被扫描无限重推,每 5 分钟一次。
			if !verified {
				saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
				defer cancel()
				if err := db.FinishKernelUpdate(saveCtx, p.TenantID, run.RunID, "unknown", ""); err != nil {
					log.Printf("升级未确认状态保存失败，运行 %s 需要核对", run.RunID)
				}
				if p.ActorID == kernelSystemActor {
					if state, count, err := db.BumpKernelFailure(saveCtx, input.Device); err == nil {
						log.Printf("[内核策略] %s 自动升级失败 %d 次(状态 %s)", input.Device, count, state)
					}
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
		var skipped struct {
			Skipped bool `json:"skipped"`
		}
		_ = json.Unmarshal(reply.Data, &skipped)
		var session string
		if skipped.Skipped {
			var known bool
			var identity protocol.KernelIdentity
			session, identity, _, known = h.KernelConnection(p.TenantID, input.Device)
			if !known || identity.Version != input.Version || identity.Arch != input.Arch || identity.SHA256 != input.SHA256 {
				return outcome, fmt.Errorf("设备跳过更新但运行身份不匹配，需核对")
			}
		} else {
			session, err = waitKernelRuntime(ctx, record)
		}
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
		if skipped.Skipped {
			outcome.StopReason = "kernel_already_current"
			outcome.SuccessBy = "current_session_runtime_sha256"
			h.Logf(input.Device, "info", "已是目标内核版本 %s，跳过更新（不重启）", input.Version)
		}
		if err := gate(1, 1); err != nil {
			return outcome, err
		}
		return outcome, nil
	})
}
