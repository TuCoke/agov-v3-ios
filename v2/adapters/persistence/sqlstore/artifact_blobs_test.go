package store

import (
	"context"
	"errors"
	"io"
	"testing"

	"autogov1/v2/core/artifact"
)

// 多实例证据和密文绑定断言只编写，不在本轮执行。
func TestArtifactBlobsSharedAndTenantBound(t *testing.T) {
	first, second := materialStores(t)
	left, right := ArtifactBlobs{DB: first}, ArtifactBlobs{DB: second}
	ctx := context.Background()
	id := "arABCDEFGHIJKLMNOPQRSTUVWX"
	if err := left.Put(ctx, "materials-a", id, []byte("证据内容")); err != nil {
		t.Fatal(err)
	}
	reader, err := right.Open(ctx, "materials-a", id)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(reader)
	reader.Close()
	if err != nil || string(body) != "证据内容" {
		t.Fatalf("共享读取失败: %s %v", body, err)
	}
	if _, err := right.Open(ctx, "materials-b", id); !errors.Is(err, artifact.ErrBlobNotFound) {
		t.Fatalf("跨租户访问未拒绝: %v", err)
	}
	if err := left.Put(ctx, "materials-a", id, []byte("覆盖")); err == nil {
		t.Fatal("不能覆盖已存证据")
	}
	// 即使有人复制密文到其他租户行，读取仍必须检查加密信封绑定。
	if _, err := first.db.ExecContext(ctx, `INSERT INTO execution_artifact_blobs(tenant_id,id,byte_size,created_at,body) SELECT ?,id,byte_size,created_at,body FROM execution_artifact_blobs WHERE tenant_id=? AND id=?`, "materials-b", "materials-a", id); err != nil {
		t.Fatal(err)
	}
	if _, err := right.Open(ctx, "materials-b", id); !errors.Is(err, artifact.ErrInvalid) {
		t.Fatalf("密文换租户未拒绝: %v", err)
	}
}
