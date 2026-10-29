package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"regexp"
	"time"

	"autogov1/v2/core/artifact"
)

// ArtifactBlobs 实现集群共享证据内容；密文绑定用途、租户、记录标识及内容摘要。
// 独立于元数据仓库，元数据提交报错时保留内容，通过宽限期后的孤儿回收处理。
type ArtifactBlobs struct{ DB *DB }

var artifactBlobID = regexp.MustCompile(`^ar[A-Za-z0-9_-]{16,100}$`)

type artifactBlobEnvelope struct {
	Purpose string `json:"purpose"`
	Tenant  string `json:"tenant"`
	ID      string `json:"id"`
	Digest  string `json:"digest"`
	Data    []byte `json:"data"`
}

func (d *DB) initArtifactBlobs(ctx context.Context) error {
	_, err := d.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS execution_artifact_blobs(tenant_id VARCHAR(64) NOT NULL,id VARCHAR(96) NOT NULL,byte_size BIGINT NOT NULL,created_at BIGINT NOT NULL,body LONGBLOB NOT NULL,PRIMARY KEY(tenant_id,id))`)
	if err != nil {
		return err
	}
	return d.ensureRuntimeIndex(ctx, "execution_artifact_blobs", "artifact_blob_created", "created_at,tenant_id,id")
}

func (s ArtifactBlobs) Put(ctx context.Context, tenant, id string, data []byte) error {
	if s.DB == nil || tenant == "" || len(tenant) > 64 || !artifactBlobID.MatchString(id) || len(id) > 96 || len(data) == 0 || len(data) > 16<<20 {
		return artifact.ErrInvalid
	}
	sum := sha256.Sum256(data)
	body, err := json.Marshal(artifactBlobEnvelope{"artifact_blob_v1", tenant, id, hex.EncodeToString(sum[:]), data})
	if err != nil {
		return err
	}
	sealed := SealSecret(string(body))
	if len(sealed) == 0 {
		return artifact.ErrInvalid
	}
	_, err = s.DB.db.ExecContext(ctx, `INSERT INTO execution_artifact_blobs(tenant_id,id,byte_size,created_at,body) VALUES(?,?,?,?,?)`, tenant, id, len(data), time.Now().UnixMilli(), sealed)
	return err
}

func (s ArtifactBlobs) Open(ctx context.Context, tenant, id string) (io.ReadCloser, error) {
	if s.DB == nil || tenant == "" || !artifactBlobID.MatchString(id) {
		return nil, artifact.ErrInvalid
	}
	var sealed []byte
	var size int64
	err := s.DB.db.QueryRowContext(ctx, `SELECT byte_size,body FROM execution_artifact_blobs WHERE tenant_id=? AND id=?`, tenant, id).Scan(&size, &sealed)
	if err == sql.ErrNoRows {
		return nil, artifact.ErrBlobNotFound
	}
	if err != nil {
		return nil, err
	}
	if size < 1 || size > 16<<20 || len(sealed) > 24<<20 {
		return nil, artifact.ErrInvalid
	}
	body, err := OpenSecret(sealed)
	if err != nil {
		return nil, err
	}
	var value artifactBlobEnvelope
	if json.Unmarshal([]byte(body), &value) != nil || value.Purpose != "artifact_blob_v1" || value.Tenant != tenant || value.ID != id || int64(len(value.Data)) != size {
		return nil, artifact.ErrInvalid
	}
	sum := sha256.Sum256(value.Data)
	if hex.EncodeToString(sum[:]) != value.Digest {
		return nil, artifact.ErrInvalid
	}
	return io.NopCloser(bytes.NewReader(value.Data)), nil
}

func (s ArtifactBlobs) Delete(ctx context.Context, tenant, id string) error {
	if s.DB == nil || tenant == "" || !artifactBlobID.MatchString(id) {
		return artifact.ErrInvalid
	}
	_, err := s.DB.db.ExecContext(ctx, `DELETE FROM execution_artifact_blobs WHERE tenant_id=? AND id=?`, tenant, id)
	return err
}

// SweepOrphanArtifactBlobs 只删除超过一天且没有元数据索引的预写入内容，每批至多 100 项。
func (d *DB) SweepOrphanArtifactBlobs(ctx context.Context) error {
	cutoff := time.Now().Add(-24 * time.Hour).UnixMilli()
	rows, err := d.db.QueryContext(ctx, `SELECT b.tenant_id,b.id FROM execution_artifact_blobs b WHERE b.created_at<? AND NOT EXISTS(SELECT 1 FROM execution_artifacts a WHERE a.tenant_id=b.tenant_id AND a.id=b.id) ORDER BY b.created_at,b.id LIMIT 100`, cutoff)
	if err != nil {
		return err
	}
	type ref struct{ tenant, id string }
	items := []ref{}
	for rows.Next() {
		var item ref
		if err := rows.Scan(&item.tenant, &item.id); err != nil {
			rows.Close()
			return err
		}
		items = append(items, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, item := range items {
		_, err = d.db.ExecContext(ctx, `DELETE FROM execution_artifact_blobs WHERE tenant_id=? AND id=? AND created_at<? AND NOT EXISTS(SELECT 1 FROM execution_artifacts a WHERE a.tenant_id=? AND a.id=?)`, item.tenant, item.id, cutoff, item.tenant, item.id)
		if err != nil {
			return err
		}
	}
	return nil
}
