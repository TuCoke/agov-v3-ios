package artifactstore

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"autogov1/v2/core/artifact"
)

type failingBlob struct {
	err   error
	reads int
}

func (s *failingBlob) Put(context.Context, string, string, []byte) error { return s.err }
func (s *failingBlob) Open(context.Context, string, string) (io.ReadCloser, error) {
	s.reads++
	if s.err != nil {
		return nil, s.err
	}
	return io.NopCloser(bytes.NewBufferString("旧证据")), nil
}
func (s *failingBlob) Delete(context.Context, string, string) error { return s.err }

func TestSharedArtifactFallsBackOnlyOnMissing(t *testing.T) {
	primary := &failingBlob{err: errors.New("数据库故障")}
	legacy := &failingBlob{}
	store := SharedWithLegacy{Primary: primary, Legacy: legacy}
	if _, err := store.Open(context.Background(), "tenant", "id"); err == nil || legacy.reads != 0 {
		t.Fatal("数据库故障不能读取旧文件掩盖错误")
	}
	primary.err = artifact.ErrInvalid
	if _, err := store.Open(context.Background(), "tenant", "id"); err == nil || legacy.reads != 0 {
		t.Fatal("损坏密文不能回退")
	}
	primary.err = artifact.ErrBlobNotFound
	reader, err := store.Open(context.Background(), "tenant", "id")
	if err != nil || legacy.reads != 1 {
		t.Fatalf("旧文件兼容读取失败: %v", err)
	}
	reader.Close()
}
