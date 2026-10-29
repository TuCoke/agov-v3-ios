// Package materials —— 素材库:内容(文案 + 图 + 标签)与发布记录。
//
// 设计要点:
//   - 素材【平台无关】。Platforms 只标记"这条能投哪些平台",不是归属;
//     各平台的图片比例、文案长度等差异归 flows 处理。这样加平台不动素材库,
//     也不会同一条内容在库里存好几份。
//   - Publication(发布记录)比素材本身更关键:一台设备 = 一个账号,
//     必须能回答"这条素材发过哪个账号",否则重复投放是迟早的事 ——
//     那是最明显的机器特征。浏览器方案(social-auto-upload 那类)普遍不做这个,
//     因为它们是"我的一条内容发到多个平台",跨平台互不相通;我们是"一条素材发给
//     同平台的多个账号",场景不同。
//   - 云端注入共享仓库；文件实现保留给旧数据读取和显式迁移，不能故障降级。
package materials

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"time"
)

// Material 一条素材。
type Material struct {
	Revision  int64    `json:"revision,omitempty"`
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Body      string   `json:"body,omitempty"`
	Tags      []string `json:"tags,omitempty"`
	Platforms []string `json:"platforms"`        // 适用平台 key:xhs/douyin/xianyu/kuaishou
	Images    []string `json:"images,omitempty"` // 相对 URL,如 /materials/img/xxx.jpg
	// Cover 主图在 Images 里的下标(默认 0 = 第一张)。小红书拿第一张当封面,
	// 用户要能直接指定哪张是封面,而不是靠反复调整上传顺序去凑。
	Cover int `json:"cover,omitempty"`

	// Extras 商品属性 —— 内容之外、发布时还得填的那些字段(价格/成色/库存/发货方式…)。
	//
	// 【为什么不是给闲鱼加一组专用字段】小红书发的是「内容」,闲鱼发的是「商品」,
	// 而商品属性不是闲鱼独有的:抖音小店、拼多多、转转都要价格和成色。
	// 所以键一律用【平台无关的语义名】(价格、成色、库存),不要写成 xianyu_price ——
	// 同一条素材换个电商平台就能直接复用,加平台不用动数据结构。
	//
	// 值一律字符串:它们最终都是要填进输入框(或按位点数字键盘)的,
	// 存成数字反而要在派发时再转回字符串,还得处理"99.00"和"99"的差别。
	//
	// 派发时整个摊平进变量槽(见 dispatch.paramsOf),流程里写「变量」: "价格" 就能取到。
	Extras map[string]string `json:"extras,omitempty"`

	Owner   string `json:"owner,omitempty"` // 仓库按可信租户赋值，不能由请求决定归属
	Created int64  `json:"created"`
	Updated int64  `json:"updated"`
}

// Publication 一次派发记录。素材 × 设备(账号)唯一,用来防重复投放。
type Publication struct {
	RunID      string `json:"runId,omitempty"`
	Revision   int64  `json:"revision,omitempty"`
	MaterialID string `json:"materialId"`
	Platform   string `json:"platform"`
	DeviceID   string `json:"deviceId"` // 设备即账号
	Status     string `json:"status"`   // pending | done | failed
	Note       string `json:"note,omitempty"`
	At         int64  `json:"at"`
}

// 两把锁各管各的,不能合并成一把:
// l.dirMu 保护 l.dataDir 这个【配置项】,l.dirs() 会取它;
// l.mu 保护【文件读写】,写操作持有它期间还要算路径(即调 dirs)。
// 早先共用一把 RWMutex,Save 里 l.mu.Lock() 之后调 itemPath → l.dirs() → l.mu.RLock(),
// 而 Go 的 RWMutex 不可重入 —— 请求永久阻塞,服务端进程还活着、日志也正常,
// 表现成 curl 拿到 HTTP 000,极难查。
// SetDir 覆盖存储目录(测试/部署用)。
func (l *Library) SetDir(d string) { l.dirMu.Lock(); l.dataDir = d; l.dirMu.Unlock() }

func (l *Library) dirs() (items, imgs, pubFile string) {
	l.dirMu.RLock()
	d := l.dataDir
	l.dirMu.RUnlock()
	return filepath.Join(d, "items"), filepath.Join(d, "img"), filepath.Join(d, "publications.json")
}

// ImageDir 返回图片目录(供静态文件服务挂载)。
func (l *Library) ImageDir() string { _, imgs, _ := l.dirs(); return imgs }

func (l *Library) itemPath(id string) string {
	items, _, _ := l.dirs()
	// id 由服务端生成,这里仍做一次净化 —— 万一将来允许自定义 id,不至于被穿越路径
	safe := strings.NewReplacer("/", "_", "\\", "_", "..", "_").Replace(id)
	return filepath.Join(items, safe+".json")
}

// uniqueName 生成一个当前不存在的文件名。
//
// 时间戳【不能】单独用作唯一标识:Windows 的时钟精度只有约 0.5~1ms,
// 同一批次里连着取 time.Now().UnixNano() 会拿到相同的值。
// 实测踩过两次 —— 一次是素材 ID 撞车(后建的覆盖先建的),
// 一次是一次上传三张图只落地两张(第 2 张把第 1 张覆盖了,而且【没有任何报错】)。
// 所以一律走这里:时间戳打底 + 存在性检查 + 递增后缀兜底。
//
// pathOf 把候选名映射成完整路径,由调用方决定放哪。
func (l *Library) uniqueName(prefix, ext string, pathOf func(name string) string) string {
	for i := 0; i < 1000; i++ {
		name := fmt.Sprintf("%s%d", prefix, time.Now().UnixNano())
		if i > 0 {
			name = fmt.Sprintf("%s_%d", name, i)
		}
		if _, err := os.Stat(pathOf(name + ext)); os.IsNotExist(err) {
			return name
		}
	}
	return fmt.Sprintf("%s%d_x", prefix, time.Now().UnixNano())
}

// newID 生成不冲突的素材 ID。
func (l *Library) newID() string {
	return l.uniqueName("m", "", func(n string) string { return l.itemPath(n) })
}

// List 列出全部素材(新的在前)。platform 非空时只返回适用该平台的。
func (l *Library) List(platform string) ([]*Material, error) {
	if l.repository != nil {
		ctx, cancel := l.callContext()
		defer cancel()
		return l.repository.ListMaterials(ctx, l.tenant, platform)
	}
	items, _, _ := l.dirs()
	entries, err := os.ReadDir(items)
	if err != nil {
		if os.IsNotExist(err) {
			return []*Material{}, nil // 首次运行还没有目录,不是错误
		}
		return nil, err
	}
	out := make([]*Material, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(items, e.Name()))
		if err != nil {
			if l.strictRead {
				return nil, fmt.Errorf("源素材文件不可读: %w", err)
			}
			continue
		}
		var m Material
		if err := json.Unmarshal(b, &m); err != nil {
			if l.strictRead {
				return nil, fmt.Errorf("源素材内容损坏: %w", err)
			}
			continue
		}
		if platform != "" && !contains(m.Platforms, platform) {
			continue
		}
		out = append(out, &m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Created > out[j].Created })
	return out, nil
}

// Get 读一条素材。
func (l *Library) Get(id string) (*Material, error) {
	if l.repository != nil {
		ctx, cancel := l.callContext()
		defer cancel()
		return l.repository.GetMaterial(ctx, l.tenant, id)
	}
	b, err := os.ReadFile(l.itemPath(id))
	if err != nil {
		return nil, err
	}
	var m Material
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// Save 新建或更新。ID 为空则新建并回填。
func (l *Library) Save(m *Material) (*Material, error) {
	if l.repository != nil {
		ctx, cancel := l.callContext()
		defer cancel()
		saved, _, err := l.repository.SaveMaterial(ctx, l.tenant, m, false)
		return saved, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if m == nil {
		return nil, fmt.Errorf("素材不能为空")
	}
	if l.tenant != "" {
		m.Owner = l.tenant
	}
	if strings.TrimSpace(m.Title) == "" {
		return nil, fmt.Errorf("标题不能为空")
	}
	if len(m.Platforms) == 0 {
		return nil, fmt.Errorf("至少选择一个适用平台")
	}
	items, _, _ := l.dirs()
	if err := os.MkdirAll(items, 0o755); err != nil {
		return nil, err
	}
	now := time.Now().UnixMilli()
	if m.ID == "" {
		m.ID = l.newID()
		m.Created = now
	} else if old, err := l.Get(m.ID); err == nil {
		m.Created = old.Created // 编辑时保留创建时间
	}
	m.Updated = now
	if m.Owner == "" {
		m.Owner = "default"
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := atomicWrite(l.itemPath(m.ID), b); err != nil {
		return nil, err
	}
	return m, nil
}

// Delete 删除素材,并把【只有它在用】的图片一并删掉。
//
// 不删图的话每删一条素材就留下几个孤儿文件:实测清掉 4 条测试素材后,
// img/ 里 21 个文件只剩 3 个还被引用,33MB 几乎全是废的。图片是原图,
// 一张就好几 MB,攒起来很快。
//
// 但不能无脑删:同一张图可能被多条素材引用(复制素材、手工填同一个 URL)。
// 删之前先扫一遍其它素材还用不用 —— 少删一张只是占点空间,多删一张
// 是把别人的素材弄坏。
func (l *Library) Delete(id string) error {
	if l.repository != nil {
		return l.DeleteRevision(id, 0)
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	// 先读出来记住它用了哪些图,删掉 json 之后就查不到了。
	// Get/List 只用 l.dirMu、不碰 l.mu,在这里调不会和上面的 Lock 撞上
	// (以前 l.dirs() 在持锁时又去取锁,死锁过一次)。
	victim, err := l.Get(id)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Remove(l.itemPath(id)); err != nil && !os.IsNotExist(err) {
		return err
	}
	if victim == nil {
		return nil
	}

	// 统计其余素材还在用哪些图
	stillUsed := map[string]bool{}
	items, _ := l.List("")
	for _, m := range items {
		if m.ID == id {
			continue
		}
		for _, src := range m.Images {
			stillUsed[path.Base(src)] = true
		}
	}
	_, imgDir, _ := l.dirs()
	for _, src := range victim.Images {
		name := path.Base(src)
		if name == "" || name == "." || name == "/" || stillUsed[name] {
			continue
		}
		_ = os.Remove(filepath.Join(imgDir, name))
	}
	return nil
}

// ---- 发布记录 ----

// Publications 读全部记录。
func (l *Library) Publications() ([]Publication, error) {
	if l.repository != nil {
		ctx, cancel := l.callContext()
		defer cancel()
		return l.repository.MaterialPublications(ctx, l.tenant)
	}
	_, _, pf := l.dirs()
	b, err := os.ReadFile(pf)
	if err != nil {
		if os.IsNotExist(err) {
			return []Publication{}, nil
		}
		return nil, err
	}
	var out []Publication
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// AddPublication 追加一条记录(同 素材×设备 视为同一条,覆盖更新状态)。
func (l *Library) AddPublication(p Publication) error {
	if l.repository != nil {
		ctx, cancel := l.callContext()
		defer cancel()
		return l.repository.PutMaterialPublication(ctx, l.tenant, p)
	}
	if p.At == 0 {
		p.At = time.Now().UnixMilli()
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	_, _, pf := l.dirs()
	if err := os.MkdirAll(filepath.Dir(pf), 0o755); err != nil {
		return err
	}
	var all []Publication
	if b, err := os.ReadFile(pf); err == nil {
		_ = json.Unmarshal(b, &all)
	}
	replaced := false
	for i := range all {
		if all[i].MaterialID == p.MaterialID && all[i].DeviceID == p.DeviceID {
			all[i] = p
			replaced = true
			break
		}
	}
	if !replaced {
		all = append(all, p)
	}
	b, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return err
	}
	return atomicWrite(pf, b)
}

// SentCount 统计每条素材成功派发到多少个账号,以及 素材→设备 的已发集合。
// 前端用它显示「已派发 N」并在派发面板里灰掉重复组合。
func (l *Library) SentCount() (map[string]int, map[string][]string, error) {
	if repository, ok := l.repository.(PublicationSummaryRepository); ok {
		ctx, cancel := l.callContext()
		defer cancel()
		return repository.MaterialSentSummary(ctx, l.tenant)
	}
	all, err := l.Publications()
	if err != nil {
		return nil, nil, err
	}
	cnt := map[string]int{}
	byMat := map[string][]string{}
	seen := map[string]bool{}
	for _, p := range all {
		if p.Status != "done" {
			continue
		} // 预约、未知和失败都不能展示成已发布。
		key := p.MaterialID + "\x00" + p.DeviceID
		if seen[key] {
			continue
		}
		seen[key] = true
		cnt[p.MaterialID]++
		byMat[p.MaterialID] = append(byMat[p.MaterialID], p.DeviceID)
	}
	return cnt, byMat, nil
}

// SaveImage 存一张图,返回可访问的相对 URL。
func (l *Library) SaveImage(name string, data []byte) (string, error) {
	if l.repository != nil {
		ctx, cancel := l.callContext()
		defer cancel()
		return l.repository.SaveMaterialImage(ctx, l.tenant, name, data)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	_, imgs, _ := l.dirs()
	if err := os.MkdirAll(imgs, 0o755); err != nil {
		return "", err
	}
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif":
	default:
		ext = ".jpg" // 只认图片扩展名,其余一律按 jpg 落地,避免写入可执行后缀
	}
	// 同一次上传里连存多张,时间戳会撞 —— 必须走 uniqueName,否则后一张静默覆盖前一张
	fn := l.uniqueName("", ext, func(n string) string { return filepath.Join(imgs, n) }) + ext
	if err := atomicWrite(filepath.Join(imgs, fn), data); err != nil {
		return "", err
	}
	return "/materials/img/" + fn, nil
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}
