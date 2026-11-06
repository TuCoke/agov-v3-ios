package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"autogov1/v2/adapters/integration"
	"autogov1/v2/capability"
	"autogov1/v2/core/execution"
	perm "autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/results"
)

func resultIdentityOf(r *http.Request) (perm.Identity, string) {
	actor := identityOf(r.Context())
	return actor, results.Owner(operationPrincipal(actor))
}
func resultResponse(w http.ResponseWriter, value any, err error) {
	if err != nil {
		status := http.StatusServiceUnavailable
		message := "成果存储暂不可用"
		switch {
		case errors.Is(err, results.ErrNotFound), errors.Is(err, operation.ErrDenied):
			status = 404
			message = results.ErrNotFound.Error()
		case errors.Is(err, results.ErrConflict):
			status = 409
			message = results.ErrConflict.Error()
		case errors.Is(err, results.ErrInvalid):
			status = 400
			message = err.Error()
		}
		http.Error(w, message, status)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	_ = json.NewEncoder(w).Encode(value)
}
func readResultJSON(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 600<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if decoder.Decode(v) != nil {
		return results.ErrInvalid
	}
	if decoder.Decode(new(any)) != io.EOF {
		return results.ErrInvalid
	}
	return nil
}

func handleResultCategories(w http.ResponseWriter, r *http.Request) {
	actor, owner := resultIdentityOf(r)
	if !actor.Can(perm.ResultView) || owner == "" {
		http.Error(w, "无权访问成果", 403)
		return
	}
	switch r.Method {
	case http.MethodGet:
		items, err := db.ListResultCategories(r.Context(), actor.TenantID, owner)
		resultResponse(w, items, err)
	case http.MethodPost:
		if !actor.Can(perm.ResultEdit) {
			http.Error(w, "无权管理成果分类", 403)
			return
		}
		var c results.Category
		if err := readResultJSON(w, r, &c); err != nil {
			resultResponse(w, nil, err)
			return
		}
		item, err := db.SaveResultCategory(r.Context(), actor.TenantID, owner, c)
		resultResponse(w, item, err)
	default:
		http.Error(w, "请求方法不支持", 405)
	}
}

func handleResults(w http.ResponseWriter, r *http.Request) {
	actor, owner := resultIdentityOf(r)
	if !actor.Can(perm.ResultView) || owner == "" {
		http.Error(w, "无权访问成果", 403)
		return
	}
	id := r.URL.Query().Get("id")
	switch r.Method {
	case http.MethodGet:
		if id != "" {
			report, err := db.GetResultReport(r.Context(), actor.TenantID, owner, id)
			if err == nil && r.URL.Query().Get("format") == "markdown" {
				w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
				w.Header().Set("Cache-Control", "private, no-store")
				w.Header().Set("Content-Disposition", `attachment; filename="`+report.ID+`.md"`)
				_, _ = io.WriteString(w, exportResultMarkdown(report))
				return
			}
			resultResponse(w, report, err)
			return
		}
		q := r.URL.Query()
		limit, _ := strconv.Atoi(q.Get("limit"))
		before, _ := strconv.ParseInt(q.Get("before"), 10, 64)
		page, err := db.ListResultReports(r.Context(), actor.TenantID, owner, results.Filter{CategoryID: q.Get("categoryId"), Query: q.Get("q"), Tag: q.Get("tag"), RunID: q.Get("runId"), State: q.Get("state"), Before: before, BeforeID: q.Get("beforeId"), Limit: limit})
		resultResponse(w, page, err)
	case http.MethodPost:
		if !actor.Can(perm.ResultEdit) {
			http.Error(w, "无权写入成果", 403)
			return
		}
		if id != "" {
			if r.URL.Query().Get("action") == "append" {
				var item results.Item
				if err := readResultJSON(w, r, &item); err != nil {
					resultResponse(w, nil, err)
					return
				}
				err := db.AppendResultItem(r.Context(), actor.TenantID, owner, id, item)
				resultResponse(w, map[string]bool{"saved": err == nil}, err)
				return
			}
			var change struct {
				Version  int64           `json:"version"`
				Markdown string          `json:"markdown"`
				Data     json.RawMessage `json:"data"`
			}
			if err := readResultJSON(w, r, &change); err != nil {
				resultResponse(w, nil, err)
				return
			}
			err := db.UpdateResultContent(r.Context(), actor.TenantID, owner, id, change.Version, change.Markdown, change.Data)
			resultResponse(w, map[string]bool{"saved": err == nil}, err)
			return
		}
		var input results.Create
		if err := readResultJSON(w, r, &input); err != nil {
			resultResponse(w, nil, err)
			return
		}
		item, err := db.CreateResultReport(r.Context(), actor.TenantID, owner, r.Header.Get("Idempotency-Key"), input)
		resultResponse(w, item, err)
	default:
		http.Error(w, "请求方法不支持", 405)
	}
}

func exportResultMarkdown(r results.Report) string {
	var b strings.Builder
	b.WriteString(r.Markdown)
	if r.Markdown == "" {
		b.WriteString("# " + r.Title + "\n")
	}
	for _, item := range r.Items {
		b.WriteString("\n\n## " + item.Title + "\n\n类型：" + item.Kind + "\n\n")
		if item.Source != "" {
			b.WriteString("来源：" + item.Source + "\n\n")
		}
		if item.Author != "" {
			b.WriteString("作者：" + item.Author + "\n\n")
		}
		b.WriteString(item.Markdown)
		if len(item.Data) > 0 {
			b.WriteString("\n\n~~~json\n" + string(item.Data) + "\n~~~\n")
		}
	}
	return b.String()
}

func validateResultDestination(ctx context.Context, p operation.Principal, dest *results.Destination) error {
	if dest == nil || !dest.Enabled {
		return nil
	}
	if err := results.ValidateDestination(*dest); err != nil {
		return err
	}
	actor, err := currentPrincipal(ctx, p)
	if err != nil || !actor.Can(perm.ResultEdit) || !p.Can(string(perm.ResultEdit)) {
		return operation.ErrDenied
	}
	return db.CheckResultCategory(ctx, p.TenantID, results.Owner(p), dest.CategoryID)
}

// registerResultTools 复用统一工具入口，JS 清单和外部 MCP 均可调用；不开放任意文件路径。
func registerResultTools() error {
	const contentProperties = `"markdown":{"type":"string","maxLength":262144},"data":{}`
	defs := []struct {
		name, description, schema string
		readOnly                  bool
		execute                   operation.Executor
	}{
		{"results.create", "将正文和结构化数据保存到当前身份的成果分类", `{"type":"object","additionalProperties":false,"required":["categoryId","title"],"properties":{"categoryId":{"type":"string"},"title":{"type":"string"},"subject":{"type":"string"},"platform":{"type":"string"},"tags":{"type":"array","items":{"type":"string"}},` + contentProperties + `}}`, false, func(ctx context.Context, p operation.Principal, raw json.RawMessage) (json.RawMessage, error) {
			var input results.Create
			if json.Unmarshal(raw, &input) != nil {
				return nil, results.ErrInvalid
			}
			record, ok := operation.RecordFromContext(ctx)
			if !ok {
				return nil, operation.ErrNotExecuted
			}
			report, err := db.CreateResultReport(ctx, p.TenantID, results.Owner(p), "operation:"+record.ID, input)
			if err != nil {
				return nil, err
			}
			return json.Marshal(map[string]any{"reportId": report.ID, "state": report.State})
		}},
		{"results.append", "向当前成果逐条追加资料；同一条资料使用稳定key，不重复计数", `{"type":"object","additionalProperties":false,"required":["item"],"properties":{"reportId":{"type":"string"},"item":{"type":"object","additionalProperties":false,"required":["key","kind"],"properties":{"key":{"type":"string"},"kind":{"type":"string"},"title":{"type":"string"},"source":{"type":"string"},"author":{"type":"string"},"observedAt":{"type":"integer"},` + contentProperties + `}}}}`, false, func(ctx context.Context, p operation.Principal, raw json.RawMessage) (json.RawMessage, error) {
			var input struct {
				ReportID string       `json:"reportId"`
				Item     results.Item `json:"item"`
			}
			if json.Unmarshal(raw, &input) != nil {
				return nil, results.ErrInvalid
			}
			id, err := resolveResultID(ctx, p, input.ReportID)
			if err != nil {
				return nil, err
			}
			if err := db.AppendResultItem(ctx, p.TenantID, results.Owner(p), id, input.Item); err != nil {
				return nil, err
			}
			return json.Marshal(map[string]any{"reportId": id, "saved": true})
		}},
		{"results.update", "按版本更新成果正文，保留原始资料和任务状态", `{"type":"object","additionalProperties":false,"required":["version","markdown"],"properties":{"reportId":{"type":"string"},"version":{"type":"integer","minimum":1},` + contentProperties + `}}`, false, func(ctx context.Context, p operation.Principal, raw json.RawMessage) (json.RawMessage, error) {
			var input struct {
				ReportID string          `json:"reportId"`
				Version  int64           `json:"version"`
				Markdown string          `json:"markdown"`
				Data     json.RawMessage `json:"data"`
			}
			if json.Unmarshal(raw, &input) != nil {
				return nil, results.ErrInvalid
			}
			id, err := resolveResultID(ctx, p, input.ReportID)
			if err != nil {
				return nil, err
			}
			if err := db.UpdateResultContent(ctx, p.TenantID, results.Owner(p), id, input.Version, input.Markdown, input.Data); err != nil {
				return nil, err
			}
			return json.Marshal(map[string]any{"reportId": id, "saved": true})
		}},
		{"results.get", "读取有权访问的成果及资料；脚本内可省略reportId读取本任务成果", `{"type":"object","additionalProperties":false,"properties":{"reportId":{"type":"string"}}}`, true, func(ctx context.Context, p operation.Principal, raw json.RawMessage) (json.RawMessage, error) {
			var input struct {
				ReportID string `json:"reportId"`
			}
			if json.Unmarshal(raw, &input) != nil {
				return nil, results.ErrInvalid
			}
			id, err := resolveResultID(ctx, p, input.ReportID)
			if err != nil {
				return nil, err
			}
			report, err := db.GetResultReport(ctx, p.TenantID, results.Owner(p), id)
			if err != nil {
				return nil, err
			}
			return json.Marshal(report)
		}},
	}
	for _, d := range defs {
		permission := perm.ResultEdit
		if d.readOnly {
			permission = perm.ResultView
		}
		execute := d.execute
		governed := func(ctx context.Context, p operation.Principal, input json.RawMessage) (json.RawMessage, error) {
			output, err := execute(ctx, p, input)
			// 参数、归属和版本冲突是明确拒绝，不能把纯数据库校验失败变成未知写入隔离。
			if errors.Is(err, results.ErrInvalid) || errors.Is(err, results.ErrNotFound) || errors.Is(err, results.ErrConflict) {
				return nil, fmt.Errorf("%w: %v", operation.ErrNotExecuted, err)
			}
			return output, err
		}
		if err := integration.RegisterFunction(operations, capability.Definition{Name: d.name, Version: "1", Description: d.description, TargetKind: "function", TargetID: d.name, Permission: string(permission), ReadOnly: d.readOnly, TimeoutMS: 10000, InputSchema: json.RawMessage(d.schema)}, governed); err != nil {
			return err
		}
	}
	return nil
}
func resolveResultID(ctx context.Context, p operation.Principal, id string) (string, error) {
	if id != "" {
		return id, nil
	}
	run, ok := execution.RunFromContext(ctx)
	if !ok || run.TenantID != p.TenantID {
		return "", results.ErrInvalid
	}
	return results.RunReportID(run.TenantID, run.RunID), nil
}
