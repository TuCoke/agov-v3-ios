package materials

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Library 的目录在创建时固定，请求间不通过修改全局目录切换租户。
type Library struct {
	strictRead bool
	dirMu      sync.RWMutex
	mu         *sync.Mutex
	dataDir    string
	tenant     string
	repository Repository
	ctx        context.Context
}

var defaultLibrary = &Library{mu: &sync.Mutex{}, dataDir: "./data/materials"}

// atomicWrite 先落临时文件再替换，避免进程中断留下半份素材或发布记录。
func atomicWrite(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".material-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func dirs() (string, string, string) { return defaultLibrary.dirs() }

// ForTenant 根据可信身份创建存储视图；散列目录避免租户标识产生路径穿越。
func ForTenant(tenant string) (*Library, error) {
	if tenant == "" {
		return nil, fmt.Errorf("缺少素材租户")
	}
	defaultLibrary.dirMu.RLock()
	root := defaultLibrary.dataDir
	repo := defaultLibrary.repository
	defaultLibrary.dirMu.RUnlock()
	return &Library{dataDir: tenantDir(root, tenant), mu: defaultLibrary.mu, tenant: tenant, repository: repo}, nil
}

// 以下兼容函数只供原单机入口和历史数据维护使用，云端请求必须绑定租户视图。
func SetDir(d string)                                         { defaultLibrary.SetDir(d) }
func ImageDir() string                                        { return defaultLibrary.ImageDir() }
func List(platform string) ([]*Material, error)               { return defaultLibrary.List(platform) }
func Get(id string) (*Material, error)                        { return defaultLibrary.Get(id) }
func Save(m *Material) (*Material, error)                     { return defaultLibrary.Save(m) }
func Delete(id string) error                                  { return defaultLibrary.Delete(id) }
func Publications() ([]Publication, error)                    { return defaultLibrary.Publications() }
func AddPublication(p Publication) error                      { return defaultLibrary.AddPublication(p) }
func SentCount() (map[string]int, map[string][]string, error) { return defaultLibrary.SentCount() }
func SaveImage(name string, data []byte) (string, error)      { return defaultLibrary.SaveImage(name, data) }

func tenantDir(root, tenant string) string {
	digest := sha256.Sum256([]byte(tenant))
	return filepath.Join(root, "tenants", hex.EncodeToString(digest[:]))
}
