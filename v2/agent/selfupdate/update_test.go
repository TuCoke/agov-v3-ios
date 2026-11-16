package selfupdate

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
)

// servePkg 起一个 HTTP 服务发一个裸 bin(热更包就是一个裸 agent.bin),返回 URL + sha256。
func servePkg(t *testing.T, content string) (url, sum string) {
	t.Helper()
	body := []byte(content)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	s := sha256.Sum256(body)
	return srv.URL, hex.EncodeToString(s[:])
}

func TestApplyHappyPath(t *testing.T) {
	bin := useBin(t)
	url, sum := servePkg(t, "NEW-AGENT-BIN")

	ver, err := Apply(Pkg{URL: url, SHA256: sum, Version: "202601010000"})
	if err != nil {
		t.Fatal(err)
	}
	if ver != "202601010000" {
		t.Errorf("应返回新版本号,实际 %q", ver)
	}
	// bin 已被替换成新版
	if got, _ := os.ReadFile(bin); string(got) != "NEW-AGENT-BIN" {
		t.Errorf("bin 没被替换成新版: %q", got)
	}
	// .bak 应留着旧 bin(回滚用)
	if got, _ := os.ReadFile(bakPath()); string(got) != "OLD-AGENT-BIN" {
		t.Errorf(".bak 应是旧 bin,实际 %q", got)
	}
	if CurrentVersion() != "202601010000" {
		t.Errorf("版本没写对: %q", CurrentVersion())
	}
	// 替换后必须留下回滚标记,否则新版起不来就没人救
	if _, err := os.Stat(pendingPath()); err != nil {
		t.Error("替换后没留下 pending 标记")
	}
	// 执行位只在类 Unix 上有意义(真机是 Android,没这一位切过去也起不来)。
	if runtime.GOOS != "windows" {
		if st, _ := os.Stat(bin); st != nil && st.Mode().Perm()&0100 == 0 {
			t.Error("新 bin 没有执行权限")
		}
	}
}

// 校验和对不上必须丢弃,而且【绝不能替换 bin】—— 换过去就是装了个来路不明的内核。
func TestApplyRejectsBadChecksum(t *testing.T) {
	bin := useBin(t)
	url, _ := servePkg(t, "TAMPERED")
	_, err := Apply(Pkg{URL: url, Version: "202601010000", SHA256: "deadbeef00000000000000000000000000000000000000000000000000000000"})
	if err == nil {
		t.Fatal("校验不通过时必须报错")
	}
	if got, _ := os.ReadFile(bin); string(got) != "OLD-AGENT-BIN" {
		t.Error("校验失败却替换了 bin")
	}
	if _, e := os.Stat(pendingPath()); e == nil {
		t.Error("校验失败却留下了 pending 标记")
	}
}

// 不带 sha256 的更新一律拒绝:内核装错一次就是砖,没有"先跑起来再说"的余地。
func TestApplyRequiresChecksum(t *testing.T) {
	useBin(t)
	url, _ := servePkg(t, "X")
	if _, err := Apply(Pkg{URL: url}); err == nil {
		t.Error("没有 sha256 应被拒绝")
	}
}

// 拒绝降级(anti-rollback):目标版本低于当前的不装 —— 防被塞旧的有问题版本、也防空跑。
func TestApplyRejectsDowngrade(t *testing.T) {
	bin := useBin(t)
	if err := os.WriteFile(versionPath(), []byte("202602020000"), 0644); err != nil {
		t.Fatal(err)
	}
	url, sum := servePkg(t, "OLDER")
	if _, err := Apply(Pkg{URL: url, SHA256: sum, Version: "202601010000"}); err == nil {
		t.Error("目标版本比当前旧,应被拒绝")
	}
	if got, _ := os.ReadFile(bin); string(got) != "OLD-AGENT-BIN" {
		t.Error("拒绝降级后不该替换 bin")
	}
}

// 更新后的【第一次启动】跑的就是新内核,它也会看到 pending —— 这时绝不能回滚,
// 否则新内核每次都把自己退回去,更新永远不生效,而且表面一切正常。
func TestFirstBootAfterUpdateDoesNotRollback(t *testing.T) {
	useBin(t)
	url, sum := servePkg(t, "NEW")
	if _, err := Apply(Pkg{URL: url, SHA256: sum, Version: "202601010000"}); err != nil {
		t.Fatal(err)
	}
	if rolled, _ := RollbackIfPending(); rolled {
		t.Fatal("更新后第一次启动就回滚了 —— 新内核根本没机会证明自己")
	}
	if got, _ := os.ReadFile(BinPath()); string(got) != "NEW" {
		t.Errorf("第一次启动后应仍是新 bin,实际 %q", got)
	}
}

// 连着起不来(没人调 Confirm)→ 超过次数上限必须回滚。
// 这是"更新后起不来"唯一的救命路径:设备连不上服务端,没法远程救它。
func TestRollbackAfterRepeatedFailures(t *testing.T) {
	bin := useBin(t)
	url, sum := servePkg(t, "NEW")
	if _, err := Apply(Pkg{URL: url, SHA256: sum, Version: "202601010000"}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < maxTries; i++ {
		if rolled, _ := RollbackIfPending(); rolled {
			t.Fatalf("第 %d 次就回滚了,应给满 %d 次机会", i+1, maxTries)
		}
	}
	rolled, _ := RollbackIfPending()
	if !rolled {
		t.Fatal("超过次数仍未确认,应回滚")
	}
	if got, _ := os.ReadFile(bin); string(got) != "OLD-AGENT-BIN" {
		t.Errorf("回滚后 bin 应换回旧的,实际 %q", got)
	}
	// 回滚后标记要清掉,否则下次启动又当成"更新在途"
	if _, err := os.Stat(pendingPath()); err == nil {
		t.Error("回滚后 pending 标记没清")
	}
}

// 确认成功之后,后续启动不能再回滚 —— 否则每次重启都退回旧版,更新等于没做。
func TestNoRollbackAfterConfirm(t *testing.T) {
	useBin(t)
	url, sum := servePkg(t, "NEW")
	if _, err := Apply(Pkg{URL: url, SHA256: sum, Version: "202601010000"}); err != nil {
		t.Fatal(err)
	}
	if err := Confirm(); err != nil {
		t.Fatal(err)
	}
	if rolled, _ := RollbackIfPending(); rolled {
		t.Error("已确认成功的更新不该被回滚")
	}
	if got, _ := os.ReadFile(BinPath()); string(got) != "NEW" {
		t.Error("确认后应停在新 bin")
	}
}

// 正常启动(没更新过)时不该有任何动作。
func TestNoPendingNoRollback(t *testing.T) {
	useBin(t)
	if rolled, _ := RollbackIfPending(); rolled {
		t.Error("没有 pending 时不该回滚")
	}
	if err := Confirm(); err != nil {
		t.Errorf("没有 pending 时 Confirm 不该报错: %v", err)
	}
}

// 重复更新只返回跳过，不下载、不写回滚标记、不替换正在使用的文件。
func TestApplySameVersionSkipsWithoutDownload(t *testing.T) {
	bin := useBin(t)
	if err := os.WriteFile(versionPath(), []byte("20261116070256"), 0644); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("同版本不应下载") }))
	defer srv.Close()
	ver, err := Apply(Pkg{URL: srv.URL, SHA256: strings.Repeat("a", 64), Version: "20261116070256"})
	if !errors.Is(err, ErrAlreadyCurrent) || ver != "20261116070256" {
		t.Fatalf("应返回跳过，得到 %q %v", ver, err)
	}
	if got, _ := os.ReadFile(bin); string(got) != "OLD-AGENT-BIN" {
		t.Fatal("跳过却替换内核")
	}
	for _, path := range []string{pendingPath(), bakPath(), stagePath()} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("跳过却留下状态 %s", path)
		}
	}
}
