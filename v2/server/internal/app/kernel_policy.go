package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	hub "autogov1/v2/adapters/agentws"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/protocol"
	kernel "autogov1/v2/server/internal/release"
)

// 内核自动升级:全局目标版本 + 设备状态比对 + 空闲时自动入队。
//
// 【为什么不是"客户端轮询"】
// 设备只在收到 self_update 时才动,它不会自己去查版本。要让"旧内核自动消失",
// 需要的其实不是设备轮询,而是服务端知道【目标是什么版本】—— 设备注册帧里本来就带
// 内核身份(version/sha256/arch),服务端一比对就知道谁旧了。所以这里:
//   1. 存一份全局目标版本(表 kernel_policy)
//   2. 设备每次上线(含重连)比对一次,状态落库(device_kernel_state)
//   3. 后台扫描:在线 + 旧 + 没在跑任务 + 没被隔离 → 自动走现有的推送链路
// 推送链路本身(栅栏、短期下载凭证、verified 核对、结果未知隔离)一行没改。

// kernelSystemActor 自动升级在审计/执行记录里显示的身份。
const kernelSystemActor = "system:kernel-policy"

// systemIdentityFor 构造自动升级用的"系统身份"。
//
// 【为什么要有它】enqueueKernelUpdate 需要一个 perm.Identity 做租户校验和审计;
// 自动升级没有人点按钮,就用这个固定身份。Role/Scope 取租户内最高权限,
// 实际能做什么仍然受设备范围校验约束。
func systemIdentityFor(tenant string) perm.Identity {
	return perm.Identity{
		TenantID: tenant,
		UserID:   kernelSystemActor,
		Username: "内核自动升级",
		Role:     perm.RoleOwner,
		Scope:    perm.ScopeAll,
	}
}

// kernelPolicySweepInterval 兜底扫描周期。设备上线时有即时比对,这个只是
// "设备一直在线、中途才空闲下来"时的补漏,所以没必要太密。
const kernelPolicySweepInterval = 5 * time.Minute

// publicBaseURL 自动升级拼下载地址用的公网基址。
//
// 【为什么不能像手工推送那样用请求头】自动升级没有 HTTP 请求,拿不到 r.Host。
// 没配就明确跳过自动升级并打一行日志 —— 用 127.0.0.1 拼一个设备连不上的地址,
// 比不升级更糟(设备会卡在下载失败,还占一次失败次数)。
func publicBaseURL() string {
	return strings.TrimRight(strings.TrimSpace(os.Getenv("AUTOGO_V2_PUBLIC_URL")), "/")
}

// noteDeviceKernel 设备上线时比对它的内核版本并落库。
func noteDeviceKernel(d *hub.Device) {
	if d == nil || d.Platform == "ios" || d.Kernel == nil || d.AuthTenant == "" || d.ID == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	policy, err := db.KernelPolicy(ctx)
	if err != nil {
		log.Printf("[内核策略] 读取目标版本失败: %v", err)
		return
	}
	arch := kernelArchFor(d)
	state := execution.KernelUpgradeState{
		TenantID: d.AuthTenant, DeviceID: d.ID, Arch: arch,
		Version: d.Kernel.Version, SHA256: d.Kernel.SHA256,
		State: execution.KernelStateUnknown, UpdatedAt: time.Now().UnixMilli(),
	}
	desired, configured := policy[arch]
	switch {
	case arch == "" || !configured:
		// 没配目标版本(或推断不出架构):只记录现状,不参与自动升级。
	case kernelOutdated(d.Kernel.Version, desired):
		state.State = execution.KernelStateOutdated
	case !kernelVersionEqual(d.Kernel.Version, desired):
		// 设备比目标新(或版本格式不可比):不降级,按"不需要动"处理。
		state.State = execution.KernelStateUpToDate
	default:
		state.State = execution.KernelStateUpToDate
	}
	// 【别把 blocked 冲掉】设备重连会走到这里;如果它已经被判过"升不动了",
	// 保留 blocked,否则自动升级会无限重试同一台坏设备。
	if prev, ok, err := db.DeviceKernelState(ctx, d.ID); err == nil && ok &&
		prev.State == execution.KernelStateBlocked && state.State == execution.KernelStateOutdated {
		state.State = execution.KernelStateBlocked
		state.FailCount = prev.FailCount
	}
	if err := db.RecordDeviceKernel(ctx, state); err != nil {
		log.Printf("[内核策略] 记录 %s 内核状态失败: %v", d.ID, err)
		return
	}
	if state.State == execution.KernelStateOutdated {
		log.Printf("[内核策略] %s 内核 %s → 目标 %s(%s),待升级", d.ID, d.Kernel.Version, desired, arch)
	}
}

// kernelOutdated 判断"设备该不该升":只有【目标比设备新】才算。
//
// 【为什么必须挡降级】策略改小一点(或设备已被手工推到更新版),不知道关系就会把
// 设备刷回旧内核 —— 那是最典型的"自动升级把人坑了"。比较用协议里既有的版本规则
// (时间版本按时间、语义版本按 semver),解析失败一律视为"不升",保守处理。
func kernelOutdated(current, desired string) bool {
	cmp, err := protocol.CompareKernelVersions(current, desired)
	if err != nil {
		return false
	}
	return cmp < 0
}

// kernelArchFor 决定这台设备按哪个架构比对。
//
// 设备上报了 arch 就用它;老内核没这个字段时,只有【策略里恰好配了一种架构】才敢推断
// (当前真机全是 arm64)。配了多种又不知道设备架构 → 返回空,不参与自动升级,
// 免得把 arm64 的包装到 amd64 设备上。
func kernelArchFor(d *hub.Device) string {
	if d == nil || d.Platform == "ios" {
		return ""
	} // iOS 的 arm64 不能套用安卓内核包。
	// 【只用设备上报的 arch,不猜】这一批设备里就有 arm64 真机和 amd64 模拟器;
	// 靠"策略里只配了一种架构就按它算"会把 arm64 的包装到 amd64 设备上,直接装坏。
	// 老内核(没上报 arch)因此不参与自动升级 —— 人工推一次带 arch 的新内核后,
	// 它自己就会进入自动升级轨道。这条边界宁可保守。
	if d.Kernel != nil && d.Kernel.Arch != "" {
		return d.Kernel.Arch
	}
	return ""
}

// startKernelPolicySweeper 定时兜底扫描(设备上线时已有即时比对)。
func startKernelPolicySweeper(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(kernelPolicySweepInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				// 先按设备实际在跑什么刷一遍:策略是后配的、或设备长期在线没重连,
				// 光靠上线那一刻的比对会一直停在 unknown。
				refreshLiveKernelStates(ctx)
				autoUpgradeOutdated(ctx)
			}
		}
	}()
	return done
}

// refreshLiveKernelStates 用 hub 里现存的连接身份刷新状态,覆盖"策略后配/长期在线不重连"。
func refreshLiveKernelStates(ctx context.Context) {
	states, err := db.AllDeviceKernelStates(ctx)
	if err != nil {
		log.Printf("[内核策略] 读取内核状态失败: %v", err)
		return
	}
	policy, err := db.KernelPolicy(ctx)
	if err != nil {
		return
	}
	for _, st := range states {
		if ctx.Err() != nil {
			return
		}
		_, identity, _, ok := h.KernelConnection(st.TenantID, st.DeviceID)
		if !ok || identity.Version == "" {
			continue // 离线:保留原状态
		}
		arch := identity.Arch
		next := execution.KernelUpgradeState{
			TenantID: st.TenantID, DeviceID: st.DeviceID, Arch: arch,
			Version: identity.Version, SHA256: identity.SHA256,
			State: execution.KernelStateUnknown, UpdatedAt: time.Now().UnixMilli(),
		}
		if desired, configured := policy[arch]; arch != "" && configured {
			switch {
			case identity.Version == desired:
				next.State = execution.KernelStateUpToDate
			case kernelOutdated(identity.Version, desired):
				next.State = execution.KernelStateOutdated
			default:
				// 设备比目标新:不降级。
				next.State = execution.KernelStateUpToDate
			}
		}
		// blocked 是人工边界:只有版本变了才允许回到常规状态。
		if st.State == execution.KernelStateBlocked && st.Version == identity.Version {
			next.State = execution.KernelStateBlocked
			next.FailCount = st.FailCount
		}
		if next.State == st.State && next.Version == st.Version && next.Arch == st.Arch {
			continue
		}
		if err := db.RecordDeviceKernel(ctx, next); err != nil {
			log.Printf("[内核策略] 刷新 %s 状态失败: %v", st.DeviceID, err)
		}
	}
}

// autoUpgradeOutdated 把"旧内核 + 在线 + 空闲 + 未隔离"的设备自动排队升级。
func autoUpgradeOutdated(ctx context.Context) {
	base := publicBaseURL()
	devices, err := db.OutdatedKernelDevices(ctx, execution.KernelStateOutdated)
	if err != nil {
		log.Printf("[内核策略] 查询待升级设备失败: %v", err)
		return
	}
	for _, st := range devices {
		if ctx.Err() != nil {
			return
		}
		if base == "" {
			// 没配公网基址:一条日志说清楚,不要每台刷一遍。
			log.Printf("[内核策略] 跳过自动升级:未配置 AUTOGO_V2_PUBLIC_URL(设备拿不到下载地址)")
			return
		}
		pkg, ok := kernel.Latest(st.Arch)
		if !ok || pkg.Version != kernelDesiredVersion(ctx, st.Arch) {
			continue
		}
		if !deviceUpgradable(ctx, st) {
			continue
		}
		url := base + "/api/kernels/file/" + pkgVersionFile(pkg)
		actor := systemIdentityFor(st.TenantID)
		batch, err := enqueueKernelUpdate(actor, []string{st.DeviceID}, pkg, url, kernelAutoKey(st, pkg))
		if err != nil {
			log.Printf("[内核策略] %s 自动升级入队失败: %v", st.DeviceID, err)
			continue
		}
		log.Printf("[内核策略] %s 自动升级已入队: %s → %s(批次 %s)", st.DeviceID, st.Version, pkg.Version, batch.ID)
	}
}

// deviceUpgradable 自动升级的前置条件:在线 + 没在跑任务 + 没被隔离。
func deviceUpgradable(ctx context.Context, st execution.KernelUpgradeState) bool {
	if _, _, _, online := h.KernelConnection(st.TenantID, st.DeviceID); !online {
		return false
	}
	busy, err := db.DeviceBusy(ctx, st.TenantID, st.DeviceID)
	if err != nil {
		log.Printf("[内核策略] 查询 %s 任务状态失败: %v", st.DeviceID, err)
		return false
	}
	if busy {
		// 【不打断任务】升级要重启内核,正在跑任务时重启等于把任务撕掉。
		return false
	}
	// 被隔离(未知隔离/未核对)的设备不许自动升级:升级会重启内核,
	// 在状态不明的时候再动它,只会让现场更乱。
	if err := db.CheckDeviceHold(ctx, st.DeviceID); err != nil {
		return false
	}
	return true
}

func kernelDesiredVersion(ctx context.Context, arch string) string {
	policy, err := db.KernelPolicy(ctx)
	if err != nil {
		return ""
	}
	return policy[arch]
}

func pkgVersionFile(pkg kernel.Info) string {
	return fmt.Sprintf("kernel-%s-%s.bin", pkg.Version, pkg.Arch)
}

// kernelAutoKey 幂等键:同一设备 + 同一目标版本,在一个冷却窗口内只排一次。
//
// 【为什么键里必须有时间窗】只按设备+版本做键,第一次失败后队列会认为"这批已经存在",
// 直接把失败批次还回来 —— 自动升级看起来触发了,其实一次都没重跑(实测)。
// 用 30 分钟窗口:失败后半小时内不重复打扰设备,过了窗口才真正重试;
// 配合失败计数(3 次转 blocked),不会无限重试。
func kernelAutoKey(st execution.KernelUpgradeState, pkg kernel.Info) string {
	window := time.Now().Unix() / int64(kernelAutoRetryCooldown/time.Second)
	return fmt.Sprintf("auto-kernel-%s-%s-%d-%d", st.DeviceID, pkg.Version, st.FailCount, window)
}

// kernelAutoRetryCooldown 自动升级的重试冷却窗口。
const kernelAutoRetryCooldown = 30 * time.Minute

// ---------- HTTP 接口 ----------

// handleKernelPolicy 读写全局目标版本。
//
//	GET  /api/kernels/policy  → {"policy":{"amd64":"20261030130000"}, "packages":[...]}
//	PUT  /api/kernels/policy  {"arch":"amd64","version":"20261030130000"}   // version 留空=取消
func handleKernelPolicy(w http.ResponseWriter, r *http.Request) {
	actor := identityOf(r.Context())
	if !actor.Can(perm.DeviceAdmin) || actor.TenantID == "" {
		http.Error(w, "无权设置内核目标版本", 403)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	switch r.Method {
	case http.MethodGet:
		policy, err := db.KernelPolicy(ctx)
		if err != nil {
			http.Error(w, "读取内核策略失败", 503)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"policy": policy})
	case http.MethodPut:
		r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
		var req struct {
			Arch    string `json:"arch"`
			Version string `json:"version"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "请求解析失败: "+err.Error(), 400)
			return
		}
		req.Arch = strings.TrimSpace(req.Arch)
		req.Version = strings.TrimSpace(req.Version)
		if req.Arch == "" {
			http.Error(w, "缺少架构", 400)
			return
		}
		if req.Version == "" {
			if err := db.ClearKernelPolicy(ctx, req.Arch); err != nil {
				http.Error(w, "清除内核策略失败", 503)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"arch": req.Arch, "version": "", "status": "cleared"})
			return
		}
		// 【只允许设在真实存在的包上】目标版本错了会让所有设备反复下载失败。
		if _, ok := kernel.Get(req.Version, req.Arch); !ok {
			http.Error(w, "没有这个版本/架构的内核包", 404)
			return
		}
		if err := db.SetKernelPolicy(ctx, req.Arch, req.Version, actor.UserID); err != nil {
			http.Error(w, "保存内核策略失败", 503)
			return
		}
		db.Audit(ctx, actor, "kernel:policy", req.Arch, req.Version, clientIP(r))
		log.Printf("[内核策略] 目标版本 %s = %s(操作者 %s)", req.Arch, req.Version, actor.Username)
		_ = json.NewEncoder(w).Encode(map[string]any{"arch": req.Arch, "version": req.Version, "status": "saved"})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleKernelDevices 返回每台设备的内核版本与状态(全局视图,不分租户判断)。
func handleKernelDevices(w http.ResponseWriter, r *http.Request) {
	actor := identityOf(r.Context())
	if !actor.Can(perm.DeviceView) || actor.TenantID == "" {
		http.Error(w, "无权查看内核状态", 403)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	states, err := db.DeviceKernelStates(ctx, actor.TenantID)
	if err != nil {
		http.Error(w, "读取设备内核状态失败", 503)
		return
	}
	policy, _ := db.KernelPolicy(ctx)
	counts := map[string]int{}
	for _, st := range states {
		counts[st.State]++
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"policy": policy, "devices": states, "counts": counts,
	})
}

// kernelVersionEqual 判断两个版本是否等价(时间版本补零、语义版本按规则)。
func kernelVersionEqual(a, b string) bool {
	cmp, err := protocol.CompareKernelVersions(a, b)
	return err == nil && cmp == 0
}

// handleKernelTarget 给【设备侧】用的最小接口:某架构的目标版本。
//
//	GET /api/kernels/target?arch=amd64  →  {"version":"20261030170000"}
//
// 【为什么不让 App 自己解析 /api/kernels 或 /api/kernels/policy】
// 那两条一个是数组、一个是嵌套对象,还要求 device:admin;而 App 只想知道"该是哪一版"。
// 这个接口只回一个字段、只要设备级读权限,App 侧解析逻辑因此可以短到不会出错。
// 目标版本没配时退回"该架构最新的包",这样没开自动升级的环境也能显示"最新版"。
func handleKernelTarget(w http.ResponseWriter, r *http.Request) {
	actor := identityOf(r.Context())
	if !actor.Can(perm.DeviceView) || actor.TenantID == "" {
		http.Error(w, "无权查询内核版本", 403)
		return
	}
	arch := strings.TrimSpace(r.URL.Query().Get("arch"))
	if arch == "" {
		arch = "arm64"
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	version := ""
	if policy, err := db.KernelPolicy(ctx); err == nil {
		version = policy[arch]
	}
	source := "policy"
	if version == "" {
		if latest, ok := kernel.Latest(arch); ok {
			version, source = latest.Version, "package"
		}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{"version": version, "arch": arch, "source": source})
}
