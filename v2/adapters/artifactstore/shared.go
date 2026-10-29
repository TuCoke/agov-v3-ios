package artifactstore

import (
	"context"
	"errors"
	"io"

	"autogov1/v2/core/artifact"
)

// SharedWithLegacy 把新内容写入共享后端，旧文件只作迁移兼容读取。
// 仅“共享内容不存在”允许读取旧文件，数据库故障或摘要损坏不能触发回退。
type SharedWithLegacy struct {
	Primary artifact.BlobStore
	Legacy  artifact.BlobStore
}

func (s SharedWithLegacy) Put(ctx context.Context, tenant, id string, data []byte) error {
	return s.Primary.Put(ctx, tenant, id, data)
}
func (s SharedWithLegacy) Open(ctx context.Context, tenant, id string) (io.ReadCloser, error) {
	reader, err := s.Primary.Open(ctx, tenant, id)
	if errors.Is(err, artifact.ErrBlobNotFound) && s.Legacy != nil {
		return s.Legacy.Open(ctx, tenant, id)
	}
	return reader, err
}
func (s SharedWithLegacy) Delete(ctx context.Context, tenant, id string) error {
	if err := s.Primary.Delete(ctx, tenant, id); err != nil {
		return err
	}
	if s.Legacy != nil {
		return s.Legacy.Delete(ctx, tenant, id)
	}
	return nil
}
