// Package results 定义平台无关的成果归档；不控制设备，也不决定手机任务是否成功。
package results

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"autogov1/v2/core/execution"
	"autogov1/v2/core/operation"
)

var (
	ErrInvalid  = errors.New("成果参数无效")
	ErrNotFound = errors.New("成果或分类不存在，或当前身份无权访问")
	ErrConflict = errors.New("成果版本或幂等参数已变化，请重新加载")
)

const DefaultTitle = "{日期} · {业务对象} · {工作流名称}"

const DestinationSchema = `{"type":"object","additionalProperties":false,"required":["enabled"],"properties":{"enabled":{"type":"boolean"},"categoryId":{"type":"string","maxLength":64},"titleTemplate":{"type":"string","maxLength":512},"subject":{"type":"string","maxLength":128},"tags":{"type":"array","maxItems":20,"uniqueItems":true,"items":{"type":"string","minLength":1,"maxLength":48}}}}`

// Destination 是用户选择的固定归档位置，分类由用户管理，不能由模型随意创建。
type Destination struct {
	Enabled       bool     `json:"enabled"`
	CategoryID    string   `json:"categoryId"`
	TitleTemplate string   `json:"titleTemplate"`
	Subject       string   `json:"subject"`
	Tags          []string `json:"tags,omitempty"`
}

type Category struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Version   int64  `json:"version"`
	Archived  bool   `json:"archived"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

type Report struct {
	ID             string          `json:"id"`
	CategoryID     string          `json:"categoryId"`
	Title          string          `json:"title"`
	Subject        string          `json:"subject"`
	Platform       string          `json:"platform"`
	Tags           []string        `json:"tags"`
	RunID          string          `json:"runId,omitempty"`
	DeviceID       string          `json:"deviceId,omitempty"`
	Workflow       string          `json:"workflow,omitempty"`
	State          string          `json:"state"`
	ExecutionState string          `json:"executionState,omitempty"`
	SuccessBy      string          `json:"successBy,omitempty"`
	Version        int64           `json:"version"`
	CreatedAt      int64           `json:"createdAt"`
	UpdatedAt      int64           `json:"updatedAt"`
	Markdown       string          `json:"markdown"`
	Data           json.RawMessage `json:"data,omitempty"`
	Items          []Item          `json:"items,omitempty"`
}

type Item struct {
	Key        string          `json:"key"`
	Kind       string          `json:"kind"` // observation、action、analysis 等由来源显式声明。
	Title      string          `json:"title"`
	Source     string          `json:"source"`
	Author     string          `json:"author"`
	ObservedAt int64           `json:"observedAt"`
	Markdown   string          `json:"markdown"`
	Data       json.RawMessage `json:"data,omitempty"`
}

type Create struct {
	CategoryID string          `json:"categoryId"`
	Title      string          `json:"title"`
	Subject    string          `json:"subject"`
	Platform   string          `json:"platform"`
	Tags       []string        `json:"tags,omitempty"`
	Markdown   string          `json:"markdown"`
	Data       json.RawMessage `json:"data,omitempty"`
}

type Filter struct {
	CategoryID, Query, Tag, RunID, State string
	Before                               int64
	BeforeID                             string
	Limit                                int
}
type Page struct {
	Items      []Report `json:"items"`
	NextBefore int64    `json:"nextBefore,omitempty"`
	NextID     string   `json:"nextId,omitempty"`
	HasMore    bool     `json:"hasMore"`
}

// Owner 同一租户内仍按发起身份隔离，不把“租户管理员”自动等同于其他人的私有成果所有者。
func Owner(p operation.Principal) string {
	if p.ActorID != "" {
		return p.ActorID
	}
	if p.CredentialID != "" {
		return "card:" + p.CredentialID
	}
	if p.Anonymous {
		return "anonymous"
	}
	return ""
}

func ValidateDestination(d Destination) error {
	if !d.Enabled {
		return nil
	}
	if d.CategoryID == "" || len(d.CategoryID) > 64 || utf8.RuneCountInString(d.Subject) > 128 || len(d.Tags) > 20 || len(d.TitleTemplate) > 512 {
		return ErrInvalid
	}
	for _, tag := range d.Tags {
		if strings.TrimSpace(tag) == "" || utf8.RuneCountInString(tag) > 48 {
			return ErrInvalid
		}
	}
	t := d.TitleTemplate
	for _, token := range []string{"{日期}", "{业务对象}", "{工作流名称}", "{设备}"} {
		t = strings.ReplaceAll(t, token, "")
	}
	if strings.ContainsAny(t, "{}") {
		return fmt.Errorf("%w: 名称规则只支持日期、业务对象、工作流名称和设备", ErrInvalid)
	}
	return nil
}

func ValidateCreate(c Create) error {
	if c.CategoryID == "" || len(c.CategoryID) > 64 || strings.TrimSpace(c.Title) == "" || utf8.RuneCountInString(c.Title) > 256 || utf8.RuneCountInString(c.Subject) > 128 || len(c.Platform) > 64 || len(c.Markdown) > 256<<10 || len(c.Data) > 256<<10 {
		return ErrInvalid
	}
	if len(c.Data) > 0 && !json.Valid(c.Data) {
		return ErrInvalid
	}
	return ValidateDestination(Destination{Enabled: true, CategoryID: c.CategoryID, Subject: c.Subject, Tags: c.Tags})
}

func ValidateItem(i Item) error {
	if i.Key == "" || len(i.Key) > 128 || i.Kind == "" || len(i.Kind) > 48 || utf8.RuneCountInString(i.Title) > 256 || len(i.Source) > 2048 || len(i.Author) > 256 || i.ObservedAt < 0 || len(i.Markdown) > 128<<10 || len(i.Data) > 128<<10 || (len(i.Data) > 0 && !json.Valid(i.Data)) {
		return ErrInvalid
	}
	return nil
}

// Attach 将归档意图放入已有的提交快照；与 Run 同事务落库，取消和重启也不会丢失归档位置。
func Attach(snapshot *execution.Snapshot, p operation.Principal, d *Destination) error {
	if d == nil || !d.Enabled {
		return nil
	}
	if err := ValidateDestination(*d); err != nil {
		return err
	}
	owner := Owner(p)
	if snapshot == nil || p.TenantID == "" || owner == "" || len(owner) > 128 {
		return ErrInvalid
	}
	if snapshot.References == nil {
		snapshot.References = map[string]string{}
	}
	body, _ := json.Marshal(d)
	snapshot.References["resultDestination"] = string(body)
	snapshot.References["resultOwner"] = owner
	return nil
}

func Title(d Destination, flow, device string, at int64) string {
	t := d.TitleTemplate
	if t == "" {
		t = DefaultTitle
	}
	subject := d.Subject
	if subject == "" {
		subject = device
	}
	date := time.UnixMilli(at).In(time.FixedZone("Asia/Shanghai", 8*3600)).Format("2006-01-02")
	t = strings.NewReplacer("{日期}", date, "{业务对象}", subject, "{工作流名称}", flow, "{设备}", device).Replace(t)
	r := []rune(t)
	if len(r) > 256 {
		t = string(r[:256])
	}
	return t
}

func RunReportID(tenant, run string) string {
	h := sha256.Sum256([]byte(tenant + "\x00" + run))
	return "rr" + hex.EncodeToString(h[:20])
}

// ExecutionState 保留“运行结束”和“业务已验证”的区别，报告归档不提升原任务的成功等级。
func ExecutionState(state execution.State) string {
	switch state {
	case execution.Succeeded, execution.Completed:
		return "ready"
	case execution.Failed:
		return "failed"
	case execution.Canceled:
		return "canceled"
	case execution.Interrupted:
		return "interrupted"
	default:
		return "collecting"
	}
}
