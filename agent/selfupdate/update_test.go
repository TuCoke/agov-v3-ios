package selfupdate

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// 造一个内核包:agent.bin + 一个 so,和真实包同构。
func makePkg(t *testing.T, binContent string) ([]byte, string) {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	add := func(name, body string) {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0644, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	add("agent.bin", binContent)
	add("libyolo.so", "SO-CONTENT")
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	b := buf.Bytes()
	s := sha256.Sum256(b)
	return b, hex.EncodeToString(s[:])
}

func serve(t *testing.T, body []byte) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestApplyHappyPath(t *testing.T) {
	tmpRoot(t)
	body, sum := makePkg(t, "NEW-AGENT-BIN")
	srv := serve(t, body)

	slot, err := Apply(Pkg{URL: srv.URL, SHA256: sum, Version: "1.2.3"})
	if err != nil {
		t.Fatal(err)
	}
	if slot != "b" {
		t.Errorf("首次更新应写进备槽 b,实际 %q", slot)
	}
	if Active() != "b" {
		t.Errorf("切换后 active 应为 b,实际 %q", Active())
	}
	bin := filepath.Join(Dir("b"), "agent.bin")
	got, err := os.ReadFile(bin)
	if err != nil || string(got) != "NEW-AGENT-BIN" {
		t.Errorf("新槽里的 agent.bin 不对: %q %v", got, err)
	}
	// so 必须和 bin 一起落地 —— 只换 bin 就是 ABI 不匹配,启动即崩
	if _, err := os.Stat(filepath.Join(Dir("b"), "libyolo.so")); err != nil {
		t.Error("so 没跟着解出来")
	}
	// 执行位只在类 Unix 上有意义。开发机是 Windows(NTFS 不存权限位),
	// 在那儿断言必然失败 —— 但真正跑的是 Android,那里这一位是刚需:
	// 没有它切过去也起不来。所以按平台判断,而不是把断言删掉了事。
	if runtime.GOOS != "windows" {
		if st, _ := os.Stat(bin); st != nil && st.Mode().Perm()&0100 == 0 {
			t.Error("agent.bin 没有执行权限,切过去也起不来")
		}
	}
	// 切槽后必须留下回滚标记,否则新版起不来就没人救
	if _, err := os.Stat(filepath.Join(Root, pendingFile)); err != nil {
		t.Error("切槽后没留下 pending 标记")
	}
}

// 校验和对不上必须整包丢弃,而且【绝不能切槽】—— 切过去就是装了个来路不明的内核。
func TestApplyRejectsBadChecksum(t *testing.T) {
	tmpRoot(t)
	body, _ := makePkg(t, "TAMPERED")
	srv := serve(t, body)

	_, err := Apply(Pkg{URL: srv.URL, SHA256: "deadbeef" + "00000000000000000000000000000000000000000000000000000000"})
	if err == nil {
		t.Fatal("校验不通过时必须报错")
	}
	if Active() != "a" {
		t.Errorf("校验失败后不该切槽,active 仍应为 a,实际 %q", Active())
	}
	if _, e := os.Stat(filepath.Join(Root, pendingFile)); e == nil {
		t.Error("校验失败却留下了 pending 标记")
	}
}

// 不带 sha256 的更新一律拒绝:内核装错一次就是砖,没有"先跑起来再说"的余地。
func TestApplyRequiresChecksum(t *testing.T) {
	tmpRoot(t)
	body, _ := makePkg(t, "X")
	srv := serve(t, body)
	if _, err := Apply(Pkg{URL: srv.URL}); err == nil {
		t.Error("没有 sha256 应被拒绝")
	}
}

// 包里没有 agent.bin 就切过去 = 空槽,重启后设备直接失联。
func TestApplyRejectsPkgWithoutAgent(t *testing.T) {
	tmpRoot(t)
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	_ = tw.WriteHeader(&tar.Header{Name: "readme.txt", Mode: 0644, Size: 2, Typeflag: tar.TypeReg})
	_, _ = tw.Write([]byte("hi"))
	_ = tw.Close()
	_ = gz.Close()
	s := sha256.Sum256(buf.Bytes())
	srv := serve(t, buf.Bytes())

	if _, err := Apply(Pkg{URL: srv.URL, SHA256: hex.EncodeToString(s[:])}); err == nil {
		t.Error("包里没有 agent.bin 时必须拒绝切换")
	}
	if Active() != "a" {
		t.Error("拒绝后不该切槽")
	}
}

// 路径穿越:被做过手脚的包能靠 ../ 写到槽外面(比如覆盖启动脚本)。
func TestUntarRejectsPathTraversal(t *testing.T) {
	tmpRoot(t)
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	_ = tw.WriteHeader(&tar.Header{Name: "../../evil.sh", Mode: 0644, Size: 4, Typeflag: tar.TypeReg})
	_, _ = tw.Write([]byte("evil"))
	_ = tw.Close()
	_ = gz.Close()
	pkg := filepath.Join(Root, "p.tar.gz")
	if err := os.WriteFile(pkg, buf.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(Root, "slot_b")
	_ = os.MkdirAll(dst, 0755)
	// 只取 basename,所以不该逃出去;逃出去的话根目录下会出现 evil.sh
	_ = untar(pkg, dst)
	if _, err := os.Stat(filepath.Join(Root, "evil.sh")); err == nil {
		t.Fatal("解包逃出了目标目录 —— 包被做手脚就能覆盖槽外的文件")
	}
}

// 更新后的【第一次启动】跑的就是新内核,它也会看到 pending ——
// 这时绝不能回滚,否则新内核每次都把自己退回去,更新永远不可能生效,
// 而且表面上看一切正常(切槽成功、进程在跑),只是重启后又回到旧版。
func TestFirstBootAfterUpdateDoesNotRollback(t *testing.T) {
	tmpRoot(t)
	body, sum := makePkg(t, "NEW")
	srv := serve(t, body)
	if _, err := Apply(Pkg{URL: srv.URL, SHA256: sum}); err != nil {
		t.Fatal(err)
	}
	rolled, _ := RollbackIfPending()
	if rolled {
		t.Fatal("更新后第一次启动就回滚了 —— 新内核根本没机会证明自己")
	}
	if Active() != "b" {
		t.Errorf("第一次启动后应仍停在新槽 b,实际 %q", Active())
	}
}

// 连着起不来(没人调 Confirm)→ 超过次数上限必须回滚。
// 这是"更新后起不来"唯一的救命路径:设备连不上服务端,你没法远程救它。
func TestRollbackAfterRepeatedFailures(t *testing.T) {
	tmpRoot(t)
	body, sum := makePkg(t, "NEW")
	srv := serve(t, body)
	if _, err := Apply(Pkg{URL: srv.URL, SHA256: sum}); err != nil {
		t.Fatal(err)
	}
	// 一次次重启,始终没能走到 Confirm
	for i := 0; i < maxTries; i++ {
		if rolled, _ := RollbackIfPending(); rolled {
			t.Fatalf("第 %d 次就回滚了,应该给满 %d 次机会", i+1, maxTries)
		}
	}
	rolled, back := RollbackIfPending()
	if !rolled || back != "a" {
		t.Fatalf("超过 %d 次仍未确认,应回滚到 a,实际 rolled=%v back=%q", maxTries, rolled, back)
	}
	if Active() != "a" {
		t.Errorf("回滚后 active 应为 a,实际 %q", Active())
	}
	// 回滚后标记要清掉,否则下次启动又当成"更新在途"
	if _, err := os.Stat(filepath.Join(Root, pendingFile)); err == nil {
		t.Error("回滚后 pending 标记没清")
	}
}

// 确认成功之后,后续启动不能再回滚 —— 否则每次重启都退回旧版,更新等于没做。
func TestNoRollbackAfterConfirm(t *testing.T) {
	tmpRoot(t)
	body, sum := makePkg(t, "NEW")
	srv := serve(t, body)
	if _, err := Apply(Pkg{URL: srv.URL, SHA256: sum}); err != nil {
		t.Fatal(err)
	}
	if err := Confirm(); err != nil {
		t.Fatal(err)
	}
	if rolled, _ := RollbackIfPending(); rolled {
		t.Error("已确认成功的更新不该被回滚")
	}
	if Active() != "b" {
		t.Errorf("确认后应停在 b,实际 %q", Active())
	}
}

// 正常启动(没更新过)时不该有任何动作。
func TestNoPendingNoRollback(t *testing.T) {
	tmpRoot(t)
	if rolled, _ := RollbackIfPending(); rolled {
		t.Error("没有 pending 时不该回滚")
	}
	if err := Confirm(); err != nil {
		t.Errorf("没有 pending 时 Confirm 不该报错: %v", err)
	}
}

// 备槽里残留的上上版文件必须清掉,否则解包后是新旧混杂 —— 双槽就是为了避免这个。
func TestApplyWipesStandbyFirst(t *testing.T) {
	tmpRoot(t)
	stale := filepath.Join(Dir("b"), "stale.so")
	if err := os.MkdirAll(Dir("b"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("OLD"), 0644); err != nil {
		t.Fatal(err)
	}
	body, sum := makePkg(t, "NEW")
	srv := serve(t, body)
	if _, err := Apply(Pkg{URL: srv.URL, SHA256: sum}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); err == nil {
		t.Error("备槽里的旧残留没被清掉,会和新包混在一起")
	}
}
