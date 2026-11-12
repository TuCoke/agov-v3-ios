package iosremote

import (
	"autogov1/v2/agent/kernel"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// legacyJournalOwner 只用于把已经存在的旧目录绑定到经核对的原设备，不自动猜测当前设备。
type legacyJournalOwner struct {
	Server   string `json:"server"`
	DeviceID string `json:"deviceId"`
}

func scopedJournalDir(root, server, device string) string {
	sum := sha256.Sum256([]byte(server + "\x00" + device))
	return filepath.Join(root, "journals", hex.EncodeToString(sum[:]))
}
func openDeviceJournal(cfg Config, device string) (*kernel.Journal, error) {
	if device == "" {
		return nil, fmt.Errorf("缺少日志归属设备")
	}
	legacy := filepath.Join(cfg.DataDir, "journal")
	items, err := os.ReadDir(legacy)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if len(items) > 0 {
		// 不能清空或降低旧高水位，否则迟到写入可能重新获得执行机会。
		body, err := os.ReadFile(filepath.Join(cfg.DataDir, "legacy-journal-owner.json"))
		if err != nil {
			return nil, fmt.Errorf("旧执行日志尚未核对归属，拒绝自动迁移: %w", err)
		}
		var owner legacyJournalOwner
		if json.Unmarshal(body, &owner) != nil || owner.Server == "" || owner.DeviceID == "" {
			return nil, fmt.Errorf("旧执行日志归属记录无效")
		}
		if owner.Server == cfg.Server && owner.DeviceID == device {
			return kernel.Open(legacy)
		}
	}
	return kernel.Open(scopedJournalDir(cfg.DataDir, cfg.Server, device))
}
