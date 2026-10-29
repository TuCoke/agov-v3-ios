package store

import (
	"autogov1/v2/core/artifact/materials"
	"autogov1/v2/core/operation"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type boundMaterial struct {
	Tenant   string             `json:"tenant"`
	Material materials.Material `json:"material"`
}

func (d *DB) initMaterials(ctx context.Context) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS material_guards(tenant_id VARCHAR(64) PRIMARY KEY,version BIGINT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS material_items(tenant_id VARCHAR(64) NOT NULL,id VARCHAR(96) NOT NULL,revision BIGINT NOT NULL,created_at BIGINT NOT NULL,updated_at BIGINT NOT NULL,body LONGBLOB NOT NULL,PRIMARY KEY(tenant_id,id))`,
		`CREATE TABLE IF NOT EXISTS material_images(tenant_id VARCHAR(64) NOT NULL,name VARCHAR(96) NOT NULL,size_bytes BIGINT NOT NULL,created_at BIGINT NOT NULL,body LONGBLOB NOT NULL,PRIMARY KEY(tenant_id,name))`,
		`CREATE TABLE IF NOT EXISTS material_publications(tenant_id VARCHAR(64) NOT NULL,material_id VARCHAR(96) NOT NULL,platform VARCHAR(64) NOT NULL,device_id VARCHAR(128) NOT NULL,status VARCHAR(24) NOT NULL,revision BIGINT NOT NULL,at_ms BIGINT NOT NULL,body LONGBLOB NOT NULL,PRIMARY KEY(tenant_id,material_id,platform,device_id))`,
	}
	for _, statement := range statements {
		if _, err := d.db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	if err := d.ensureRuntimeColumn(ctx, "material_publications", "status", "VARCHAR(24) NOT NULL DEFAULT 'unknown'"); err != nil {
		return err
	}
	if err := d.ensureRuntimeIndex(ctx, "material_publications", "material_publication_summary", "tenant_id,status,material_id,device_id"); err != nil {
		return err
	}
	return d.ensureRuntimeIndex(ctx, "material_items", "material_item_history", "tenant_id,created_at,id")
}

// materialGuardTx 只锁当前租户的素材写事务，避免跨实例丢失更新。
func (d *DB) materialGuardTx(ctx context.Context, tx *sql.Tx, tenant string) error {
	if p, ok := operation.PrincipalFromContext(ctx); ok && p.TenantID != tenant {
		return ErrForbidden
	}
	if tenant == "" || len(tenant) > 64 {
		return ErrForbidden
	}
	var status string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM tenants WHERE id=?`, tenant).Scan(&status); err != nil {
		return err
	}
	if status != "active" {
		return ErrForbidden
	}
	statement := `INSERT INTO material_guards(tenant_id,version) VALUES(?,0) ON CONFLICT(tenant_id) DO NOTHING`
	if d.driver == "mysql" {
		statement = `INSERT INTO material_guards(tenant_id,version) VALUES(?,0) ON DUPLICATE KEY UPDATE version=version`
	}
	if _, err := tx.ExecContext(ctx, statement, tenant); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE material_guards SET version=version+1 WHERE tenant_id=?`, tenant)
	return err
}

func materialID(id string) bool {
	return id != "" && len(id) <= 96 && !strings.ContainsAny(id, "/\\:\x00\r\n") && id != "." && id != ".."
}

func decodeMaterial(tenant, id string, revision int64, box []byte) (*materials.Material, error) {
	plain, err := OpenSecret(box)
	if err != nil {
		return nil, fmt.Errorf("素材解密失败")
	}
	var bound boundMaterial
	if err := json.Unmarshal([]byte(plain), &bound); err != nil {
		return nil, err
	}
	m := bound.Material
	if bound.Tenant != tenant || m.Owner != tenant || m.ID != id || m.Revision != revision {
		return nil, fmt.Errorf("素材身份绑定无效")
	}
	return &m, nil
}

func (d *DB) GetMaterial(ctx context.Context, tenant, id string) (*materials.Material, error) {
	if tenant == "" || !materialID(id) {
		return nil, materials.ErrInvalid
	}
	var box []byte
	var revision int64
	if err := d.db.QueryRowContext(ctx, `SELECT revision,body FROM material_items WHERE tenant_id=? AND id=?`, tenant, id).Scan(&revision, &box); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, materials.ErrNotFound
		}
		return nil, err
	}
	return decodeMaterial(tenant, id, revision, box)
}

func (d *DB) ListMaterials(ctx context.Context, tenant, platform string) ([]*materials.Material, error) {
	if tenant == "" {
		return nil, ErrForbidden
	}
	rows, err := d.db.QueryContext(ctx, `SELECT id,revision,body FROM material_items WHERE tenant_id=? ORDER BY created_at DESC,id DESC LIMIT 10001`, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*materials.Material{}
	count := 0
	for rows.Next() {
		count++
		if count > 10000 {
			return nil, fmt.Errorf("素材列表超过单次读取上限")
		}
		var id string
		var revision int64
		var box []byte
		if err := rows.Scan(&id, &revision, &box); err != nil {
			return nil, err
		}
		m, err := decodeMaterial(tenant, id, revision, box)
		if err != nil {
			return nil, err
		}
		include := platform == ""
		for _, p := range m.Platforms {
			if p == platform {
				include = true
			}
		}
		if include {
			out = append(out, m)
		}
	}
	return out, rows.Err()
}

// SaveMaterial 使用版本比较交换；缺少版本的旧页面不能覆盖他人已经保存的修改。
func (d *DB) SaveMaterial(ctx context.Context, tenant string, input *materials.Material, createOnly bool) (*materials.Material, bool, error) {
	if input == nil || strings.TrimSpace(input.Title) == "" || len(input.Platforms) == 0 || len(input.Platforms) > 32 || len(input.Images) > 100 {
		return nil, false, materials.ErrInvalid
	}
	m := *input
	if m.ID == "" {
		m.ID = "m" + rand.Text()
	}
	if !materialID(m.ID) {
		return nil, false, materials.ErrInvalid
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()
	if err := d.materialGuardTx(ctx, tx, tenant); err != nil {
		return nil, false, err
	}
	var oldRevision, created int64
	var oldBox []byte
	err = tx.QueryRowContext(ctx, `SELECT revision,created_at,body FROM material_items WHERE tenant_id=? AND id=?`, tenant, m.ID).Scan(&oldRevision, &created, &oldBox)
	exists := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, false, err
	}
	if exists && createOnly {
		previous, err := decodeMaterial(tenant, m.ID, oldRevision, oldBox)
		return previous, false, err
	}
	if exists && (m.Revision < 1 || m.Revision != oldRevision) {
		return nil, false, materials.ErrConflict
	}
	if !exists && !createOnly && input.ID != "" {
		return nil, false, materials.ErrNotFound
	}
	if !exists {
		var count int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM material_items WHERE tenant_id=?`, tenant).Scan(&count); err != nil {
			return nil, false, err
		}
		if count >= 10000 {
			return nil, false, materials.ErrQuota
		}
		created = time.Now().UnixMilli()
		if createOnly && m.Created > 0 {
			created = m.Created
		}
	}
	for _, image := range m.Images {
		if !strings.HasPrefix(image, "/materials/img/") {
			return nil, false, fmt.Errorf("素材只能引用本租户已保存的图片")
		}
		name := strings.TrimPrefix(image, "/materials/img/")
		if !materialID(name) {
			return nil, false, materials.ErrInvalid
		}
		var count int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM material_images WHERE tenant_id=? AND name=?`, tenant, name).Scan(&count); err != nil {
			return nil, false, err
		}
		if count != 1 {
			return nil, false, fmt.Errorf("素材图片不存在或不属于当前租户")
		}
	}
	m.Owner = tenant
	m.Revision = oldRevision + 1
	m.Created = created
	m.Updated = time.Now().UnixMilli()
	raw, err := json.Marshal(boundMaterial{tenant, m})
	if err != nil {
		return nil, false, err
	}
	if len(raw) > 1<<20 {
		return nil, false, materials.ErrInvalid
	}
	var storedBytes int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(LENGTH(body)),0) FROM material_items WHERE tenant_id=?`, tenant).Scan(&storedBytes); err != nil {
		return nil, false, err
	}
	if storedBytes-int64(len(oldBox))+int64(len(raw))+64 > 64<<20 {
		return nil, false, materials.ErrQuota
	}
	sealed := SealSecret(string(raw))
	if len(sealed) == 0 {
		return nil, false, fmt.Errorf("素材加密不可用")
	}
	if exists {
		result, err := tx.ExecContext(ctx, `UPDATE material_items SET revision=?,updated_at=?,body=? WHERE tenant_id=? AND id=? AND revision=?`, m.Revision, m.Updated, sealed, tenant, m.ID, oldRevision)
		if err != nil {
			return nil, false, err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return nil, false, err
		}
		if n != 1 {
			return nil, false, materials.ErrConflict
		}
	} else {
		if _, err := tx.ExecContext(ctx, `INSERT INTO material_items(tenant_id,id,revision,created_at,updated_at,body) VALUES(?,?,?,?,?,?)`, tenant, m.ID, m.Revision, m.Created, m.Updated, sealed); err != nil {
			return nil, false, err
		}
	}
	action := "material.create"
	if exists {
		action = "material.update"
	}
	if err := d.materialAuditTx(ctx, tx, tenant, m.ID, "material", action, ""); err != nil {
		return nil, false, err
	}
	if err := tx.Commit(); err != nil {
		return nil, false, err
	}
	return &m, !exists, nil
}

// DeleteMaterial 只删除当前版本的元数据，图片保留供已预约运行继续下载，避免破坏现场。
func (d *DB) DeleteMaterial(ctx context.Context, tenant, id string, revision int64) error {
	if !materialID(id) || revision < 1 {
		return materials.ErrConflict
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := d.materialGuardTx(ctx, tx, tenant); err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `DELETE FROM material_items WHERE tenant_id=? AND id=? AND revision=?`, tenant, id, revision)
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
	// 发布事实不能随素材删除而抹掉。
	if err := d.materialAuditTx(ctx, tx, tenant, id, "material", "material.delete", ""); err != nil {
		return err
	}
	return tx.Commit()
}
