package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/execution/dispatch"
	"autogov1/v2/core/identity/access"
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
		work = append(work, dispatch.WorkJob{DeviceID: device, Title: "内核更新 " + kernel.Version, Steps: 1, Snapshot: snapshot, Run: func(ctx context.Context, gate flows.Gate) (execution.Outcome, error) {
			outcome := execution.Outcome{StopReason: "update_unconfirmed", SuccessBy: "none"}
			if err := gate(0, 1); err != nil {
				return outcome, err
			}
			reply, err := h.CommandContext(ctx, device, &proto.Cmd{Cmd: "self_update", Val: url, Text: kernel.SHA256, Path: kernel.Version}, 150*time.Second)
			if err != nil {
				return outcome, err
			}
			if !reply.OK {
				return outcome, fmt.Errorf("设备报告内核更新失败，请检查设备日志")
			}
			outcome.StopReason = "update_acknowledged"
			outcome.SuccessBy = "agent_ack"
			if err := gate(1, 1); err != nil {
				return outcome, err
			}
			return outcome, nil
		}})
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
