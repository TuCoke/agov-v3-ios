package store

import (
	"autogov1/v2/core/artifact/materials"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type boundMaterialImage struct {
	Tenant      string `json:"tenant"`
	Name        string `json:"name"`
	ContentType string `json:"contentType"`
	Data        []byte `json:"data"`
}

// SaveMaterialImage 使用内容寻址和租户内唯一约束，多个实例上传同一图片不会互相覆盖。
func (d *DB) SaveMaterialImage(ctx context.Context, tenant, name string, data []byte) (string, error) {
	if len(data) == 0 || len(data) > 10<<20 {
		return "", fmt.Errorf("%w: 单张图片必须大于 0 且不超过 10 MiB", materials.ErrInvalid)
	}
	contentType := http.DetectContentType(data)
	ext := ""
	switch contentType {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	case "image/gif":
		ext = ".gif"
	case "image/webp":
		ext = ".webp"
	default:
		return "", fmt.Errorf("%w: 仅支持 JPEG、PNG、GIF、WebP 图片", materials.ErrInvalid)
	}
	digest := sha256.Sum256(data)
	name = hex.EncodeToString(digest[:]) + ext
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if err := d.materialGuardTx(ctx, tx, tenant); err != nil {
		return "", err
	}
	var existing int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM material_images WHERE tenant_id=? AND name=?`, tenant, name).Scan(&existing); err != nil {
		return "", err
	}
	if existing > 0 {
		return "/materials/img/" + name, nil
	}
	var used int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(size_bytes),0) FROM material_images WHERE tenant_id=?`, tenant).Scan(&used); err != nil {
		return "", err
	}
	if used+int64(len(data)) > 512<<20 {
		return "", materials.ErrQuota
	}
	raw, err := json.Marshal(boundMaterialImage{tenant, name, contentType, data})
	if err != nil {
		return "", err
	}
	sealed := SealSecret(string(raw))
	if len(sealed) == 0 {
		return "", fmt.Errorf("图片加密不可用")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO material_images(tenant_id,name,size_bytes,created_at,body) VALUES(?,?,?,?,?)`, tenant, name, len(data), time.Now().UnixMilli(), sealed); err != nil {
		return "", err
	}
	if err := d.materialAuditTx(ctx, tx, tenant, name, "material_image", "material.image.upload", ""); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return "/materials/img/" + name, nil
}

func (d *DB) ReadMaterialImage(ctx context.Context, tenant, name string) (materials.Image, error) {
	if tenant == "" || !materialID(name) {
		return materials.Image{}, materials.ErrInvalid
	}
	var created int64
	var box []byte
	if err := d.db.QueryRowContext(ctx, `SELECT created_at,body FROM material_images WHERE tenant_id=? AND name=?`, tenant, name).Scan(&created, &box); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return materials.Image{}, materials.ErrNotFound
		}
		return materials.Image{}, err
	}
	plain, err := OpenSecret(box)
	if err != nil {
		return materials.Image{}, fmt.Errorf("图片解密失败")
	}
	var bound boundMaterialImage
	if err := json.Unmarshal([]byte(plain), &bound); err != nil {
		return materials.Image{}, err
	}
	if bound.Tenant != tenant || bound.Name != name {
		return materials.Image{}, fmt.Errorf("图片身份绑定无效")
	}
	digest := sha256.Sum256(bound.Data)
	expected := hex.EncodeToString(digest[:])
	if len(name) < 64 || name[:64] != expected || http.DetectContentType(bound.Data) != bound.ContentType {
		return materials.Image{}, fmt.Errorf("图片内容校验失败")
	}
	return materials.Image{Name: name, ContentType: bound.ContentType, Data: bound.Data, ModifiedAt: created}, nil
}
