package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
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

// InitSecretKey 载入(或首次生成)卡密加密密钥。
//
// 找钥匙的顺序:
//  1. 环境变量 AUTOGO_TOKEN_KEY(64 位十六进制 = 32 字节)
//  2. dataDir/token.key
//  3. 都没有 -> 生成一把,写进 dataDir/token.key,并【大声打出来】
//
// 【多台服务端连同一个库时必须用同一把钥匙】。这是最容易踩的坑:
// 本地和 VPS 各自生成一把,于是 A 发的卡 B 打不开,现象是"这张卡显示不了",
// 而两边日志都很正常。所以首次生成时把钥匙原样打印出来,让人知道要拷过去。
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
	secretAEAD = gcm
	log.Printf("  卡密加密: 已启用(密钥来自 %s)", from)
	return nil
}

func loadOrCreateKey(dataDir string) (key []byte, from string, err error) {
	if s := strings.TrimSpace(os.Getenv("AUTOGO_TOKEN_KEY")); s != "" {
		b, err := hex.DecodeString(s)
		if err != nil || len(b) != 32 {
			return nil, "", fmt.Errorf("AUTOGO_TOKEN_KEY 必须是 64 位十六进制(32 字节),当前长度 %d", len(s))
		}
		return b, "环境变量 AUTOGO_TOKEN_KEY", nil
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
	log.Println("  ★ 已生成卡密加密密钥:", hex.EncodeToString(raw))
	log.Println("    存放于:", path)
	log.Println("    【多台服务端连同一个数据库时必须用同一把】—— 否则这台发的卡,")
	log.Println("    另一台显示不出来。把上面这串设成别的机器的 AUTOGO_TOKEN_KEY 即可。")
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
	n := secretAEAD.NonceSize()
	if len(box) <= n {
		return "", ErrWrongKey
	}
	plain, err := secretAEAD.Open(nil, box[:n], box[n:], nil)
	if err != nil {
		return "", ErrWrongKey
	}
	return string(plain), nil
}
