package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// 大模型配置。
//
// 【为什么从 llm.env 挪到库里】:原来是一个进程级的 KEY=VALUE 文件,经 os.Setenv
// 变成全局环境变量,三处消费(brain / agentv2 / mcp 的视觉定位)各自 os.Getenv。
// 三个后果:
//   - 只能有一个模型 —— 想对比"这活儿用哪个模型更稳"就得改文件重启
//   - 换模型必须重启服务端,而重启会掐掉所有正在跑的任务
//   - 所有租户共用一把 key,客户的 token 花在你的账上,也没法让客户用自己的模型
//
// API Key 复用卡密那套 AES-GCM(见 secret.go):库被拖走拿到的是密文,钥匙不在库里。
// 接口层【永远不回传完整 key】,只回尾四位(见 LLMModel.KeyTail)。

// ErrNoModel 这个租户一个可用模型都没有(自己没配,也没有公共模型兜底)。
var ErrNoModel = errors.New("还没有配置任何模型")

// ErrModelNotFound 点名的模型不存在,或不属于这个租户。
var ErrModelNotFound = errors.New("模型不存在或无权访问")

// LLMModel 一条模型配置。【不含 APIKey】—— 这个结构会直接序列化给前端。
type LLMModel struct {
	ID      string `json:"id"`
	Name    string `json:"name"`    // 给人看的名字,如「手机专训」
	BaseURL string `json:"baseUrl"` // OpenAI 兼容端点,如 https://open.bigmodel.cn/api/paas/v4
	Model   string `json:"model"`   // 真正传给 API 的模型名,如 autoglm-phone
	Note    string `json:"note,omitempty"`

	// KeyTail 是 key 的尾四位,界面上显示成 sk-…a1b2。
	// 存了 key 但看不全:既能认出"这条配的是哪把钥匙",又不构成泄露。
	KeyTail string `json:"keyTail,omitempty"`
	HasKey  bool   `json:"hasKey"`

	IsDefault bool `json:"isDefault"`
	// Shared = 平台管理员配的公共模型(tenant_id 为空),对所有租户可见但【只读】。
	Shared bool `json:"shared"`

	CreatedAt int64 `json:"createdAt"`
	UpdatedAt int64 `json:"updatedAt"`
}

// LLMCred 解密后的可用凭据。只在服务端内部流转,不出接口。
type LLMCred struct {
	ID      string
	Name    string
	BaseURL string
	Model   string
	APIKey  string
}

func newModelID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("生成模型 id 失败: %w", err)
	}
	return "lm_" + hex.EncodeToString(b), nil
}

// keyTail 取尾四位。太短的 key 直接不显示 —— 显示 "sk-…sk-x" 这种毫无意义。
func keyTail(key string) string {
	key = strings.TrimSpace(key)
	if len(key) < 8 {
		return ""
	}
	return key[len(key)-4:]
}

// scanModels 把查询结果读成 LLMModel(不解密 key,只报有没有)。
func scanModels(rows *sql.Rows) ([]LLMModel, error) {
	defer rows.Close()
	var out []LLMModel
	for rows.Next() {
		var m LLMModel
		var tenant, note, tail string
		var keyBox []byte
		var isDefault int
		if err := rows.Scan(&m.ID, &tenant, &m.Name, &m.BaseURL, &m.Model,
			&keyBox, &tail, &isDefault, &note, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		m.Note, m.KeyTail = note, tail
		m.HasKey = len(keyBox) > 0
		m.IsDefault = isDefault == 1
		m.Shared = tenant == ""
		out = append(out, m)
	}
	return out, rows.Err()
}

const modelCols = `id, tenant_id, name, base_url, model, api_key, key_tail, is_default, note, created_at, updated_at`

// ListLLMModels 列出这个租户能用的模型:自己的 + 平台的公共模型。
//
// 自己的排在前面 —— 公共模型只是兜底,不该在选择器里挡着自己配的那几条。
//
// 【排序必须和 ResolveLLMCred 完全一致】。两处顺序一旦不同,界面上标着"默认"的
// 那条就不是实际会被调用的那条 —— 这是最误导的一种状态:界面写着 A,跑的是 B,
// 而两边看起来都很正常。正因为一致,这里的【第一行】就是实际生效的那条。
func (d *DB) ListLLMModels(ctx context.Context, tenantID string) ([]LLMModel, error) {
	rows, err := d.db.QueryContext(ctx,
		`SELECT `+modelCols+` FROM llm_models
		 WHERE tenant_id = ? OR tenant_id = ''
		 ORDER BY (tenant_id = '') ASC, is_default DESC, created_at ASC`, tenantID)
	if err != nil {
		return nil, err
	}
	list, err := scanModels(rows)
	if err != nil {
		return nil, err
	}
	// IsDefault 改成【实际生效的那条】,而不是库里那个 is_default 标记。
	//
	// 库里的标记是【按租户各自算】的:租户自己有一条 is_default=1,平台的公共模型
	// 也有一条 is_default=1 —— 直接透出去的话界面上会同时出现两个"默认",
	// 而实际只有一条会被用到。用户看到两个默认,只会怀疑系统坏了。
	for i := range list {
		list[i].IsDefault = i == 0
	}
	return list, nil
}

// SaveLLMModel 新建或改一条。id 为空 = 新建。
//
// apiKey 留空 = 【保留原来那把】。改个名字/换个端点不该被迫重新粘一遍 key,
// 而界面上本来就看不到完整 key,想让人重打一遍等于逼他去翻聊天记录。
//
// shared=true 只允许平台管理员传(调用方负责校验),写成 tenant_id=” 的公共模型。
func (d *DB) SaveLLMModel(ctx context.Context, tenantID string, m LLMModel, apiKey string, shared bool) (*LLMModel, error) {
	m.Name = strings.TrimSpace(m.Name)
	m.BaseURL = strings.TrimRight(strings.TrimSpace(m.BaseURL), "/")
	m.Model = strings.TrimSpace(m.Model)
	apiKey = strings.TrimSpace(apiKey)
	if m.Name == "" || m.BaseURL == "" || m.Model == "" {
		return nil, fmt.Errorf("名称、接口地址、模型名都不能为空")
	}
	// 端点写成 .../chat/completions 是最常见的填法错误 —— 我们会自己拼这一段,
	// 不提示的话表现成 404,而 404 又跟"模型名写错"长得一模一样,极难分辨。
	if strings.HasSuffix(m.BaseURL, "/chat/completions") {
		return nil, fmt.Errorf("接口地址填到 /v1 或 /v4 这一层就行,不要带 /chat/completions")
	}

	owner := tenantID
	if shared {
		owner = ""
	}
	now := time.Now().UnixMilli()

	if m.ID == "" {
		if apiKey == "" {
			return nil, fmt.Errorf("新建模型必须填 API Key")
		}
		box := SealSecret(apiKey)
		if len(box) == 0 {
			return nil, fmt.Errorf("服务端没有启用密钥加密,无法安全保存 API Key")
		}
		id, err := newModelID()
		if err != nil {
			return nil, err
		}
		if _, err := d.db.ExecContext(ctx,
			`INSERT INTO llm_models (id, tenant_id, name, base_url, model, api_key, key_tail, is_default, note, created_at, updated_at)
			 VALUES (?,?,?,?,?,?,?,0,?,?,?)`,
			id, owner, m.Name, m.BaseURL, m.Model, box, keyTail(apiKey), m.Note, now, now); err != nil {
			return nil, err
		}
		m.ID = id
		// 第一条自动设为默认。否则新用户配完一条,对话里还是"未配置模型",
		// 而界面上明明列着一条 —— 这种状态没人能猜到要再点一下「设为默认」。
		if n, _ := d.countModels(ctx, owner); n == 1 {
			_ = d.SetDefaultLLMModel(ctx, owner, id)
			m.IsDefault = true
		}
	} else {
		// WHERE 带 tenant_id:租户永远改不到别人的、也改不到公共模型。
		res, err := d.db.ExecContext(ctx,
			`UPDATE llm_models SET name=?, base_url=?, model=?, note=?, updated_at=?
			 WHERE id=? AND tenant_id=?`,
			m.Name, m.BaseURL, m.Model, m.Note, now, m.ID, owner)
		if err != nil {
			return nil, err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil, ErrModelNotFound
		}
		if apiKey != "" {
			box := SealSecret(apiKey)
			if len(box) == 0 {
				return nil, fmt.Errorf("服务端没有启用密钥加密,无法安全保存 API Key")
			}
			if _, err := d.db.ExecContext(ctx,
				`UPDATE llm_models SET api_key=?, key_tail=?, updated_at=? WHERE id=? AND tenant_id=?`,
				box, keyTail(apiKey), now, m.ID, owner); err != nil {
				return nil, err
			}
		}
	}

	list, err := d.ListLLMModels(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].ID == m.ID {
			return &list[i], nil
		}
	}
	return nil, ErrModelNotFound
}

func (d *DB) countModels(ctx context.Context, tenantID string) (int, error) {
	var n int
	err := d.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM llm_models WHERE tenant_id = ?`, tenantID).Scan(&n)
	return n, err
}

// DeleteLLMModel 删一条。只能删自己租户的(公共模型要平台管理员用 shared 身份来删)。
func (d *DB) DeleteLLMModel(ctx context.Context, tenantID, id string, shared bool) error {
	owner := tenantID
	if shared {
		owner = ""
	}
	res, err := d.db.ExecContext(ctx, `DELETE FROM llm_models WHERE id=? AND tenant_id=?`, id, owner)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrModelNotFound
	}
	return nil
}

// SetDefaultLLMModel 设默认。一个租户只有一条默认,所以先清再置。
func (d *DB) SetDefaultLLMModel(ctx context.Context, tenantID, id string) error {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `UPDATE llm_models SET is_default=0 WHERE tenant_id=?`, tenantID); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE llm_models SET is_default=1 WHERE id=? AND tenant_id=?`, id, tenantID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrModelNotFound
	}
	return tx.Commit()
}

// ResolveLLMCred 取一次任务该用的模型凭据(含解密后的 key)。
//
// modelID 非空 = 点名要这一条。【取不到就报错,绝不悄悄换一条】——
// 悄悄回落到默认的话,用户在对话里选了 A、日志里显示 A、实际跑的是 B,
// 这种不一致查起来毫无线索。
//
// modelID 为空 = 按顺序找:本租户默认 → 本租户第一条 → 公共默认 → 公共第一条。
func (d *DB) ResolveLLMCred(ctx context.Context, tenantID, modelID string) (*LLMCred, error) {
	var (
		row *sql.Row
		q   = `SELECT id, name, base_url, model, api_key FROM llm_models `
	)
	if strings.TrimSpace(modelID) != "" {
		row = d.db.QueryRowContext(ctx, q+
			`WHERE id=? AND (tenant_id=? OR tenant_id='') LIMIT 1`, modelID, tenantID)
	} else {
		// 排序即优先级:自己的排前面(tenant_id='' 排后),默认的排最前。
		row = d.db.QueryRowContext(ctx, q+
			`WHERE tenant_id=? OR tenant_id=''
			 ORDER BY (tenant_id='') ASC, is_default DESC, created_at ASC LIMIT 1`, tenantID)
	}

	var c LLMCred
	var box []byte
	switch err := row.Scan(&c.ID, &c.Name, &c.BaseURL, &c.Model, &box); {
	case err == sql.ErrNoRows && modelID != "":
		return nil, ErrModelNotFound
	case err == sql.ErrNoRows:
		return nil, ErrNoModel
	case err != nil:
		return nil, err
	}

	key, err := OpenSecret(box)
	if err != nil {
		// 把模型名带上:界面上一堆模型,只说"解不开"没法定位是哪条,
		// 而这个错误几乎总是"换了台服务端、钥匙不一样"(见 secret.go)。
		return nil, fmt.Errorf("模型「%s」的 API Key 解不开(%w)—— 多台服务端要用同一把 AUTOGO_V2_TOKEN_KEY", c.Name, err)
	}
	c.APIKey = key
	return &c, nil
}

// ImportEnvModel 把 llm.env 里那套配置导入成一条公共模型(只在库里一条都没有时做)。
//
// 【为什么要有这一步】:升级到多模型之后,原来靠 llm.env 跑得好好的部署,
// 一重启就变成"还没有配置任何模型",AI 执行全线不可用 —— 而管理员完全不知道
// 要去哪儿重新配。导入成公共模型意味着所有租户立刻能用,行为和升级前一致。
//
// 只在【库里一条都没有】时导入:否则每次重启都会多出一条重复的。
func (d *DB) ImportEnvModel(ctx context.Context, name, baseURL, model, apiKey string) (bool, error) {
	if baseURL == "" || model == "" || apiKey == "" {
		return false, nil
	}
	var n int
	if err := d.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM llm_models`).Scan(&n); err != nil {
		return false, err
	}
	if n > 0 {
		return false, nil
	}
	box := SealSecret(apiKey)
	if len(box) == 0 {
		return false, fmt.Errorf("密钥加密未启用,llm.env 无法导入")
	}
	id, err := newModelID()
	if err != nil {
		return false, err
	}
	now := time.Now().UnixMilli()
	_, err = d.db.ExecContext(ctx,
		`INSERT INTO llm_models (id, tenant_id, name, base_url, model, api_key, key_tail, is_default, note, created_at, updated_at)
		 VALUES (?, '', ?, ?, ?, ?, ?, 1, ?, ?, ?)`,
		id, name, strings.TrimRight(baseURL, "/"), model, box, keyTail(apiKey), "由 llm.env 自动导入", now, now)
	return err == nil, err
}
