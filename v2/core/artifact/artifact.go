// Package artifact 管理截图、回执等执行证据，内容存储由适配器实现。
package artifact

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"time"
)

var ErrInvalid = errors.New("执行证据无效或不可访问")
var ErrBlobNotFound = errors.New("共享证据内容不存在")

type Metadata struct {
	ID        string `json:"id"`
	TenantID  string `json:"-"`
	ActorID   string `json:"actorId"`
	RunID     string `json:"runId"`
	DeviceID  string `json:"deviceId"`
	MediaType string `json:"mediaType"`
	SHA256    string `json:"sha256"`
	Size      int64  `json:"size"`
	CreatedAt int64  `json:"createdAt"`
	ExpiresAt int64  `json:"expiresAt"`
}
type Repository interface {
	SaveArtifact(context.Context, Metadata) error
	GetArtifact(context.Context, string, string) (Metadata, error)
	RunArtifacts(context.Context, string, string) ([]Metadata, error)
}
type BlobStore interface {
	Put(context.Context, string, string, []byte) error
	Open(context.Context, string, string) (io.ReadCloser, error)
	Delete(context.Context, string, string) error
}
type Service struct {
	Repository Repository
	Blobs      BlobStore
}

func (s Service) Save(ctx context.Context, metadata Metadata, body []byte) (Metadata, error) {
	if metadata.TenantID == "" || metadata.ActorID == "" || metadata.RunID == "" || metadata.DeviceID == "" || len(body) == 0 || len(body) > 16<<20 {
		return Metadata{}, ErrInvalid
	}
	switch metadata.MediaType {
	case "image/png", "image/jpeg", "application/json", "text/plain":
	default:
		return Metadata{}, ErrInvalid
	}
	metadata.ID = "ar" + rand.Text()
	metadata.Size = int64(len(body))
	metadata.CreatedAt = time.Now().UnixMilli()
	metadata.ExpiresAt = time.Now().Add(7 * 24 * time.Hour).UnixMilli()
	hash := sha256.Sum256(body)
	metadata.SHA256 = hex.EncodeToString(hash[:])
	if err := s.Blobs.Put(ctx, metadata.TenantID, metadata.ID, body); err != nil {
		return Metadata{}, err
	}
	if err := s.Repository.SaveArtifact(ctx, metadata); err != nil {
		// 提交报错不证明事务未提交，立即删除内容可能破坏已落库的证据。
		// 共享后端通过宽限期后的孤儿回收处理真正未提交项；文件后端需保留待维护。
		return Metadata{}, err
	}
	return metadata, nil
}
