package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

// 发卡额度规则的测试。
//
// 这几条对应的都是"卖出去 7 台却装了 9 台"或者反过来"买了 7 台一张也发不出来"
// 这类账目对不上的问题 —— 每一条靠界面点是能复现,但复现一次要开客户、发卡、装机,
// 所以固化在这里。库的连法和跳过规则见 device_test.go 的 testDB。

// 建一个带配额上限的租户(不发卡)。
// CreateTenant 默认是 999 = 不限,要测超额必须显式压下来。
func seedTenantQuota(t *testing.T, db *DB, tenantID string, quota int) {
	t.Helper()
	ctx := context.Background()
	if _, err := db.CreateTenant(ctx, tenantID, tenantID); err != nil {
		t.Fatalf("建租户失败: %v", err)
	}
	if err := db.SetTenantQuota(ctx, tenantID, quota); err != nil {
		t.Fatalf("设配额失败: %v", err)
	}
}

// 发卡总额不能超过租户配额 —— 拆成几张也不行,开一张"不限"更不行。
func TestIssue_CannotExceedTenantQuota(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	seedTenantQuota(t, db, "t_a", 7)

	if err := db.AddTokenWithQuota(ctx, "t_a", "card-5", "五台", 0, 5); err != nil {
		t.Fatalf("配额 7 里发 5 台应该成功,却报: %v", err)
	}
	// 5 + 3 = 8 > 7。把额度拆成几张卡是最容易想到的绕法,必须堵住。
	err := db.AddTokenWithQuota(ctx, "t_a", "card-3", "再三台", 0, 3)
	if !errors.Is(err, ErrQuotaExceeded) {
		t.Fatalf("5+3 超过配额 7,应报 ErrQuotaExceeded,实际: %v", err)
	}
	// "不限"必须单独拦:按名额相加去判的话 999 会被 IsUnlimited 跳过检查。
	err = db.AddTokenWithQuota(ctx, "t_a", "card-inf", "不限", 0, Unlimited)
	if !errors.Is(err, ErrQuotaExceeded) {
		t.Fatalf("限额租户不该能发「不限」的卡,实际: %v", err)
	}
	// 剩下的 2 台还是能发出去的 —— 别拦过头。
	if err := db.AddTokenWithQuota(ctx, "t_a", "card-2", "两台", 0, 2); err != nil {
		t.Fatalf("刚好用完配额的 2 台应该成功,却报: %v", err)
	}
	issued, err := db.IssuedSlots(ctx, "t_a")
	if err != nil || issued != 7 {
		t.Fatalf("已发名额应为 7,实际 %d (err=%v)", issued, err)
	}
}

// 到期的卡不该继续占着名额。
//
// 过期之后 status 还是 active(没有任何东西会去改它),只按 status 统计的话
// 配额 7 台的客户发过一张 7 台的月卡,到期后再也发不出任何卡。
func TestIssue_ExpiredCardFreesQuota(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	seedTenantQuota(t, db, "t_a", 7)

	yesterday := time.Now().Add(-24 * time.Hour).Unix()
	if err := db.AddTokenWithQuota(ctx, "t_a", "card-old", "上个月的卡", yesterday, 7); err != nil {
		t.Fatalf("发月卡失败: %v", err)
	}
	if issued, err := db.IssuedSlots(ctx, "t_a"); err != nil || issued != 0 {
		t.Fatalf("到期的卡不该算进已发名额,实际 %d (err=%v)", issued, err)
	}
	if err := db.AddTokenWithQuota(ctx, "t_a", "card-new", "续的新卡", 0, 7); err != nil {
		t.Fatalf("旧卡已到期,7 台应该能重新发出来,却报: %v", err)
	}
}

// 名额刚好用满时,「重新生成」必须能成功 —— 它不要新名额,只是换一张卡。
//
// 前端原来分两步做(先发新的、再吊销旧的),中间两张卡同时有效、名额加起来
// 超过配额,于是这个按钮在满额账号上永远报"超出配额"。
func TestRegenerate_WorksAtFullQuota(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	seedTenantQuota(t, db, "t_a", 7)
	if err := db.AddTokenWithQuota(ctx, "t_a", "card-a", "张三的卡", 0, 7); err != nil {
		t.Fatalf("发卡失败: %v", err)
	}
	oldHash := HashToken("card-a")
	for _, id := range []string{"dev1", "dev2"} {
		if err := db.EnsureDevice(ctx, "t_a", oldHash, id, id, "m"); err != nil {
			t.Fatalf("登记 %s 失败: %v", id, err)
		}
	}

	fp := oldHash[:10]
	label, err := db.RegenerateToken(ctx, "t_a", fp, "card-a2")
	if err != nil {
		t.Fatalf("满额账号重新生成应该成功,却报: %v", err)
	}
	if label != "张三的卡" {
		t.Fatalf("备注应原样带过来,实际 %q", label)
	}

	// 旧卡立刻失效,新卡可用。
	if _, err := db.VerifyToken(ctx, "card-a", false); err == nil {
		t.Fatal("旧卡应该已被吊销")
	}
	if tid, err := db.VerifyToken(ctx, "card-a2", false); err != nil || tid != "t_a" {
		t.Fatalf("新卡应该可用且属于 t_a,实际 %q (err=%v)", tid, err)
	}

	// 名额守恒:还是 7,不多不少。多了就是白送额度,少了就是"名额凭空蒸发"。
	if issued, err := db.IssuedSlots(ctx, "t_a"); err != nil || issued != 7 {
		t.Fatalf("重新生成后已发名额应仍为 7,实际 %d (err=%v)", issued, err)
	}
	// 设备跟着挪到新卡下 —— 不挪的话新卡显示 0/7 空着,而租户配额其实已经占了 2 台。
	newHash := HashToken("card-a2")
	used, max, err := db.TokenQuota(ctx, newHash)
	if err != nil || used != 2 || max != 7 {
		t.Fatalf("新卡名额应为 2/7,实际 %d/%d (err=%v)", used, max, err)
	}
}

// 指纹是显示在界面上的,不限定租户的话,拿到别人截图里的一串指纹
// 就能把别人的卡换掉(等于吊销)。
func TestRegenerate_OtherTenantCannot(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	seedTenantQuota(t, db, "t_a", 7)
	seedTenantQuota(t, db, "t_b", 7)
	if err := db.AddTokenWithQuota(ctx, "t_a", "card-a", "A 的卡", 0, 7); err != nil {
		t.Fatalf("发卡失败: %v", err)
	}
	fp := HashToken("card-a")[:10]

	if _, err := db.RegenerateToken(ctx, "t_b", fp, "card-stolen"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("B 不该能拿 A 的指纹换卡,实际: %v", err)
	}
	// A 的卡必须完好 —— 失败的越权尝试不能有任何副作用。
	if tid, err := db.VerifyToken(ctx, "card-a", false); err != nil || tid != "t_a" {
		t.Fatalf("A 的卡被越权操作影响了: %q (err=%v)", tid, err)
	}
}
