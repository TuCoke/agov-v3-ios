package artifact

import (
	"context"
	"errors"
	"io"
	"testing"
)

type ambiguousRepository struct{}

func (ambiguousRepository) SaveArtifact(context.Context, Metadata) error {
	return errors.New("提交响应丢失，结果未知")
}
func (ambiguousRepository) GetArtifact(context.Context, string, string) (Metadata, error) {
	return Metadata{}, ErrInvalid
}
func (ambiguousRepository) RunArtifacts(context.Context, string, string) ([]Metadata, error) {
	return nil, nil
}

type preservingBlobs struct{ written, deleted bool }

func (s *preservingBlobs) Put(context.Context, string, string, []byte) error {
	s.written = true
	return nil
}
func (s *preservingBlobs) Open(context.Context, string, string) (io.ReadCloser, error) {
	return nil, ErrBlobNotFound
}
func (s *preservingBlobs) Delete(context.Context, string, string) error { s.deleted = true; return nil }

// 数据库提交响应丢失时，不能通过删除内容把未知提交变成确定的数据丢失。
func TestArtifactPreservesContentOnAmbiguousCommit(t *testing.T) {
	blobs := &preservingBlobs{}
	service := Service{Repository: ambiguousRepository{}, Blobs: blobs}
	_, err := service.Save(context.Background(), Metadata{TenantID: "tenant", ActorID: "actor", RunID: "run", DeviceID: "device", MediaType: "text/plain"}, []byte("证据"))
	if err == nil || !blobs.written || blobs.deleted {
		t.Fatalf("提交未知时应保留已写内容: written=%v deleted=%v err=%v", blobs.written, blobs.deleted, err)
	}
}
