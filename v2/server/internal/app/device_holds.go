package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/core/devices"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
)

func installDeviceHolds() {
	h.Controls.BeforeAcquire = func(ctx context.Context, tenant, device string) error {
		if tenant == "" {
			return devices.ErrDeviceHeld
		}
		guardCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		if err := beforeSharedControl(guardCtx, tenant, device); err != nil {
			return err
		}
		return db.CheckDeviceHold(guardCtx, device)
	}
	h.BeginDeviceWrite = func(ctx context.Context, device, command string) (devices.WriteReservation, error) {
		controlled, err := attachSharedControl(ctx, device)
		if err != nil {
			return devices.WriteReservation{}, err
		}
		ctx = controlled
		actor := auditIdentity(ctx)
		if hub.DeviceScopeResolver == nil {
			return devices.WriteReservation{}, devices.ErrDeviceHeld
		}
		tenant, _ := hub.DeviceScopeResolver(device)
		if actor.TenantID != "" && actor.TenantID != tenant {
			return devices.WriteReservation{}, devices.ErrDeviceHeld
		}
		runID := ""
		if run, ok := execution.RunFromContext(ctx); ok && run.TenantID == tenant {
			runID = run.RunID
		}
		operationID := ""
		if record, ok := operation.RecordFromContext(ctx); ok && record.TenantID == tenant {
			operationID = record.ID
		}
		// 【写入预约不被业务取消打断】登记"这台设备现在有一次写"是落事实,不是可取消的
		// 业务动作。实测故障:调用方的 ctx 在调用期间被取消,预约没写成、命令也没发出,
		// 而外层只看到一个 context canceled —— 阶段和原因全丢了。
		// 取消只决定"还要不要发命令",由发送阶段另外检查。
		beginCtx, beginCancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		hold, err := db.BeginDeviceCommand(beginCtx, tenant, device, command, runID, operationID)
		beginCancel()
		if err != nil {
			return devices.WriteReservation{}, err
		}
		// 【可自纠正命令：不落 unknown、不锁设备】
		//
		// 命令级写预约的意义是：一条写命令发出去、结果不确定时把设备锁住，
		// 防止下一次写和它撞车。但 watch/findtap/ocr/截图 这类命令的"结果"
		// 下一轮重新看屏幕就知道（自纠正），锁设备只会把下一次也挡掉。
		// 真机踩过：抢福袋控制台每点一次"停止"就锁一次设备，日志刷
		// "设备有未核对的执行结果，已阻止自动执行"。
		sc := selfCorrectingCommand(command)
		// 【AI 执行期间也不锁设备】
		//
		// 模型的每一步都是"做一下 → 重新看屏幕"，下一步的观察天然会纠正上一步的未知：
		// 点错了它看得见，输入错了它也看得见。可一旦这一步回执是 unknown，按通用规则
		// 就要把整台设备锁起来等人核对 —— 而 AI 任务往往是无人值守跑几十次，
		// 于是"一次网络抖动 → 设备永久隔离 → 后面所有任务全失败"。
		// 真机踩过：17:24 一次 AI 执行被中断，紧接着 17:25 的控制台操作全部报
		// execution_resource_unavailable，只能人工核对那一条 open_app 才能解。
		// 这里用运行上下文判定：AI 运行（core/ai/createRun 生成的 id 以 "ai" 开头）
		// 按自纠正处理，不落 unknown、不锁设备。
		if !sc {
			if run, ok := execution.RunFromContext(ctx); ok && strings.HasPrefix(run.RunID, "ai") {
				sc = true
			}
		}
		return devices.WriteReservation{Fence: hold.Version, Finish: func(unknown bool) error {
			if unknown && !sc {
				h.Controls.Block(device)
			}
			writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
			defer cancel()
			if sc {
				unknown = false // 按"已完成"登记：这类命令没有需要人工核对的副作用
			}
			err := db.FinishDeviceCommand(writeCtx, hold, unknown)
			if err != nil && !sc {
				h.Controls.Block(device)
			}
			return err
		}}, nil
	}
	h.RecordUncertain = func(ctx context.Context, device string) error {
		if hub.DeviceScopeResolver == nil {
			return devices.ErrDeviceHeld
		}
		tenant, _ := hub.DeviceScopeResolver(device)
		identity := auditIdentity(ctx)
		if identity.TenantID != "" && identity.TenantID != tenant {
			return devices.ErrDeviceHeld
		}
		operationID, runID := "", ""
		if record, ok := operation.RecordFromContext(ctx); ok && record.TenantID == tenant {
			operationID = record.ID
		}
		if run, ok := execution.RunFromContext(ctx); ok && run.TenantID == tenant {
			runID = run.RunID
		}
		writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		actor := auditActor(identity)
		if actor == "" {
			actor = "tenant:" + tenant
		}
		return db.MarkDeviceUncertain(writeCtx, tenant, device, runID, operationID, actor)
	}
}

// handleDeviceHold 只按明确设备查询，避免泄露已转租设备的历史隔离详情。
func handleDeviceHold(w http.ResponseWriter, r *http.Request) {
	actor := identityOf(r.Context())
	if !actor.Can(perm.DeviceAdmin) || actor.TenantID == "" {
		http.Error(w, "无权管理设备隔离", 403)
		return
	}
	var request struct {
		DeviceID      string `json:"deviceId"`
		Version       int64  `json:"version"`
		MemoryVersion uint64 `json:"memoryVersion"`
		Confirmed     bool   `json:"confirmed"`
	}
	switch r.Method {
	case http.MethodGet:
		request.DeviceID = r.URL.Query().Get("deviceId")
	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if decoder.Decode(&request) != nil || !request.Confirmed {
			http.Error(w, "需要明确确认现场已核对", 400)
			return
		}
	default:
		http.Error(w, "请求方法不支持", 405)
		return
	}
	if hub.DeviceScopeResolver == nil || request.DeviceID == "" {
		http.Error(w, "设备不存在或无权访问", 404)
		return
	}
	tenant, group := hub.DeviceScopeResolver(request.DeviceID)
	if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
		http.Error(w, "设备不存在或无权访问", 404)
		return
	}
	memoryVersion := h.Controls.BlockVersion(request.DeviceID)
	hold, err := db.DeviceHold(r.Context(), request.DeviceID)
	missing := errors.Is(err, sql.ErrNoRows)
	if missing && memoryVersion > 0 {
		hold = devices.Hold{DeviceID: request.DeviceID, TenantID: tenant, State: "released", Command: "unpersisted_result"}
		err = nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "设备没有隔离记录", 404)
		return
	}
	if err != nil {
		http.Error(w, "隔离记录读取失败", 503)
		return
	}
	if hold.TenantID != tenant {
		http.Error(w, "隔离属于历史租户，需原归属清理后再移交", 409)
		return
	}
	if r.Method == http.MethodPost {
		if request.Version != hold.Version {
			http.Error(w, "持久隔离版本已变化，请刷新后重新核对", 409)
			return
		}
		if memoryVersion != request.MemoryVersion {
			http.Error(w, "内存隔离已变化，请刷新后重新核对", 409)
			return
		}
		if hold.OperationID != "" {
			record, err := db.GetOperation(r.Context(), tenant, hold.OperationID)
			if err != nil || (record.State != operation.Succeeded && record.State != operation.Failed) {
				http.Error(w, "请先核对关联 Operation，再解除设备隔离", 409)
				return
			}
		}
		memoryOnly := memoryVersion > 0 && (missing || hold.State == "released")
		if err := db.ResolveDeviceHold(r.Context(), tenant, request.DeviceID, auditActor(actor), request.Version, memoryOnly); err != nil {
			http.Error(w, "隔离版本已变化或命令仍在执行，请重新核对", 409)
			return
		}
		if !h.Controls.ClearBlockVersion(request.DeviceID, memoryVersion) {
			http.Error(w, "出现新的隔离事实，请刷新后重新核对", 409)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	memoryOnly := memoryVersion > 0 && hold.State == "released"
	if memoryOnly {
		hold.State = "unknown"
	}
	_ = json.NewEncoder(w).Encode(struct {
		devices.Hold
		MemoryVersion uint64 `json:"memoryVersion"`
		MemoryOnly    bool   `json:"memoryOnly"`
	}{hold, memoryVersion, memoryOnly})
}

// selfCorrectingCommand 判断一条设备命令是否"结果可自纠正"。
//
// 共同点：副作用最多是"点了一下 / 看了一帧"，调用方下一轮会重新观测屏幕；
// 因此结果未知时不值得锁设备（锁了反而让下一轮也发不出去）。
// 有一次性副作用的写命令（点击/输入/安装/删文件/内核更新…）不在此列。
//
// 【和 device_operations.go 里 OnUncertain 的白名单必须一致】两条路径都会锁设备：
// 这里是"命令级写预约"（MCP/WS 直接下发），那里是"操作服务"（能力调用）。
func selfCorrectingCommand(cmd string) bool {
	// 【一定先剥前缀】两条锁设备路径传进来的名字不一样：
	//   · 命令级写预约传裸命令名   "watch"
	//   · 操作服务传能力名         "device.watch"   ← 漏了这一步就会"白名单写了却不生效"
	//     （真机踩过：日志里锁的命令是 unconfirmed_result，实际来源是 device.watch）
	cmd = strings.TrimPrefix(cmd, "device.")
	switch cmd {
	// 打开应用只改变可重新观测的前台状态；会话仍串行持有设备，失败不重放。
	// 即使启动回执未知，也不能因此永久隔离后续会话；下一任务先重新观测现场。
	case "open_app", "watch", "findtap", "find_text", "screenshot", "snap", "ocr", "ui_dump":
		return true
	}
	return false
}
