package app

// 启动时自动收掉"租约丢失"型隔离。
//
// 【问题】
// 服务重启（发版、systemd 重启、OOM）会打断在途的 AI / 流程运行。执行器发现
// 自己的设备租约没了，会把设备记成 unknown 隔离（command=control_lease_lost）。
// 这条隔离本身没错 —— 它表达"我们不知道那次运行最后做了什么"。
//
// 但它有两个后果，对无人值守是致命的：
//   ① 之后**所有**写命令都被挡（"设备有未核对的执行结果，已阻止自动执行"）；
//   ② 解除它需要人工先核对一条 Operation，而那条 Operation 往往已经不存在了
//      （重启后状态是 interrupted），于是接口回 409，人也被卡住。
// 实测：一次部署之后，设备整整挡了十几分钟，期间所有任务全失败。
//
// 【为什么可以自动收】
// control_lease_lost 表示"命令根本没下发过"——它是租约事件，不是设备动作。
// 设备侧没有任何副作用需要核对，因此自动标记为已核对（released）是安全的。
// 其它类型的隔离（真正发过命令、结果未知）仍然必须人工确认，这一条不能放宽。

import (
	"context"
	"log"
	"time"

	"autogov1/v2/core/identity/access"
)

const leaseLostCommand = "control_lease_lost"

func releaseLeaseLostHolds(ctx context.Context) {
	holds, err := db.UnresolvedHolds(ctx)
	if err != nil {
		log.Printf("[恢复] 读取未核对隔离失败: %v", err)
		return
	}
	for _, hold := range holds {
		if hold.Command != leaseLostCommand {
			continue
		}
		releaseCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		actor := "system:startup-recovery"
		err := db.ResolveDeviceHold(releaseCtx, hold.TenantID, hold.DeviceID, actor, hold.Version, false)
		cancel()
		if err != nil {
			log.Printf("[恢复] %s 的租约丢失隔离未能自动解除: %v（需人工核对）", hold.DeviceID, err)
			continue
		}
		h.Controls.ClearBlockVersion(hold.DeviceID, 0)
		_ = appendInteraction(ctx, deviceOperationEvent("startup_recovery", hold.DeviceID, "released"))
		log.Printf("[恢复] %s 的租约丢失隔离已自动解除（重启打断了在途运行，设备侧无副作用）", hold.DeviceID)
	}
}

var _ = perm.DeviceAdmin
