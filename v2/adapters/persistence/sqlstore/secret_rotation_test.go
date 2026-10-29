package store

import (
	"encoding/json"
	"strings"
	"testing"
)

// 本轮仅编写密钥轮换兼容性断言，不执行测试。
func TestKeyRingReadsOldKeyAndWritesOnlyCurrent(t *testing.T) {
	previous, readers := secretAEAD, secretReaders
	t.Cleanup(func() { secretAEAD = previous; secretReaders = readers })
	oldKey, newKey := strings.Repeat("11", 32), strings.Repeat("22", 32)
	t.Setenv("AUTOGO_V2_TOKEN_KEY", oldKey)
	t.Setenv("AUTOGO_V2_TOKEN_DECRYPT_KEYS", "")
	if err := InitSecretKey(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	oldCipher := SealSecret("私有引用内容")
	oldWriter := secretAEAD
	encoded, _ := json.Marshal([]string{oldKey})
	t.Setenv("AUTOGO_V2_TOKEN_KEY", newKey)
	t.Setenv("AUTOGO_V2_TOKEN_DECRYPT_KEYS", string(encoded))
	if err := InitSecretKey(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if plain, err := OpenSecret(oldCipher); err != nil || plain != "私有引用内容" {
		t.Fatal("新配置不能读取历史密文")
	}
	newCipher := SealSecret("新写入内容")
	n := oldWriter.NonceSize()
	if _, err := oldWriter.Open(nil, newCipher[:n], newCipher[n:], nil); err == nil {
		t.Fatal("写入仍使用旧密钥")
	}
	t.Setenv("AUTOGO_V2_TOKEN_DECRYPT_KEYS", "")
	if err := InitSecretKey(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenSecret(oldCipher); err == nil {
		t.Fatal("移除兼容密钥后仍读取到旧密文")
	}
}
