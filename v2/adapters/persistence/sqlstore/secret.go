package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// 卡密明文的加密存储。
//
// 【为什么要存明文】:运营要把卡发给别人。原来只存 sha256,明文在发卡弹窗
// 关掉那一刻就永远没了 —— 想再给一次只能吊销重发,而对方手上那张就废了。
//
// 【为什么要加密】:这个库是公网可达的 MySQL。裸存明文的话,库一泄露
// 等于所有客户的卡全泄露。加密之后,拖走库拿到的是一堆密文,
// 而钥匙【不在库里】—— 这正是当初"库被拖走也拿不到能用的卡"那条的延续。
//
// 用 AES-256-GCM:带认证,密文被改过会解不开而不是解出垃圾。

var (
	// ErrNoSecret 这张卡没存过明文(加密存储上线之前发的老卡)。
	ErrNoSecret = errors.New("这张卡是旧版发的,没有存过明文")
	// ErrWrongKey 密文解不开 —— 十有八九是换了钥匙,或者多台服务端各用各的。
	ErrWrongKey = errors.New("这张卡是用另一把密钥加密的,当前服务端看不了")
)

var secretAEAD cipher.AEAD
var secretReaders []cipher.AEAD

// InitSecretKey 载入(或首次生成)卡密加密密钥。
//
// 找钥匙的顺序:
//  1. 环境变量 AUTOGO_V2_TOKEN_KEY(64 位十六进制 = 32 字节)
//  2. dataDir/token.key
//  3. 都没有 -> 生成一把并写进 dataDir/token.key，只记录文件位置。
//
// 【多台服务端连同一个库时必须用同一把钥匙】。这是最容易踩的坑:
// 本地和 VPS 各自生成一把,于是 A 发的卡 B 打不开,现象是"这张卡显示不了",
// 密钥不进入日志，多实例部署通过受控文件或环境配置共享。
func InitSecretKey(dataDir string) error {
	raw, from, err := loadOrCreateKey(dataDir)
	if err != nil {
		return err
	}
	block, err := aes.NewCipher(raw)
	if err != nil {
		return fmt.Errorf("密钥不可用: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	// 先完整校验解密密钥集，再替换启动期状态；无效配置不能悄悄忽略旧密钥。
	readers := []cipher.AEAD{}
	if configured := strings.TrimSpace(os.Getenv("AUTOGO_V2_TOKEN_DECRYPT_KEYS")); configured != "" {
		var values []string
		if json.Unmarshal([]byte(configured), &values) != nil || len(values) > 8 {
			return fmt.Errorf("备用解密密钥必须是最多 8 项的 JSON 数组")
		}
		seen := map[string]bool{hex.EncodeToString(raw): true}
		for _, value := range values {
			key, err := hex.DecodeString(value)
			if err != nil || len(key) != 32 {
				return fmt.Errorf("备用解密密钥格式无效")
			}
			encoded := hex.EncodeToString(key)
			if seen[encoded] {
				continue
			}
			seen[encoded] = true
			block, err := aes.NewCipher(key)
			if err != nil {
				return fmt.Errorf("备用解密密钥不可用")
			}
			reader, err := cipher.NewGCM(block)
			if err != nil {
				return fmt.Errorf("备用解密密钥不可用")
			}
			readers = append(readers, reader)
		}
	}
	secretAEAD = gcm
	secretReaders = readers
	log.Printf("  卡密加密: 已启用(密钥来自 %s)", from)
	return nil
}

func loadOrCreateKey(dataDir string) (key []byte, from string, err error) {
	if s := strings.TrimSpace(os.Getenv("AUTOGO_V2_TOKEN_KEY")); s != "" {
		b, err := hex.DecodeString(s)
		if err != nil || len(b) != 32 {
			return nil, "", fmt.Errorf("AUTOGO_V2_TOKEN_KEY 必须是 64 位十六进制(32 字节),当前长度 %d", len(s))
		}
		return b, "环境变量 AUTOGO_V2_TOKEN_KEY", nil
	}

	path := filepath.Join(dataDir, "token.key")
	if b, err := os.ReadFile(path); err == nil {
		raw, err := hex.DecodeString(strings.TrimSpace(string(b)))
		if err != nil || len(raw) != 32 {
			return nil, "", fmt.Errorf("%s 内容不是 64 位十六进制,删掉它会重新生成(但已发的卡就看不了了)", path)
		}
		return raw, path, nil
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, "", err
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, "", err
	}
	// 0600:只有属主能读。这把钥匙的价值等于全部卡密。
	if err := os.WriteFile(path, []byte(hex.EncodeToString(raw)), 0o600); err != nil {
		return nil, "", fmt.Errorf("写密钥失败: %w", err)
	}
	log.Println()
	log.Println("  已生成卡密加密密钥，密钥内容不会写入日志。")
	log.Println("    存放于:", path)
	log.Println("    【多台服务端连同一个数据库时必须用同一把】—— 否则这台发的卡,")
	log.Println("    另一台显示不出来。请通过安全渠道分发密钥文件或配置 AUTOGO_V2_TOKEN_KEY。")
	log.Println("    丢了这把钥匙 = 已发的卡再也显示不出来(但仍然能用、能吊销)。")
	log.Println()
	return raw, path, nil
}

// SealSecret 加密卡密明文。密钥没初始化就返回 nil —— 调用方按"没存明文"处理,
// 而不是让发卡整个失败:显示不了只是不方便,发不出卡是真的用不了。
func SealSecret(plain string) []byte {
	if secretAEAD == nil || plain == "" {
		return nil
	}
	nonce := make([]byte, secretAEAD.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil
	}
	// nonce 拼在密文前面,解密时切出来。GCM 的 nonce 不是秘密,但绝不能重复。
	return secretAEAD.Seal(nonce, nonce, []byte(plain), nil)
}

// OpenSecret 解密。分清三种失败,因为它们的处置完全不同:
// 没存过(老卡,只能重新生成)、没配密钥(服务端问题)、解不开(钥匙不对)。
func OpenSecret(box []byte) (string, error) {
	if len(box) == 0 {
		return "", ErrNoSecret
	}
	if secretAEAD == nil {
		return "", errors.New("服务端没有配置卡密加密密钥")
	}
	for _, reader := range append([]cipher.AEAD{secretAEAD}, secretReaders...) {
		n := reader.NonceSize()
		if len(box) <= n {
			continue
		}
		if plain, err := reader.Open(nil, box[:n], box[n:], nil); err == nil {
			return string(plain), nil
		}
	}
	return "", ErrWrongKey
}
