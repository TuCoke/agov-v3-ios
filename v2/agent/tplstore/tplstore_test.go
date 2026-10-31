package tplstore

// 模板缓存的单测：指纹、存取、校验、越界与清理。
//
// 这些测试【不需要设备、不需要 cgo】——这正是把缓存单独成包的原因：
// 它是最容易出"静默错"的一层（拿错图、坏文件一直匹配失败），必须能随时跑。

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

// pngBytes 造一段假模板内容（不需要真的是 PNG：缓存层只看字节）。
func pngBytes(seed byte, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = seed + byte(i%17)
	}
	return b
}

func withTempRoot(t *testing.T) {
	t.Helper()
	restore := SetRootForTest(t.TempDir())
	t.Cleanup(restore)
}

func TestFingerprintDeterministic(t *testing.T) {
	a, b := pngBytes(1, 128), pngBytes(1, 128)
	if Fingerprint(a) != Fingerprint(b) {
		t.Fatal("相同内容必须得到相同指纹")
	}
	b[0] ^= 0xFF
	if Fingerprint(a) == Fingerprint(b) {
		t.Fatal("改一个字节后指纹必须不同")
	}
	if !ValidFingerprint(Fingerprint(a)) {
		t.Fatal("指纹格式应合法")
	}
}

func TestValidFingerprintRejectsTraversal(t *testing.T) {
	cases := []string{
		"", "../../etc/passwd", "zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz",
		"a1b2", "ABCDEF0123456789ABCDEF0123456789ABCDEF01",
	}
	for _, c := range cases {
		if ValidFingerprint(c) {
			t.Fatalf("应拒绝非法指纹: %q", c)
		}
	}
}

func TestStoreAndLoad(t *testing.T) {
	withTempRoot(t)
	raw := pngBytes(7, 300)
	b64 := base64.StdEncoding.EncodeToString(raw)

	sha, err := Store(b64)
	if err != nil {
		t.Fatalf("Store 失败: %v", err)
	}
	if sha != Fingerprint(raw) {
		t.Fatalf("Store 返回的指纹不对: %s", sha)
	}
	got, err := Load(sha)
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	if !bytes.Equal(got, raw) {
		t.Fatal("Load 内容和存进去的不一致")
	}

	// 再存一次应该命中缓存（同一个指纹、不报错、文件仍只有一份）
	sha2, err := Store(b64)
	if err != nil || sha2 != sha {
		t.Fatalf("重复 Store 应幂等: %v %s", err, sha2)
	}
	n, total := Stats()
	if n != 1 || total != int64(len(raw)) {
		t.Fatalf("缓存统计不对: n=%d total=%d", n, total)
	}
}

func TestStoreRejectsBadInput(t *testing.T) {
	withTempRoot(t)
	if _, err := Store("这不是 base64!!!"); err == nil {
		t.Fatal("非法 base64 应该报错")
	}
	big := base64.StdEncoding.EncodeToString(pngBytes(1, MaxTemplateBytes+1))
	if _, err := Store(big); err == nil {
		t.Fatal("超过单张上限应该报错")
	}
}

func TestLoadMissingAndCorrupt(t *testing.T) {
	withTempRoot(t)
	raw := pngBytes(3, 64)
	sha, err := Store(base64.StdEncoding.EncodeToString(raw))
	if err != nil {
		t.Fatal(err)
	}

	// 坏文件：内容被替换 → 必须报错，并把坏文件删掉（否则以后每次都是静默匹配失败）
	p := filepath.Join(Dir(), sha+".png")
	if err := os.WriteFile(p, pngBytes(9, len(raw)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(sha); err == nil {
		t.Fatal("内容被改过必须报校验失败")
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatal("坏文件应被删除")
	}

	// 已删除 → 提示"未上传"（让调用方知道该重传，而不是"未命中"）
	if _, err := Load(sha); err == nil {
		t.Fatal("文件已删,应报未上传")
	}
}

func TestEvictWhenOverLimit(t *testing.T) {
	withTempRoot(t)
	// 直接往目录里塞文件模拟超量：每张 1KB，塞到超过上限的一点点
	chunk := 1 << 10
	count := int(MaxCacheBytes/chunk) + 10
	for i := 0; i < count; i++ {
		raw := pngBytes(byte(i), chunk)
		p := filepath.Join(Dir(), Fingerprint(raw)+".png")
		if err := os.MkdirAll(Dir(), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	Evict()
	_, total := Stats()
	if total > MaxCacheBytes {
		t.Fatalf("清理后仍超上限: %d > %d", total, MaxCacheBytes)
	}
	if total == 0 {
		t.Fatal("不该把缓存清空")
	}
}
