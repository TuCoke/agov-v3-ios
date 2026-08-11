package kernel

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func tmpDir(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	old := Dir()
	SetDir(d)
	t.Cleanup(func() { SetDir(old) })
	return d
}

func write(t *testing.T, d, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(d, name), []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
}

// 版本和架构从文件名解析。解错的后果是设备拿到不匹配架构的包 ——
// arm64 手机装了 x86 内核,重启就是 exec format error。
func TestParseName(t *testing.T) {
	cases := []struct {
		in, ver, arch string
		ok            bool
	}{
		{"kernel-1.2.3-arm64.tar.gz", "1.2.3", "arm64", true},
		{"kernel-20260811-x86.tar.gz", "20260811", "x86", true},
		{"kernel-1.0-beta.2-arm64.tar.gz", "1.0-beta.2", "arm64", true}, // 版本里带 - 也要认对(取最后一段作架构)
		{"agent.bin", "", "", false},
		{"kernel-arm64.tar.gz", "", "", false}, // 缺版本
		{"kernel-1.2.3-arm64.zip", "", "", false},
		{"kernel--arm64.tar.gz", "", "", false}, // 空版本
	}
	for _, c := range cases {
		v, a, ok := parseName(c.in)
		if ok != c.ok || v != c.ver || a != c.arch {
			t.Errorf("parseName(%q) = (%q,%q,%v),期望 (%q,%q,%v)", c.in, v, a, ok, c.ver, c.arch, c.ok)
		}
	}
}

func TestListAndLatest(t *testing.T) {
	d := tmpDir(t)
	write(t, d, "kernel-1.0.0-arm64.tar.gz", "OLD")
	write(t, d, "kernel-1.2.0-arm64.tar.gz", "NEW")
	write(t, d, "kernel-1.1.0-x86.tar.gz", "X86")
	write(t, d, "readme.txt", "ignore me")

	all, err := List()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("应列出 3 个包(readme 要被忽略),实际 %d", len(all))
	}
	// 倒序:最新的排最前,Latest 直接取第一个匹配架构的
	k, ok := Latest("arm64")
	if !ok || k.Version != "1.2.0" {
		t.Errorf("arm64 最新应为 1.2.0,实际 %+v", k)
	}
	// 架构不能串:x86 的包不该被 arm64 拿到
	if k.Arch != "arm64" {
		t.Errorf("拿到了错误架构的包: %s", k.Arch)
	}
	x, ok := Latest("x86")
	if !ok || x.Version != "1.1.0" {
		t.Errorf("x86 最新应为 1.1.0,实际 %+v", x)
	}
	if _, ok := Latest("riscv"); ok {
		t.Error("不存在的架构应返回 false")
	}
}

// 校验和必须是真实内容算出来的 —— 设备端拿它做唯一的安全判据。
func TestSHA256IsReal(t *testing.T) {
	d := tmpDir(t)
	body := "KERNEL-CONTENT-123"
	write(t, d, "kernel-9.9.9-arm64.tar.gz", body)
	k, ok := Latest("arm64")
	if !ok {
		t.Fatal("没列出来")
	}
	want := sha256.Sum256([]byte(body))
	if k.SHA256 != hex.EncodeToString(want[:]) {
		t.Errorf("校验和不对: %s", k.SHA256)
	}
	if k.Size != int64(len(body)) {
		t.Errorf("大小不对: %d", k.Size)
	}
}

// 文件变了校验和必须跟着变:缓存要按内容特征失效,
// 否则更新了包、设备却拿着旧校验和,一路"校验失败"却不知道为什么。
func TestSumCacheInvalidatesOnChange(t *testing.T) {
	d := tmpDir(t)
	name := "kernel-1.0.0-arm64.tar.gz"
	write(t, d, name, "V1")
	k1, _ := Latest("arm64")

	// 改内容(大小也变),缓存应失效
	write(t, d, name, "V2-LONGER")
	k2, _ := Latest("arm64")
	if k1.SHA256 == k2.SHA256 {
		t.Error("文件内容变了,校验和却没变 —— 缓存没失效")
	}
}

func TestEmptyDirIsNotError(t *testing.T) {
	SetDir(filepath.Join(t.TempDir(), "not-exist"))
	all, err := List()
	if err != nil {
		t.Errorf("目录不存在时不该报错(等于没有包): %v", err)
	}
	if len(all) != 0 {
		t.Errorf("应返回空,实际 %d", len(all))
	}
}

func TestGetByVersion(t *testing.T) {
	d := tmpDir(t)
	write(t, d, "kernel-1.0.0-arm64.tar.gz", "A")
	write(t, d, "kernel-2.0.0-arm64.tar.gz", "B")
	k, ok := Get("1.0.0", "arm64")
	if !ok || k.Version != "1.0.0" {
		t.Errorf("按版本取包失败: %+v %v", k, ok)
	}
	if _, ok := Get("3.0.0", "arm64"); ok {
		t.Error("不存在的版本应返回 false")
	}
}

// 版本号是时间戳,定长字典序即时间序 —— 设备端和 APK 都靠这个判断"要不要更新"。
func TestVersionOrdering(t *testing.T) {
	if !Newer("202608111300", "202608111250") {
		t.Error("同日晚出的版本应更新")
	}
	if !Newer("202609010000", "202608312359") {
		t.Error("跨月要能比对")
	}
	if Newer("202608111250", "202608111250") {
		t.Error("相同版本不算更新")
	}
	if Newer("202608111250", "202608111300") {
		t.Error("早出的不该判为更新")
	}
}

func TestValidVersion(t *testing.T) {
	if !ValidVersion("202608111250") {
		t.Error("12 位时间戳应合法")
	}
	for _, bad := range []string{"1.0.1", "20260811", "2026081112500", "abc", ""} {
		if ValidVersion(bad) {
			t.Errorf("%q 不该被当成合法版本号", bad)
		}
	}
}

// 列表排序依赖版本号可比。时间戳版本混着老的手编号时,不能因为排序错乱
// 让 Latest() 返回一个旧包 —— 设备会"更新"到一个更老的内核。
func TestLatestPicksNewestTimestamp(t *testing.T) {
	d := tmpDir(t)
	write(t, d, "kernel-202608111200-arm64.tar.gz", "A")
	write(t, d, "kernel-202608111300-arm64.tar.gz", "B")
	write(t, d, "kernel-202608101800-arm64.tar.gz", "C")
	k, ok := Latest("arm64")
	if !ok || k.Version != "202608111300" {
		t.Errorf("应取最新时间戳 202608111300,实际 %+v", k)
	}
}
