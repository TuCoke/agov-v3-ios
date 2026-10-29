package store

import (
	"autogov1/v2/core/artifact/materials"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type boundPublication struct {
	Tenant      string                `json:"tenant"`
	Publication materials.Publication `json:"publication"`
}

func decodePublication(tenant, material, platform, device string, revision int64, box []byte) (materials.Publication, error) {
	plain, err := OpenSecret(box)
	if err != nil {
		return materials.Publication{}, fmt.Errorf("发布记录解密失败")
	}
	var bound boundPublication
	if err := json.Unmarshal([]byte(plain), &bound); err != nil {
		return materials.Publication{}, err
	}
	p := bound.Publication
	if bound.Tenant != tenant || p.MaterialID != material || p.Platform != platform || p.DeviceID != device || p.Revision != revision {
		return materials.Publication{}, fmt.Errorf("发布记录身份绑定无效")
	}
	return p, nil
}
func (d *DB) MaterialPublications(ctx context.Context, tenant string) ([]materials.Publication, error) {
	if tenant == "" {
		return nil, ErrForbidden
	}
	rows, err := d.db.QueryContext(ctx, `SELECT material_id,platform,device_id,revision,body FROM material_publications WHERE tenant_id=? ORDER BY at_ms DESC LIMIT 10001`, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []materials.Publication{}
	for rows.Next() {
		if len(out) >= 10000 {
			return nil, fmt.Errorf("发布记录超过单次读取上限")
		}
		var material, platform, device string
		var revision int64
		var box []byte
		if err := rows.Scan(&material, &platform, &device, &revision, &box); err != nil {
			return nil, err
		}
		p, err := decodePublication(tenant, material, platform, device, revision, box)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
func (d *DB) PutMaterialPublication(ctx context.Context, tenant string, p materials.Publication) error {
	if len(p.RunID) > 96 || !materialID(p.MaterialID) || p.DeviceID == "" || len(p.DeviceID) > 128 || len(p.Platform) > 64 || len(p.Note) > 8192 {
		return materials.ErrInvalid
	}
	switch p.Status {
	case "pending", "done", "failed", "unknown":
	default:
		return materials.ErrInvalid
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := d.materialGuardTx(ctx, tx, tenant); err != nil {
		return err
	}
	var revision int64
	var oldBox []byte
	err = tx.QueryRowContext(ctx, `SELECT revision,body FROM material_publications WHERE tenant_id=? AND material_id=? AND platform=? AND device_id=?`, tenant, p.MaterialID, p.Platform, p.DeviceID).Scan(&revision, &oldBox)
	exists := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if exists {
		old, err := decodePublication(tenant, p.MaterialID, p.Platform, p.DeviceID, revision, oldBox)
		if err != nil {
			return err
		}
		if old.Status == p.Status && old.Note == p.Note {
			return nil
		}
		if p.Revision < 1 || p.Revision != revision {
			return materials.ErrConflict
		}
	}
	p.Revision = revision + 1
	if p.At == 0 {
		p.At = time.Now().UnixMilli()
	}
	raw, err := json.Marshal(boundPublication{tenant, p})
	if err != nil {
		return err
	}
	sealed := SealSecret(string(raw))
	if len(sealed) == 0 {
		return fmt.Errorf("发布记录加密不可用")
	}
	if exists {
		result, err := tx.ExecContext(ctx, `UPDATE material_publications SET status=?,revision=?,at_ms=?,body=? WHERE tenant_id=? AND material_id=? AND platform=? AND device_id=? AND revision=?`, p.Status, p.Revision, p.At, sealed, tenant, p.MaterialID, p.Platform, p.DeviceID, revision)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return materials.ErrConflict
		}
	} else {
		if _, err := tx.ExecContext(ctx, `INSERT INTO material_publications(tenant_id,material_id,platform,device_id,status,revision,at_ms,body) VALUES(?,?,?,?,?,?,?,?)`, tenant, p.MaterialID, p.Platform, p.DeviceID, p.Status, p.Revision, p.At, sealed); err != nil {
			return err
		}
	}
	if err := d.materialAuditTx(ctx, tx, tenant, p.MaterialID, "material", "material.publication.record", p.RunID); err != nil {
		return err
	}
	return tx.Commit()
}

// MaterialSentSummary 只统计 done，未知状态不得伪装成已发布；同一设备跨平台去重。
func (d *DB) MaterialSentSummary(ctx context.Context, tenant string) (map[string]int, map[string][]string, error) {
	if tenant == "" {
		return nil, nil, ErrForbidden
	}
	rows, err := d.db.QueryContext(ctx, `SELECT material_id,device_id FROM material_publications WHERE tenant_id=? AND status='done' GROUP BY material_id,device_id ORDER BY material_id,device_id LIMIT 100001`, tenant)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	counts := map[string]int{}
	devices := map[string][]string{}
	n := 0
	for rows.Next() {
		n++
		if n > 100000 {
			return nil, nil, fmt.Errorf("发布汇总超过单次读取上限")
		}
		var material, device string
		if err := rows.Scan(&material, &device); err != nil {
			return nil, nil, err
		}
		counts[material]++
		devices[material] = append(devices[material], device)
	}
	return counts, devices, rows.Err()
}
