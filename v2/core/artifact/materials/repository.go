package materials

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var ErrConflict = errors.New("素材已被其他操作修改，请刷新后重试")
var ErrNotFound = errors.New("素材不存在")
var ErrInvalid = errors.New("素材参数无效")
var ErrQuota = errors.New("素材存储容量已满")

type Image struct {
	Name        string
	ContentType string
	Data        []byte
	ModifiedAt  int64
}

// Repository 由云端注入共享存储，核心库不依赖 SQL 或具体对象存储。
type Repository interface {
	ListMaterials(context.Context, string, string) ([]*Material, error)
	GetMaterial(context.Context, string, string) (*Material, error)
	SaveMaterial(context.Context, string, *Material, bool) (*Material, bool, error)
	DeleteMaterial(context.Context, string, string, int64) error
	MaterialPublications(context.Context, string) ([]Publication, error)
	PutMaterialPublication(context.Context, string, Publication) error
	SaveMaterialImage(context.Context, string, string, []byte) (string, error)
	ReadMaterialImage(context.Context, string, string) (Image, error)
}

// UseRepository 仅在程序装配阶段调用；请求通过租户视图捕获同一个仓库。
func UseRepository(repo Repository) {
	defaultLibrary.dirMu.Lock()
	defer defaultLibrary.dirMu.Unlock()
	defaultLibrary.repository = repo
}

func ForTenantContext(ctx context.Context, tenant string) (*Library, error) {
	l, err := ForTenant(tenant)
	if err != nil {
		return nil, err
	}
	l.ctx = ctx
	return l, nil
}

// FileLibrary 仅用于显式读取旧文件及迁移，不会因云端仓库故障而自动回落。
func FileLibrary(root, tenant string) (*Library, error) {
	if tenant == "" || root == "" {
		return nil, ErrInvalid
	}
	return &Library{dataDir: tenantDir(root, tenant), mu: defaultLibrary.mu, tenant: tenant, strictRead: true}, nil
}

func (l *Library) callContext() (context.Context, context.CancelFunc) {
	parent := l.ctx
	if parent == nil {
		parent = context.Background()
	}
	return context.WithTimeout(parent, 15*time.Second)
}

func (l *Library) DeleteRevision(id string, revision int64) error {
	if l.repository == nil {
		return l.Delete(id)
	}
	ctx, cancel := l.callContext()
	defer cancel()
	return l.repository.DeleteMaterial(ctx, l.tenant, id, revision)
}

func (l *Library) ReadImage(name string) (Image, error) {
	if name == "" || strings.ContainsAny(name, "/\\:\x00") || name == "." || name == ".." {
		return Image{}, ErrInvalid
	}
	if l.repository != nil {
		ctx, cancel := l.callContext()
		defer cancel()
		return l.repository.ReadMaterialImage(ctx, l.tenant, name)
	}
	full := filepath.Join(l.ImageDir(), name)
	info, err := os.Stat(full)
	if err != nil {
		return Image{}, err
	}
	if !info.Mode().IsRegular() || info.Size() > 10<<20 {
		return Image{}, fmt.Errorf("图片大小或类型无效")
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return Image{}, err
	}
	return Image{Name: name, Data: data, ModifiedAt: info.ModTime().UnixMilli()}, nil
}

// PublicationSummaryRepository 让共享仓库直接汇总已确认发布，避免为列表加载全部历史正文。
type PublicationSummaryRepository interface {
	MaterialSentSummary(context.Context, string) (map[string]int, map[string][]string, error)
}
