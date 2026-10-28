// Package artifactstore 将证据保存在租户隔离的私有目录，不直接提供静态下载。
package artifactstore

import (
	"autogov1/v2/core/artifact"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

type Files struct{ Root string }

var identifier = regexp.MustCompile(`^ar[A-Za-z0-9_-]{16,100}$`)

func (f Files) path(tenant, id string) (string, error) {
	if f.Root == "" || tenant == "" || !identifier.MatchString(id) {
		return "", artifact.ErrInvalid
	}
	digest := sha256.Sum256([]byte(tenant))
	return filepath.Join(f.Root, hex.EncodeToString(digest[:]), id), nil
}
func (f Files) Put(ctx context.Context, tenant, id string, data []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	path, err := f.path(tenant, id)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		_ = os.Remove(path)
		return err
	}
	return closeErr
}
func (f Files) Open(ctx context.Context, tenant, id string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	path, err := f.path(tenant, id)
	if err != nil {
		return nil, err
	}
	return os.Open(path)
}
func (f Files) Delete(ctx context.Context, tenant, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	path, err := f.path(tenant, id)
	if err != nil {
		return err
	}
	err = os.Remove(path)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
