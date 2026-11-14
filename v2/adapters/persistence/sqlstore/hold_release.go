package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"time"
)

// 本文件解决一个线上反复出现的问题：
//
//	一条写命令的回执没回来 → hold 停在 pending/unknown
//	→ 服务端按"结果未核对"拒绝该设备的后续命令
//	→ 调用方只看到 execution_resource_unavailable，且不会自愈
//
// 设计上的两条原则没有错（不确定就锁、锁了要人核对），错在缺了"收尾"：
// 【任务/会话结束时，它自己留下的锁必须释放】—— 失败、超时、被取消都算结束。
//
// 所以这里提供两个入口：
//   ReleaseHoldsForRun  任务结束时显式释放（按 run_id / operation_id 精确匹配）
//   ReapUnknownHolds    兜底回收（只回收 unknown 且已过冷却期的，避免把正在跑的任务误放）
//
// 两者都只按本任务自己留下的记录匹配，绝不碰别的任务、也不碰人工隔离。

// ReleaseHoldsForRun 释放某个任务/操作留下的设备锁，返回释放条数。
//
// runID 与 operationID 哪个非空就按哪个匹配；两个都空表示"不知道属主"，直接返回 0，
// 不做"把设备上所有锁都放掉"这种兜底 —— 那会把别的任务的隔离一起放掉。
func (d *DB) ReleaseHoldsForRun(ctx context.Context, tenant, runID, operationID, reason string) (int64, error) {
	if tenant == "" || (runID == "" && operationID == "") {
		return 0, nil
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	n, err := releaseHoldsForRunTx(ctx, tx, tenant, runID, operationID, reason)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return n, nil
}

// releaseHoldsForRunTx 是 ReleaseHoldsForRun 的事务版本，供 FinishDispatch /
// ReleaseControlLease 在"任务结束"的同一个事务里顺手收尾 —— 与结束状态同生共死，
// 不会出现"任务已结束但锁没放"的中间态。
func releaseHoldsForRunTx(ctx context.Context, tx *sql.Tx, tenant, runID, operationID, reason string) (int64, error) {
	if tenant == "" || (runID == "" && operationID == "") {
		return 0, nil
	}
	now := time.Now().UnixMilli()
	result, err := tx.ExecContext(ctx,
		`UPDATE device_execution_holds
		    SET state='released', version=version+1, updated_at=?
		  WHERE tenant_id=? AND state IN ('pending','unknown')
		    AND ((?<>'' AND run_id=?) OR (?<>'' AND operation_id=?))`,
		now, tenant, runID, runID, operationID, operationID)
	if err != nil {
		return 0, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if n > 0 && reason != "" {
		// 记一条事件，方便事后回答"这台设备的锁是谁放的"。
		// 失败不阻断：释放锁比留痕更重要。
		_, _ = tx.ExecContext(ctx,
			`INSERT INTO interaction_events(tenant_id,id,actor_id,source,action,target_kind,target_id,run_id,phase,at_ms)
			 VALUES(?,?,?,?,?,?,?,?,?,?)`,
			tenant, "ev"+rand.Text(), "system:hold-release", "system", "device.hold.release", "device",
			runID+operationID, runID, reason, now)
	}
	return n, nil
}

// ReapUnknownHolds 回收"冷却期已过"的 unknown 隔离，返回释放条数。
//
// 【为什么只回收 unknown，不碰 pending】pending 表示命令确实还在途，
// 提前放掉会让下一条命令和它撞车；unknown 是"已经不知道结果"，等冷却期
// （默认 90 秒）过去后，设备侧要么已经没事、要么早就该人工介入。
//
// 【为什么还要冷却期】避免和"任务正常收尾"抢同一行：
// 正常收尾走 ReleaseHoldsForRun，这里只兜底那些没人收的（进程崩、会话断、工具调用丢了）。
func (d *DB) ReapUnknownHolds(ctx context.Context, olderThan time.Duration) (int64, error) {
	if olderThan <= 0 {
		olderThan = 90 * time.Second
	}
	cutoff := time.Now().Add(-olderThan).UnixMilli()
	result, err := d.db.ExecContext(ctx,
		`UPDATE device_execution_holds
		    SET state='released', version=version+1, updated_at=?
		  WHERE state='unknown' AND updated_at>0 AND updated_at<=?`,
		time.Now().UnixMilli(), cutoff)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
