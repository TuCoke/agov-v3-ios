package store

import (
	"context"
	"os"
	"testing"
)

// 设备名额规则的测试。
//
// 这几条规则是"卡即商品"的全部依据,而且每一条都对应一个真实踩过的坑:
// 换卡重装不该改设备归属、别人的设备额度再多也抢不走、自己的老设备不该被额度挡在门外。
// 靠真机验证这些要装四五次机,所以固化在这里。

// testDB 连测试库。
//
// 后端换成 MySQL 之后,测试也必须连真库 —— 用 SQLite 跑测试再拿去证明 MySQL
// 的行为,恰恰会漏掉方言差异那一类 bug(这次改造里 SaveDevice 的条件 upsert
// 就是只在 MySQL 上不成立)。测的是哪个库,结论才对哪个库有效。
//
// 没配 AUTOGO_V2_TEST_DSN 就跳过,而不是失败:CI/别人的机器上不一定有库,
// 让整个包的测试红着不如明确说"这几条没跑"。
//
//	AUTOGO_V2_TEST_DSN="user:pass@tcp(host:3306)/autogov_test"
//
// 【务必指向独立的测试库】—— 每个用例都会先清表。
func testDB(t *testing.T) *DB {
	t.Helper()
	dsn := os.Getenv("AUTOGO_V2_TEST_DSN")
	if dsn == "" {
		t.Skip("未设 AUTOGO_V2_TEST_DSN,跳过(需要一个 MySQL 测试库)")
	}
	db, err := Open(dsn)
	if err != nil {
		t.Fatalf("开库失败: %v", err)
	}
	// 每个用例从干净状态开始。顺序按外键依赖倒着来。
	ctx := context.Background()
	for _, tb := range []string{"sessions", "users", "devices", "tokens", "tenants"} {
		if _, err := db.db.ExecContext(ctx, "DELETE FROM "+tb); err != nil {
			t.Fatalf("清表 %s 失败: %v", tb, err)
		}
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// 建一个租户 + 一张带额度的卡,返回卡的哈希。
// 租户 id 带上用例名,避免同一个库里不同用例互相看见对方的数据。
func seedTenantCard(t *testing.T, db *DB, tenantID, token string, maxDev int) string {
	t.Helper()
	ctx := context.Background()
	if _, err := db.CreateTenant(ctx, tenantID, tenantID); err != nil {
		t.Fatalf("建租户失败: %v", err)
	}
	if err := db.AddTokenWithQuota(ctx, tenantID, token, "测试卡", 0, maxDev); err != nil {
		t.Fatalf("发卡失败: %v", err)
	}
	return HashToken(token)
}

// 名额满了就拒绝新设备
func TestQuota_RejectsWhenFull(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	card := seedTenantCard(t, db, "t_a", "card-a", 2)

	for i, id := range []string{"dev1", "dev2"} {
		if err := db.EnsureDevice(ctx, "t_a", card, id, id, "model"); err != nil {
			t.Fatalf("第 %d 台应该能进来,却报: %v", i+1, err)
		}
	}
	// 第三台超额
	if err := db.EnsureDevice(ctx, "t_a", card, "dev3", "dev3", "model"); err != ErrQuotaFull {
		t.Fatalf("第 3 台应该被 ErrQuotaFull 拒绝,实际: %v", err)
	}

	used, max, err := db.TokenQuota(ctx, card)
	if err != nil || used != 2 || max != 2 {
		t.Fatalf("名额应为 2/2,实际 %d/%d (err=%v)", used, max, err)
	}
}

// 已在册的设备不受额度影响
func TestQuota_ExistingDeviceUnaffected(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	card := seedTenantCard(t, db, "t_a", "card-a", 1)

	if err := db.EnsureDevice(ctx, "t_a", card, "dev1", "dev1", "m"); err != nil {
		t.Fatalf("首次登记失败: %v", err)
	}
	// 同一台设备重连(重装/重启/换网络)——额度已经满了,但它本来就是自己的,必须放行。
	// 拦下来的话现象是"用了一阵子的手机突然连不上了",极难排查。
	if err := db.EnsureDevice(ctx, "t_a", card, "dev1", "dev1", "m"); err != nil {
		t.Fatalf("老设备重连被误拒: %v", err)
	}
}

// 别人的设备抢不走
func TestQuota_CannotClaimOthersDevice(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	cardA := seedTenantCard(t, db, "t_a", "card-a", 1)
	cardB := seedTenantCard(t, db, "t_b", "card-b", 99) // B 的额度再大也没用

	if err := db.EnsureDevice(ctx, "t_a", cardA, "dev1", "dev1", "m"); err != nil {
		t.Fatalf("A 登记设备失败: %v", err)
	}
	if err := db.EnsureDevice(ctx, "t_b", cardB, "dev1", "dev1", "m"); err != ErrForbidden {
		t.Fatalf("B 不该能认领 A 的设备,实际: %v", err)
	}
	// 归属没被改动
	if owner := db.OwnerOf(ctx, "dev1"); owner != "t_a" {
		t.Fatalf("设备归属被篡改成了 %q", owner)
	}
}

// 同一个人换卡:归属不变,名额转移
func TestQuota_SwapCardKeepsOwnerMovesSlot(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	ctx2 := context.Background()
	old := seedTenantCard(t, db, "t_a", "card-old", 1)
	// 同一个租户的第二张卡
	if err := db.AddTokenWithQuota(ctx2, "t_a", "card-new", "新卡", 0, 5); err != nil {
		t.Fatalf("发第二张卡失败: %v", err)
	}
	newCard := HashToken("card-new")

	if err := db.EnsureDevice(ctx, "t_a", old, "dev1", "dev1", "m"); err != nil {
		t.Fatalf("初次登记失败: %v", err)
	}
	// 用新卡重装同一台设备:设备还是他的,名额应该从旧卡挪到新卡。
	if err := db.EnsureDevice(ctx, "t_a", newCard, "dev1", "dev1", "m"); err != nil {
		t.Fatalf("换卡重装失败: %v", err)
	}
	if owner := db.OwnerOf(ctx, "dev1"); owner != "t_a" {
		t.Fatalf("换卡后归属变了: %q", owner)
	}
	if used, _, _ := db.TokenQuota(ctx, old); used != 0 {
		t.Fatalf("旧卡名额应该被释放,实际还占着 %d", used)
	}
	if used, _, _ := db.TokenQuota(ctx, newCard); used != 1 {
		t.Fatalf("新卡应该占用 1 个名额,实际 %d", used)
	}
}

// 移除设备释放名额
func TestQuota_RemoveDeviceFreesSlot(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	card := seedTenantCard(t, db, "t_a", "card-a", 1)

	if err := db.EnsureDevice(ctx, "t_a", card, "dev1", "dev1", "m"); err != nil {
		t.Fatalf("登记失败: %v", err)
	}
	if err := db.EnsureDevice(ctx, "t_a", card, "dev2", "dev2", "m"); err != ErrQuotaFull {
		t.Fatalf("应该满了: %v", err)
	}
	// 用户在控制台移除一台 —— 这是唯一的释放途径(我们选的是手动移除)
	if err := db.DeleteDevice(ctx, "t_a", "dev1"); err != nil {
		t.Fatalf("移除失败: %v", err)
	}
	if err := db.EnsureDevice(ctx, "t_a", card, "dev2", "dev2", "m"); err != nil {
		t.Fatalf("移除后应该能装新的了,却报: %v", err)
	}
}

// 移除之后设备【不能自己连回来】—— 这是移除功能成立的前提。
//
// 【为什么专门测这一条】。原来移除是 DELETE,于是最常见的用途完全失效:
// 用户为了腾个名额装新手机而移除老手机,而老手机上的 agent 一重连就被当成
// 新设备重新登记,把名额抢回去 —— 新手机反而装不上。整个过程没有任何报错,
// 用户只会看到"移除了但它又回来了"。这种"看起来做了、其实没做"的行为只能靠测试钉住。
func TestRemove_DeviceCannotComeBack(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	card := seedTenantCard(t, db, "t_a", "card-a", 1)

	if err := db.EnsureDevice(ctx, "t_a", card, "dev1", "dev1", "m"); err != nil {
		t.Fatalf("登记失败: %v", err)
	}
	if err := db.RemoveDevice(ctx, "t_a", "dev1"); err != nil {
		t.Fatalf("移除失败: %v", err)
	}
	// ① 名额必须真的释放,否则移除等于白点
	if used, _, _ := db.TokenQuota(ctx, card); used != 0 {
		t.Fatalf("移除后名额应该释放,实际还占着 %d", used)
	}
	// ② 它自己重连要被拒(而且要是 ErrRemoved,不是别的错 —— 日志上要说得清)
	if err := db.EnsureDevice(ctx, "t_a", card, "dev1", "dev1", "m"); err != ErrRemoved {
		t.Fatalf("已移除的设备不该能自己连回来,期望 ErrRemoved,实际: %v", err)
	}
	// ③ 控制台看不见它了
	if list, err := db.ListDevices(ctx, "t_a"); err != nil || len(list) != 0 {
		t.Fatalf("已移除的设备不该出现在列表里(err=%v, 条数=%d)", err, len(list))
	}
	// ④ 腾出来的名额可以给别的机器 —— 这才是移除的本来目的
	if err := db.EnsureDevice(ctx, "t_a", card, "dev2", "dev2", "m"); err != nil {
		t.Fatalf("移除后应该能装新的了,却报: %v", err)
	}
}

// 移除可恢复,且恢复时要重新查名额。
func TestRemove_RestoreKeepsProfileAndChecksQuota(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	card := seedTenantCard(t, db, "t_a", "card-a", 1)
	if err := db.SetTenantQuota(ctx, "t_a", 1); err != nil {
		t.Fatalf("设租户配额失败: %v", err)
	}

	if err := db.EnsureDevice(ctx, "t_a", card, "dev1", "dev1", "m"); err != nil {
		t.Fatalf("登记失败: %v", err)
	}
	// 起个备注名:恢复后它必须还在(这正是"留一行"而不是删掉的好处)
	if err := db.SaveDevice(ctx, "t_a", &Device{ID: "dev1", Name: "主号机", Group: "小红书"}); err != nil {
		t.Fatalf("存档案失败: %v", err)
	}
	if err := db.RemoveDevice(ctx, "t_a", "dev1"); err != nil {
		t.Fatalf("移除失败: %v", err)
	}

	// 已移除列表里应该看得到它 —— 看不到的话"可恢复"等于不存在
	rm, err := db.ListRemovedDevices(ctx, "t_a")
	if err != nil || len(rm) != 1 || rm[0].ID != "dev1" {
		t.Fatalf("已移除列表不对(err=%v, 条数=%d)", err, len(rm))
	}

	// 名额被别的机器占掉之后,不能再恢复 —— 否则等于凭空多出一台,配额形同虚设
	if err := db.EnsureDevice(ctx, "t_a", card, "dev2", "dev2", "m"); err != nil {
		t.Fatalf("腾出的名额该能用: %v", err)
	}
	if err := db.RestoreDevice(ctx, "t_a", "dev1"); err != ErrQuotaFull {
		t.Fatalf("名额已被占满时恢复应该被拒,期望 ErrQuotaFull,实际: %v", err)
	}

	// 腾回一个名额,这次能恢复,而且备注名分组都还在
	if err := db.RemoveDevice(ctx, "t_a", "dev2"); err != nil {
		t.Fatalf("移除 dev2 失败: %v", err)
	}
	if err := db.RestoreDevice(ctx, "t_a", "dev1"); err != nil {
		t.Fatalf("恢复失败: %v", err)
	}
	p, err := db.GetDevice(ctx, "t_a", "dev1")
	if err != nil {
		t.Fatalf("恢复后应该查得到: %v", err)
	}
	if p.Name != "主号机" || p.Group != "小红书" {
		t.Fatalf("恢复后备注名/分组该原样保留,实际 name=%q group=%q", p.Name, p.Group)
	}
	// 恢复之后它就能正常连上来了
	if err := db.EnsureDevice(ctx, "t_a", card, "dev1", "dev1", "m"); err != nil {
		t.Fatalf("恢复后应该能连上,却报: %v", err)
	}
}

// 装机(物理接触)能清掉"已移除"记录,否则重装一台自己移除过的手机会被永久拒绝。
func TestRemove_ReinstallClearsTombstone(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	card := seedTenantCard(t, db, "t_a", "card-a", 2)

	if err := db.EnsureDevice(ctx, "t_a", card, "dev1", "dev1", "m"); err != nil {
		t.Fatalf("登记失败: %v", err)
	}
	if err := db.RemoveDevice(ctx, "t_a", "dev1"); err != nil {
		t.Fatalf("移除失败: %v", err)
	}
	from, err := db.DiscardRemoved(ctx, "t_a", "dev1")
	if err != nil || from != "t_a" {
		t.Fatalf("装机时该清掉墓碑并报出原主人(err=%v, from=%q)", err, from)
	}
	if err := db.EnsureDevice(ctx, "t_a", card, "dev1", "dev1", "m"); err != nil {
		t.Fatalf("清掉之后该能当全新设备登记,却报: %v", err)
	}
	// 没有墓碑时调它应该是安全的空操作(装机每次都会调)
	if from, err := db.DiscardRemoved(ctx, "t_a", "dev-never-seen"); err != nil || from != "" {
		t.Fatalf("没有墓碑时该无事发生(err=%v, from=%q)", err, from)
	}
}

// 999 表示不限
func TestQuota_999MeansUnlimited(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	// 999 = 不限。历史数据里的 0 也当不限(见 IsUnlimited),
	// 否则语义变更那天,线上跑着的设备会在下次重连时被全部判成超额。
	card := seedTenantCard(t, db, "t_a", "card-a", Unlimited)
	for _, id := range []string{"d1", "d2", "d3", "d4", "d5"} {
		if err := db.EnsureDevice(ctx, "t_a", card, id, id, "m"); err != nil {
			t.Fatalf("不限额度的卡不该拒绝 %s: %v", id, err)
		}
	}
}
