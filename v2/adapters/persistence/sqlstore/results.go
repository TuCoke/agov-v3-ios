package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"autogov1/v2/core/execution"
	"autogov1/v2/core/results"
)

// initResults 三张共享业务表；正文和结构化数据加密入库，不依赖磁盘报告文件。
func (d *DB) initResults(ctx context.Context) error {
	for _, statement := range []string{
		`CREATE TABLE IF NOT EXISTS result_categories(tenant_id VARCHAR(64) NOT NULL,owner_id VARCHAR(128) NOT NULL,id VARCHAR(64) NOT NULL,name VARCHAR(128) NOT NULL,version BIGINT NOT NULL,archived INT NOT NULL,created_at BIGINT NOT NULL,updated_at BIGINT NOT NULL,PRIMARY KEY(tenant_id,owner_id,id))`,
		`CREATE TABLE IF NOT EXISTS result_reports(tenant_id VARCHAR(64) NOT NULL,owner_id VARCHAR(128) NOT NULL,id VARCHAR(64) NOT NULL,category_id VARCHAR(64) NOT NULL,title VARCHAR(256) NOT NULL,subject VARCHAR(128) NOT NULL,platform VARCHAR(64) NOT NULL,tags TEXT NOT NULL,run_id VARCHAR(96) NOT NULL,device_id VARCHAR(128) NOT NULL,workflow VARCHAR(128) NOT NULL,state VARCHAR(24) NOT NULL,execution_state VARCHAR(24) NOT NULL,success_by VARCHAR(64) NOT NULL,version BIGINT NOT NULL,source_version BIGINT NOT NULL,request_key VARCHAR(128) NOT NULL,fingerprint VARCHAR(64) NOT NULL,created_at BIGINT NOT NULL,updated_at BIGINT NOT NULL,body LONGBLOB NOT NULL,PRIMARY KEY(tenant_id,owner_id,id),UNIQUE(tenant_id,owner_id,request_key))`,
		`CREATE TABLE IF NOT EXISTS result_items(tenant_id VARCHAR(64) NOT NULL,owner_id VARCHAR(128) NOT NULL,report_id VARCHAR(64) NOT NULL,item_key VARCHAR(128) NOT NULL,fingerprint VARCHAR(64) NOT NULL,created_at BIGINT NOT NULL,body LONGBLOB NOT NULL,PRIMARY KEY(tenant_id,owner_id,report_id,item_key))`,
	} {
		if _, err := d.db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	for _, idx := range []struct{ table, name, columns string }{
		{"result_reports", "result_owner_created", "tenant_id,owner_id,created_at,id"},
		{"result_reports", "result_run", "tenant_id,run_id"},
		{"result_reports", "result_category_created", "tenant_id,owner_id,category_id,created_at"},
	} {
		if err := d.ensureRuntimeIndex(ctx, idx.table, idx.name, idx.columns); err != nil {
			return err
		}
	}
	return nil
}

func resultIdentity(tenant, owner string) bool {
	return tenant != "" && len(tenant) <= 64 && owner != "" && len(owner) <= 128
}

// CheckResultCategory 对所有 HTTP、MCP 与任务提交入口使用相同的私有归属条件。
func (d *DB) CheckResultCategory(ctx context.Context, tenant, owner, id string) error {
	if !resultIdentity(tenant, owner) || id == "" {
		return results.ErrNotFound
	}
	var n int
	err := d.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM result_categories WHERE tenant_id=? AND owner_id=? AND id=? AND archived=0`, tenant, owner, id).Scan(&n)
	if err != nil {
		return err
	}
	if n != 1 {
		return results.ErrNotFound
	}
	return nil
}

func (d *DB) ListResultCategories(ctx context.Context, tenant, owner string) ([]results.Category, error) {
	items := []results.Category{}
	if !resultIdentity(tenant, owner) {
		return items, results.ErrNotFound
	}
	rows, err := d.db.QueryContext(ctx, `SELECT id,name,version,archived,created_at,updated_at FROM result_categories WHERE tenant_id=? AND owner_id=? ORDER BY name,id LIMIT 1000`, tenant, owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var c results.Category
		var archived int
		if err := rows.Scan(&c.ID, &c.Name, &c.Version, &archived, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		c.Archived = archived != 0
		items = append(items, c)
	}
	return items, rows.Err()
}

// SaveResultCategory 使用版本比较更新；停用分类不删除已归档成果。
func (d *DB) SaveResultCategory(ctx context.Context, tenant, owner string, c results.Category) (results.Category, error) {
	c.Name = strings.TrimSpace(c.Name)
	if !resultIdentity(tenant, owner) || c.Name == "" || utf8.RuneCountInString(c.Name) > 128 || len(c.ID) > 64 || c.Version < 0 {
		return c, results.ErrInvalid
	}
	now := time.Now().UnixMilli()
	flag := 0
	if c.Archived {
		flag = 1
	}
	if c.ID == "" {
		if c.Version != 0 {
			return c, results.ErrConflict
		}
		c.ID = "rc" + rand.Text()
		c.Version = 1
		c.CreatedAt = now
		c.UpdatedAt = now
		_, err := d.db.ExecContext(ctx, `INSERT INTO result_categories(tenant_id,owner_id,id,name,version,archived,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)`, tenant, owner, c.ID, c.Name, c.Version, flag, now, now)
		return c, err
	}
	r, err := d.db.ExecContext(ctx, `UPDATE result_categories SET name=?,archived=?,version=version+1,updated_at=? WHERE tenant_id=? AND owner_id=? AND id=? AND version=?`, c.Name, flag, now, tenant, owner, c.ID, c.Version)
	if err != nil {
		return c, err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return c, err
	}
	if n != 1 {
		return c, results.ErrConflict
	}
	c.Version++
	c.UpdatedAt = now
	return c, nil
}

type resultBody struct {
	Markdown string          `json:"markdown"`
	Data     json.RawMessage `json:"data,omitempty"`
	Manual   bool            `json:"manual"`
}

// 单份成果限制总存储量，保证详情与 MCP 返回不会因资料累积而无限增大。
const maxResultBytes = 1 << 20

type resultEnvelope struct {
	Tenant string          `json:"tenant"`
	Owner  string          `json:"owner"`
	ID     string          `json:"id"`
	Value  json.RawMessage `json:"value"`
}

func sealResult(tenant, owner, id string, value any) ([]byte, error) {
	body, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(resultEnvelope{tenant, owner, id, body})
	if err != nil {
		return nil, err
	}
	sealed := SealSecret(string(raw))
	if len(sealed) == 0 {
		return nil, fmt.Errorf("成果加密存储未启用")
	}
	if len(sealed) > maxResultBytes {
		return nil, fmt.Errorf("%w: 单份成果内容过大", results.ErrInvalid)
	}
	return sealed, nil
}
func openResult(tenant, owner, id string, sealed []byte, value any) error {
	plain, err := OpenSecret(sealed)
	if err != nil {
		return err
	}
	var e resultEnvelope
	if json.Unmarshal([]byte(plain), &e) != nil || e.Tenant != tenant || e.Owner != owner || e.ID != id {
		return results.ErrNotFound
	}
	return json.Unmarshal(e.Value, value)
}
func resultDigest(v any) string {
	body, _ := json.Marshal(v)
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// insertResultArchive 在运行创建事务中安装空报告，排队取消也有可追溯的归档记录。
func (d *DB) insertResultArchive(ctx context.Context, tx *sql.Tx, run execution.Run) error {
	if run.Snapshot == nil || run.Snapshot.References["resultDestination"] == "" {
		return nil
	}
	var dest results.Destination
	if json.Unmarshal([]byte(run.Snapshot.References["resultDestination"]), &dest) != nil {
		return results.ErrInvalid
	}
	if !dest.Enabled {
		return nil
	}
	owner := run.Snapshot.References["resultOwner"]
	if !resultIdentity(run.TenantID, owner) {
		return results.ErrInvalid
	}
	if err := results.ValidateDestination(dest); err != nil {
		return err
	}
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM result_categories WHERE tenant_id=? AND owner_id=? AND id=? AND archived=0`, run.TenantID, owner, dest.CategoryID).Scan(&n); err != nil {
		return err
	}
	if n != 1 {
		return results.ErrNotFound
	}
	now := time.Now().UnixMilli()
	id := results.RunReportID(run.TenantID, run.ID)
	body, err := sealResult(run.TenantID, owner, id, resultBody{})
	if err != nil {
		return err
	}
	tags, _ := json.Marshal(dest.Tags)
	_, err = tx.ExecContext(ctx, `INSERT INTO result_reports(tenant_id,owner_id,id,category_id,title,subject,platform,tags,run_id,device_id,workflow,state,execution_state,success_by,version,source_version,request_key,fingerprint,created_at,updated_at,body) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, run.TenantID, owner, id, dest.CategoryID, results.Title(dest, run.Flow, run.DeviceID, now), dest.Subject, "", string(tags), run.ID, run.DeviceID, run.Flow, "collecting", "queued", "none", 1, 0, "run:"+run.ID, resultDigest(dest), now, now, body)
	return err
}

// CreateResultReport 提交幂等键相同且正文相同才复用，避免重复执行统计和静默覆盖。
func (d *DB) CreateResultReport(ctx context.Context, tenant, owner, key string, input results.Create) (results.Report, error) {
	if !resultIdentity(tenant, owner) || key == "" || len(key) > 128 {
		return results.Report{}, results.ErrInvalid
	}
	if err := results.ValidateCreate(input); err != nil {
		return results.Report{}, err
	}
	if err := d.CheckResultCategory(ctx, tenant, owner, input.CategoryID); err != nil {
		return results.Report{}, err
	}
	id := "rr" + rand.Text()
	now := time.Now().UnixMilli()
	body, err := sealResult(tenant, owner, id, resultBody{Markdown: input.Markdown, Data: input.Data, Manual: true})
	if err != nil {
		return results.Report{}, err
	}
	tags, _ := json.Marshal(input.Tags)
	digest := resultDigest(input)
	_, err = d.db.ExecContext(ctx, `INSERT INTO result_reports(tenant_id,owner_id,id,category_id,title,subject,platform,tags,run_id,device_id,workflow,state,execution_state,success_by,version,source_version,request_key,fingerprint,created_at,updated_at,body) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, tenant, owner, id, input.CategoryID, strings.TrimSpace(input.Title), input.Subject, input.Platform, string(tags), "", "", "", "ready", "", "none", 1, 0, key, digest, now, now, body)
	if err != nil {
		var old, fp string
		if e := d.db.QueryRowContext(ctx, `SELECT id,fingerprint FROM result_reports WHERE tenant_id=? AND owner_id=? AND request_key=?`, tenant, owner, key).Scan(&old, &fp); e != nil {
			return results.Report{}, err
		}
		if fp != digest {
			return results.Report{}, results.ErrConflict
		}
		id = old
	}
	return d.GetResultReport(ctx, tenant, owner, id)
}

const resultColumns = `id,category_id,title,subject,platform,tags,run_id,device_id,workflow,state,execution_state,success_by,version,created_at,updated_at`

func scanResult(row interface{ Scan(...any) error }) (results.Report, error) {
	var r results.Report
	var tags string
	err := row.Scan(&r.ID, &r.CategoryID, &r.Title, &r.Subject, &r.Platform, &tags, &r.RunID, &r.DeviceID, &r.Workflow, &r.State, &r.ExecutionState, &r.SuccessBy, &r.Version, &r.CreatedAt, &r.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return r, results.ErrNotFound
	}
	if err == nil {
		err = json.Unmarshal([]byte(tags), &r.Tags)
	}
	if r.Tags == nil {
		r.Tags = []string{}
	}
	return r, err
}

func (d *DB) ListResultReports(ctx context.Context, tenant, owner string, f results.Filter) (results.Page, error) {
	page := results.Page{Items: []results.Report{}}
	if !resultIdentity(tenant, owner) {
		return page, results.ErrNotFound
	}
	if f.Limit < 1 || f.Limit > 100 {
		f.Limit = 30
	}
	where := `tenant_id=? AND owner_id=?`
	args := []any{tenant, owner}
	for _, pair := range []struct{ column, value string }{{"category_id", f.CategoryID}, {"run_id", f.RunID}, {"state", f.State}} {
		if pair.value != "" {
			where += " AND " + pair.column + "=?"
			args = append(args, pair.value)
		}
	}
	if f.Query != "" {
		where += ` AND (title LIKE ? ESCAPE '!' OR subject LIKE ? ESCAPE '!')`
		q := "%" + resultLike(f.Query) + "%"
		args = append(args, q, q)
	}
	if f.Tag != "" {
		tag, _ := json.Marshal(f.Tag)
		where += ` AND tags LIKE ? ESCAPE '!'`
		args = append(args, "%"+resultLike(string(tag))+"%")
	}
	if f.Before > 0 {
		where += ` AND (created_at<? OR (created_at=? AND id<?))`
		args = append(args, f.Before, f.Before, f.BeforeID)
	}
	args = append(args, f.Limit+1)
	rows, err := d.db.QueryContext(ctx, `SELECT `+resultColumns+` FROM result_reports WHERE `+where+` ORDER BY created_at DESC,id DESC LIMIT ?`, args...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		r, err := scanResult(rows)
		if err != nil {
			return page, err
		}
		page.Items = append(page.Items, r)
	}
	if err := rows.Err(); err != nil {
		return page, err
	}
	if len(page.Items) > f.Limit {
		page.HasMore = true
		page.Items = page.Items[:f.Limit]
		last := page.Items[len(page.Items)-1]
		page.NextBefore = last.CreatedAt
		page.NextID = last.ID
	}
	return page, nil
}
func resultLike(s string) string {
	return strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(s)
}

func (d *DB) GetResultReport(ctx context.Context, tenant, owner, id string) (results.Report, error) {
	if !resultIdentity(tenant, owner) || id == "" {
		return results.Report{}, results.ErrNotFound
	}
	r, err := scanResult(d.db.QueryRowContext(ctx, `SELECT `+resultColumns+` FROM result_reports WHERE tenant_id=? AND owner_id=? AND id=?`, tenant, owner, id))
	if err != nil {
		return r, err
	}
	var sealed []byte
	if err = d.db.QueryRowContext(ctx, `SELECT body FROM result_reports WHERE tenant_id=? AND owner_id=? AND id=?`, tenant, owner, id).Scan(&sealed); err != nil {
		return r, err
	}
	var body resultBody
	if err = openResult(tenant, owner, id, sealed, &body); err != nil {
		return r, err
	}
	r.Markdown, r.Data = body.Markdown, body.Data
	r.Items = []results.Item{}
	rows, err := d.db.QueryContext(ctx, `SELECT item_key,body FROM result_items WHERE tenant_id=? AND owner_id=? AND report_id=? ORDER BY created_at,item_key LIMIT 1000`, tenant, owner, id)
	if err != nil {
		return r, err
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var data []byte
		if err := rows.Scan(&key, &data); err != nil {
			return r, err
		}
		var item results.Item
		if err := openResult(tenant, owner, id+":"+key, data, &item); err != nil {
			return r, err
		}
		r.Items = append(r.Items, item)
	}
	return r, rows.Err()
}

func (d *DB) AppendResultItem(ctx context.Context, tenant, owner, id string, item results.Item) error {
	if !resultIdentity(tenant, owner) {
		return results.ErrNotFound
	}
	if err := results.ValidateItem(item); err != nil {
		return err
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var report string
	var reportRun string
	var reportBytes int64
	if err := tx.QueryRowContext(ctx, `SELECT id,LENGTH(body),run_id FROM result_reports WHERE tenant_id=? AND owner_id=? AND id=?`+d.forUpdate(), tenant, owner, id).Scan(&report, &reportBytes, &reportRun); errors.Is(err, sql.ErrNoRows) {
		return results.ErrNotFound
	} else if err != nil {
		return err
	}
	digest := resultDigest(item)
	var fp string
	err = tx.QueryRowContext(ctx, `SELECT fingerprint FROM result_items WHERE tenant_id=? AND owner_id=? AND report_id=? AND item_key=?`, tenant, owner, id, item.Key).Scan(&fp)
	if err == nil {
		if fp != digest {
			return results.ErrConflict
		}
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM result_items WHERE tenant_id=? AND owner_id=? AND report_id=?`, tenant, owner, id).Scan(&count); err != nil {
		return err
	}
	if count >= 1000 {
		return fmt.Errorf("%w: 单份成果最多1000条资料", results.ErrInvalid)
	}
	sealed, err := sealResult(tenant, owner, id+":"+item.Key, item)
	if err != nil {
		return err
	}
	var used int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(LENGTH(body)),0) FROM result_items WHERE tenant_id=? AND owner_id=? AND report_id=?`, tenant, owner, id).Scan(&used); err != nil {
		return err
	}
	// 为任务的最终结果投影预留空间，不能因中间资料占满而无法写入终态摘要。
	if reportRun != "" && reportBytes < 128<<10 {
		reportBytes = 128 << 10
	}
	if used+reportBytes+int64(len(sealed)) > maxResultBytes {
		return fmt.Errorf("%w: 单份成果内容总量超过1MiB", results.ErrInvalid)
	}
	now := time.Now().UnixMilli()
	if _, err = tx.ExecContext(ctx, `INSERT INTO result_items(tenant_id,owner_id,report_id,item_key,fingerprint,created_at,body) VALUES(?,?,?,?,?,?,?)`, tenant, owner, id, item.Key, digest, now, sealed); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE result_reports SET version=version+1,updated_at=? WHERE tenant_id=? AND owner_id=? AND id=?`, now, tenant, owner, id); err != nil {
		return err
	}
	return tx.Commit()
}

// UpdateResultContent 只修改成果正文，不把客户端的成功声明反写到设备任务状态。
func (d *DB) UpdateResultContent(ctx context.Context, tenant, owner, id string, version int64, markdown string, data json.RawMessage) error {
	if !resultIdentity(tenant, owner) || id == "" || version < 1 || len(markdown) > 256<<10 || len(data) > 256<<10 || (len(data) > 0 && !json.Valid(data)) {
		return results.ErrInvalid
	}
	body, err := sealResult(tenant, owner, id, resultBody{Markdown: markdown, Data: data, Manual: true})
	if err != nil {
		return err
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var current int64
	if err := tx.QueryRowContext(ctx, `SELECT version FROM result_reports WHERE tenant_id=? AND owner_id=? AND id=?`+d.forUpdate(), tenant, owner, id).Scan(&current); errors.Is(err, sql.ErrNoRows) {
		return results.ErrNotFound
	} else if err != nil {
		return err
	}
	if current != version {
		return results.ErrConflict
	}
	var used int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(LENGTH(body)),0) FROM result_items WHERE tenant_id=? AND owner_id=? AND report_id=?`, tenant, owner, id).Scan(&used); err != nil {
		return err
	}
	if used+int64(len(body)) > maxResultBytes {
		return fmt.Errorf("%w: 单份成果内容总量超过1MiB", results.ErrInvalid)
	}
	r, err := tx.ExecContext(ctx, `UPDATE result_reports SET body=?,version=version+1,updated_at=? WHERE tenant_id=? AND owner_id=? AND id=? AND version=?`, body, time.Now().UnixMilli(), tenant, owner, id, version)
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return results.ErrConflict
	}
	return tx.Commit()
}

// ProjectResultReports 只投影已有运行记录，不重跑脚本或设备动作；多个实例通过版本比较安全收敛。
func (d *DB) ProjectResultReports(ctx context.Context) error {
	type pending struct{ tenant, owner, id, run string }
	rows, err := d.db.QueryContext(ctx, `SELECT p.tenant_id,p.owner_id,p.id,p.run_id FROM result_reports p JOIN execution_runs r ON r.tenant_id=p.tenant_id AND r.id=p.run_id WHERE p.source_version<r.version ORDER BY p.updated_at,p.id LIMIT 50`)
	if err != nil {
		return err
	}
	items := []pending{}
	for rows.Next() {
		var p pending
		if err := rows.Scan(&p.tenant, &p.owner, &p.id, &p.run); err != nil {
			rows.Close()
			return err
		}
		items = append(items, p)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	var firstError error
	for _, p := range items {
		if err := d.projectResult(ctx, p.tenant, p.owner, p.id, p.run); err != nil {
			if firstError == nil {
				firstError = err
			}
		}
	}
	return firstError
}
func (d *DB) projectResult(ctx context.Context, tenant, owner, id, runID string) error {
	run, err := d.GetRun(ctx, tenant, runID)
	if err != nil {
		return err
	}
	var version, sourceVersion int64
	var sealed []byte
	var title string
	if err := d.db.QueryRowContext(ctx, `SELECT version,source_version,body,title FROM result_reports WHERE tenant_id=? AND owner_id=? AND id=?`, tenant, owner, id).Scan(&version, &sourceVersion, &sealed, &title); err != nil {
		return err
	}
	if sourceVersion >= run.Version {
		return nil
	}
	var body resultBody
	if err := openResult(tenant, owner, id, sealed, &body); err != nil {
		return err
	}
	successBy := "none"
	if run.Outcome != nil {
		successBy = run.Outcome.SuccessBy
	}
	if !body.Manual {
		body.Markdown = fmt.Sprintf("# %s\n\n- 工作流：%s\n- 执行状态：%s\n- 设备：%s\n- 任务编号：%s\n- 结果来源：%s\n\n报告已归档不代表业务效果已经验证。\n", title, run.Flow, run.State, run.DeviceID, run.ID, successBy)
		if run.Outcome != nil {
			body.Data = run.Outcome.Output
			if len(body.Data) > 0 {
				// 固定脚本可以直接返回通用成果契约，不必为每个业务新增页面或调用模型。
				var reportOutput struct {
					Markdown string          `json:"markdown"`
					Summary  string          `json:"summary"`
					Message  string          `json:"message"`
					Data     json.RawMessage `json:"data"`
				}
				parsed := json.Unmarshal(body.Data, &reportOutput) == nil
				if parsed && reportOutput.Markdown != "" && len(reportOutput.Markdown) <= 256<<10 {
					body.Markdown = reportOutput.Markdown
					if len(reportOutput.Data) > 0 {
						body.Data = reportOutput.Data
					}
				} else {
					// 兼容只转发 message 的固定模板；保留原始 JSON，不按业务名称猜测结果。
					message := reportOutput.Summary
					if message == "" {
						message = reportOutput.Message
					}
					if parsed && message != "" {
						body.Markdown += "\n## 执行返回内容\n\n" + message + "\n"
					}
					var data any
					if json.Unmarshal(body.Data, &data) == nil {
						formatted, _ := json.MarshalIndent(data, "", "  ")
						body.Markdown += "\n## 执行返回结果\n\n~~~json\n" + string(formatted) + "\n~~~\n"
					}
				}
			}
		}
	}
	sealed, err = sealResult(tenant, owner, id, body)
	if err != nil {
		return err
	}
	_, err = d.db.ExecContext(ctx, `UPDATE result_reports SET state=?,execution_state=?,success_by=?,source_version=?,version=version+1,updated_at=?,body=? WHERE tenant_id=? AND owner_id=? AND id=? AND version=? AND source_version<?`, results.ExecutionState(run.State), string(run.State), successBy, run.Version, time.Now().UnixMilli(), sealed, tenant, owner, id, version, run.Version)
	return err
}
