package store

import (
	"autogov1/v2/core/audit"
	"context"
	"testing"
	"time"
)

// 仅编写断言，本批不运行。
func TestRuntimeLogTenantPaginationAndEncryptedBinding(t *testing.T) {
	db := durableRunDB(t)
	ctx := context.Background()
	now := time.Now().UnixMilli()
	entries := []audit.RuntimeLog{
		{TenantID: "a", ID: "log-a1", DeviceID: "phone", At: now, Level: "info", Text: "敏感诊断正文"},
		{TenantID: "a", ID: "log-a2", DeviceID: "phone", At: now, Level: "warn", Text: "第二条"},
		{TenantID: "b", ID: "log-b1", DeviceID: "phone", At: now, Level: "info", Text: "租户乙"},
	}
	if err := db.AppendRuntimeLogs(ctx, entries, 24*time.Hour); err != nil {
		t.Fatal(err)
	}
	page, err := db.RuntimeLogs(ctx, "a", "phone", 0, "", 1)
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != "log-a2" || page.BeforeID == "" {
		t.Fatalf("第一页错误: %+v %v", page, err)
	}
	next, err := db.RuntimeLogs(ctx, "a", "phone", page.BeforeAt, page.BeforeID, 1)
	if err != nil || len(next.Items) != 1 || next.Items[0].ID != "log-a1" {
		t.Fatalf("游标漏项或跨租户: %+v %v", next, err)
	}
	var ciphertext []byte
	if err := db.db.QueryRowContext(ctx, `SELECT body FROM runtime_logs WHERE tenant_id='b' AND id='log-b1'`).Scan(&ciphertext); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.ExecContext(ctx, `UPDATE runtime_logs SET body=? WHERE tenant_id='a' AND id='log-a1'`, ciphertext); err != nil {
		t.Fatal(err)
	}
	if _, err := db.RuntimeLogs(ctx, "a", "phone", page.BeforeAt, page.BeforeID, 1); err == nil {
		t.Fatal("接受了其他租户的密文替换")
	}
}

func TestRuntimeLogExpiryHidesThenPhysicallyPrunes(t *testing.T) {
	db := durableRunDB(t)
	ctx := context.Background()
	entry := audit.RuntimeLog{TenantID: "a", ID: "expired", At: time.Now().Add(-48 * time.Hour).UnixMilli(), Level: "info", Text: "过期内容"}
	if err := db.AppendRuntimeLogs(ctx, []audit.RuntimeLog{entry}, 24*time.Hour); err != nil {
		t.Fatal(err)
	}
	page, err := db.RuntimeLogs(ctx, "a", "", 0, "", 10)
	if err != nil || len(page.Items) != 0 {
		t.Fatalf("过期日志仍可见: %+v %v", page, err)
	}
	n, err := db.PruneRuntimeLogs(ctx, 10)
	if err != nil || n != 1 {
		t.Fatalf("物理清理失败: %d %v", n, err)
	}
}
