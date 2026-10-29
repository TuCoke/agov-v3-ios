package store

import (
	"context"
	"fmt"
	"strings"
)

// SecretRotationReport 只包含数量，不输出表中身份、密文、明文或密钥。
type SecretRotationReport struct {
	ScanComplete  bool `json:"scanComplete"`
	Scanned       int  `json:"scanned"`
	Current       int  `json:"current"`
	NeedsRotation int  `json:"needsRotation"`
	Rotated       int  `json:"rotated"`
	Conflicts     int  `json:"conflicts"`
	Unreadable    int  `json:"unreadable"`
}

type secretColumn struct {
	table, column string
	keys          []string
}

// 列名来自编译期固定清单，禁止从 HTTP、环境变量或命令行拼接任意表名。
var secretColumns = []secretColumn{
	{"verification_jobs", "body", []string{"tenant_id", "id"}},
	{"workflow_checkpoints", "body", []string{"tenant_id", "run_id"}},
	{"execution_artifact_blobs", "body", []string{"tenant_id", "id"}},
	{"material_items", "body", []string{"tenant_id", "id"}},
	{"material_images", "body", []string{"tenant_id", "name"}},
	{"material_publications", "body", []string{"tenant_id", "material_id", "platform", "device_id"}},
	{"runtime_logs", "body", []string{"tenant_id", "id"}},
	{"tokens", "secret", []string{"key_hash"}},
	{"llm_models", "api_key", []string{"id"}},
	{"integration_credentials", "body", []string{"tenant_id", "ref"}},
	{"execution_run_snapshots", "body", []string{"tenant_id", "run_id"}},
	{"operation_outputs", "body", []string{"tenant_id", "operation_id"}},
	{"schedules", "body", []string{"tenant_id", "id"}},
	{"workflow_waits", "body", []string{"tenant_id", "id"}},
	{"execution_verifications", "body", []string{"tenant_id", "run_id", "version"}},
	{"execution_dispatches", "body", []string{"tenant_id", "run_id"}},
}

// RotateSecrets 可以先只读扫描；apply 时通过旧密文的比较交换避免覆盖并发业务更新。
// 完成滚动切换后应再次只读扫描，确认 NeedsRotation/Unreadable/Conflicts 都为 0 再移除旧密钥。
func (d *DB) RotateSecrets(ctx context.Context, apply bool, maxUpdates int) (SecretRotationReport, error) {
	report := SecretRotationReport{}
	if secretAEAD == nil {
		return report, fmt.Errorf("主密钥未初始化")
	}
	if maxUpdates < 1 || maxUpdates > 100000 {
		return report, fmt.Errorf("轮换批次上限无效")
	}
	for _, target := range secretColumns {
		var after []string
		for {
			if err := ctx.Err(); err != nil {
				return report, err
			}
			where := target.column + ` IS NOT NULL AND LENGTH(` + target.column + `)>0`
			args := []any{}
			if len(after) > 0 {
				parts := []string{}
				for i, key := range target.keys {
					prefix := []string{}
					for j := 0; j < i; j++ {
						prefix = append(prefix, target.keys[j]+`=?`)
						args = append(args, after[j])
					}
					prefix = append(prefix, key+`>?`)
					args = append(args, after[i])
					parts = append(parts, `(`+strings.Join(prefix, ` AND `)+`)`)
				}
				where += ` AND (` + strings.Join(parts, ` OR `) + `)`
			}
			batchLimit := "100"
			if target.table == "material_images" || target.table == "execution_artifact_blobs" {
				batchLimit = "1"
			}
			query := `SELECT ` + strings.Join(target.keys, ",") + `,` + target.column + ` FROM ` + target.table + ` WHERE ` + where + ` ORDER BY ` + strings.Join(target.keys, ",") + ` LIMIT ` + batchLimit
			rows, err := d.db.QueryContext(ctx, query, args...)
			if err != nil {
				return report, fmt.Errorf("密文轮换清单读取失败: %s", target.table)
			}
			type item struct {
				keys []string
				body []byte
			}
			items := []item{}
			for rows.Next() {
				value := item{keys: make([]string, len(target.keys))}
				dest := []any{}
				for i := range value.keys {
					dest = append(dest, &value.keys[i])
				}
				dest = append(dest, &value.body)
				if err := rows.Scan(dest...); err != nil {
					rows.Close()
					return report, fmt.Errorf("密文轮换清单解析失败")
				}
				items = append(items, value)
			}
			err = rows.Err()
			rows.Close()
			if err != nil {
				return report, fmt.Errorf("密文轮换读取中断")
			}
			if len(items) == 0 {
				break
			}
			for _, value := range items {
				if err := ctx.Err(); err != nil {
					return report, err
				}
				report.Scanned++
				n := secretAEAD.NonceSize()
				if len(value.body) > n {
					if _, err := secretAEAD.Open(nil, value.body[:n], value.body[n:], nil); err == nil {
						report.Current++
						continue
					}
				}
				plain, err := OpenSecret(value.body)
				if err != nil {
					report.Unreadable++
					continue
				}
				report.NeedsRotation++
				if !apply {
					continue
				}
				sealed := SealSecret(plain)
				if len(sealed) == 0 {
					return report, fmt.Errorf("新密文生成失败")
				}
				conditions := []string{}
				args := []any{sealed}
				for i, key := range target.keys {
					conditions = append(conditions, key+`=?`)
					args = append(args, value.keys[i])
				}
				conditions = append(conditions, target.column+`=?`)
				args = append(args, value.body)
				result, err := d.db.ExecContext(ctx, `UPDATE `+target.table+` SET `+target.column+`=? WHERE `+strings.Join(conditions, ` AND `), args...)
				if err != nil {
					return report, fmt.Errorf("密文更新失败: %s", target.table)
				}
				changed, err := result.RowsAffected()
				if err != nil {
					return report, err
				}
				if changed == 1 {
					report.Rotated++
				} else {
					report.Conflicts++
				}
				if report.Rotated >= maxUpdates {
					return report, nil
				}
			}
			after = items[len(items)-1].keys
		}
	}
	report.ScanComplete = true
	return report, nil
}
