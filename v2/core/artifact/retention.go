package artifact

import (
	"context"
	"time"
)

type RetentionRepository interface {
	ExpiredArtifacts(context.Context, int64, int) ([]Metadata, error)
	DeleteExpiredArtifact(context.Context, Metadata, int64) error
}

// Sweep 先清理过期内容，再删除索引；删除失败保留索引供下次重试。
func (s Service) Sweep(ctx context.Context, now time.Time) (int, error) {
	repository, ok := s.Repository.(RetentionRepository)
	if !ok {
		return 0, ErrInvalid
	}
	items, err := repository.ExpiredArtifacts(ctx, now.UnixMilli(), 100)
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, item := range items {
		if err := ctx.Err(); err != nil {
			return removed, err
		}
		if err := s.Blobs.Delete(ctx, item.TenantID, item.ID); err != nil {
			return removed, err
		}
		if err := repository.DeleteExpiredArtifact(ctx, item, now.UnixMilli()); err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}
