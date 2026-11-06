// Package operation 统一内部函数与外部工具调用的授权、幂等及结果语义。
package operation

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"autogov1/v2/capability"
)

type State string

const (
	Queued    State = "queued"
	Running   State = "running"
	Succeeded State = "succeeded"
	Failed    State = "failed"
	Unknown   State = "unknown"
)

var (
	ErrDenied          = errors.New("能力不存在或无权访问")
	ErrInvalid         = errors.New("操作参数无效")
	ErrConflict        = errors.New("幂等键对应的操作参数不一致")
	ErrNotFound        = errors.New("操作不存在或无权访问")
	ErrUncertain       = errors.New("操作结果未知，需要核对")
	ErrUnavailable     = errors.New("操作服务正在关闭")
	ErrNotExecuted     = errors.New("操作未开始执行")
	ErrExecutionFailed = errors.New("操作执行失败，结果已确认")
	ErrCapacity        = errors.New("工具调用已达到全局或租户预算")
)

// Principal 只能由入口认证结果构造，不能从操作参数反序列化。
type Principal struct {
	TenantID, ActorID string
	CredentialID      string
	Anonymous         bool
	Permissions       []string
}

func (p Principal) Can(permission string) bool {
	for _, v := range p.Permissions {
		if v == permission {
			return true
		}
	}
	return false
}

type Target struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}
type Request struct {
	Capability     string          `json:"capability"`
	Target         Target          `json:"target"`
	Input          json.RawMessage `json:"input"`
	IdempotencyKey string          `json:"idempotencyKey"`
}
type Record struct {
	ReadOnly          bool   `json:"readOnly,omitempty"`
	TimeoutMS         int    `json:"timeoutMs,omitempty"`
	ID                string `json:"id"`
	TenantID          string `json:"-"`
	ActorID           string `json:"actorId"`
	Capability        string `json:"capability"`
	CapabilityVersion string `json:"capabilityVersion"`
	Target            Target `json:"target"`
	State             State  `json:"state"`
	ErrorCode         string `json:"errorCode,omitempty"`
	Version           int64  `json:"version"`
	CreatedAt         int64  `json:"createdAt"`
	UpdatedAt         int64  `json:"updatedAt"`
	ResolvedBy        string `json:"resolvedBy,omitempty"`
	ResolutionNote    string `json:"resolutionNote,omitempty"`
}
type Result struct {
	Operation Record          `json:"operation"`
	Output    json.RawMessage `json:"output,omitempty"`
	Replayed  bool            `json:"replayed"`
}
type Event struct {
	ActorID     string `json:"actorId"`
	Note        string `json:"note,omitempty"`
	OperationID string `json:"operationId"`
	Sequence    int64  `json:"sequence"`
	State       State  `json:"state"`
	At          int64  `json:"at"`
	ErrorCode   string `json:"errorCode,omitempty"`
}

type Store interface {
	AcquireOperationTarget(context.Context, Record) (bool, error)
	ReleaseOperationTarget(context.Context, string, Target, string) error
	ResolveOperation(context.Context, string, string, int64, State, string, string) (Record, error)
	ReserveOperation(context.Context, Record, string, string) (Record, bool, error)
	ChangeOperation(context.Context, string, string, State, State, string) (Record, error)
	GetOperation(context.Context, string, string) (Record, error)
	ListOperations(context.Context, string, int) ([]Record, error)
	OperationEvents(context.Context, string, string) ([]Event, error)
}
type Executor func(context.Context, Principal, json.RawMessage) (json.RawMessage, error)
type Validator func(json.RawMessage) error
type binding struct {
	execute  Executor
	validate Validator
}

// Service 的绑定只在启动期修改；目标锁按租户、目标种类及标识共同隔离。
type Service struct {
	// AcquireExecution 在目标锁之前获取外部执行资源，统一嵌套调用的锁顺序。
	AcquireExecution func(context.Context, Principal, capability.Definition, Target) (context.Context, func(), error)
	OnUncertain      func(context.Context, Record)
	AuthorizeTarget  func(context.Context, Principal, capability.Definition, Target) error
	Authorize        func(context.Context, Principal, capability.Definition) error
	baseCtx          context.Context
	cancel           context.CancelFunc
	active           sync.WaitGroup
	closed           bool
	Registry         capability.Registry
	Store            Store
	mu               sync.RWMutex
	bindings         map[string]binding
	sem              chan struct{}
	orchestratorSem  chan struct{}
	locks            map[string]*targetLock
}
type targetLock struct {
	token chan struct{}
	refs  int
}

func New(store Store, concurrency int) *Service {
	if concurrency < 1 {
		concurrency = 16
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Service{baseCtx: ctx, cancel: cancel, Store: store, bindings: map[string]binding{}, sem: make(chan struct{}, concurrency), orchestratorSem: make(chan struct{}, concurrency), locks: map[string]*targetLock{}}
}
func (s *Service) Register(d capability.Definition, validate Validator, execute Executor) error {
	if validate == nil || execute == nil {
		return fmt.Errorf("能力缺少校验器或执行器")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrUnavailable
	}
	if err := s.Registry.Register(d); err != nil {
		return err
	}
	s.bindings[d.TenantID+"\x00"+d.Name] = binding{execute, validate}
	return nil
}
func allowed(p Principal, d capability.Definition) bool {
	return p.TenantID != "" && (d.TenantID == "" || d.TenantID == p.TenantID) && p.Can(d.Permission)
}

// ValidateInput 供保存定时等入口复用插件已注册的校验器，不运行工具、不创建操作。
func (s *Service) ValidateInput(p Principal, name string, input json.RawMessage) error {
	d, ok := s.Registry.GetFor(p.TenantID, name)
	if !ok || !allowed(p, d) {
		return ErrDenied
	}
	s.mu.RLock()
	b, ok := s.bindings[d.TenantID+"\x00"+name]
	s.mu.RUnlock()
	if !ok || b.validate == nil {
		return ErrDenied
	}
	if err := b.validate(input); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	return nil
}
func (s *Service) Definitions(p Principal) []capability.Definition {
	out := []capability.Definition{}
	for _, d := range s.Registry.List() {
		selected, _ := s.Registry.GetFor(p.TenantID, d.Name)
		if d.TenantID == selected.TenantID && allowed(p, d) {
			out = append(out, d)
		}
	}
	return out
}

func (s *Service) lock(ctx context.Context, key string) (func(), error) {
	s.mu.Lock()
	l := s.locks[key]
	if l == nil {
		l = &targetLock{token: make(chan struct{}, 1)}
		s.locks[key] = l
	}
	l.refs++
	s.mu.Unlock()
	drop := func() {
		s.mu.Lock()
		l.refs--
		if l.refs == 0 {
			delete(s.locks, key)
		}
		s.mu.Unlock()
	}
	select {
	case l.token <- struct{}{}:
		return func() { <-l.token; drop() }, nil
	case <-ctx.Done():
		drop()
		return nil, ctx.Err()
	}
}

// Execute 对有副作用的失败保守记为结果未知，不自动重试或假定没有执行。
func (s *Service) Execute(ctx context.Context, p Principal, req Request) (Result, error) {
	depth, _ := ctx.Value(invocationDepthKey{}).(int)
	if depth >= 8 {
		return Result{}, ErrInvalid
	}
	ctx = context.WithValue(ctx, invocationDepthKey{}, depth+1)
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return Result{}, ErrUnavailable
	}
	s.active.Add(1)
	s.mu.Unlock()
	defer s.active.Done()
	ctx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(s.baseCtx, cancel)
	defer stop()
	defer cancel()
	d, ok := s.Registry.GetFor(p.TenantID, req.Capability)
	if !ok || !allowed(p, d) {
		return Result{}, ErrDenied
	}
	if s.Authorize != nil {
		if err := s.Authorize(ctx, p, d); err != nil {
			return Result{}, ErrDenied
		}
	}
	if req.Target.Kind != d.TargetKind || (!d.DynamicTarget && req.Target.ID != d.TargetID) || req.Target.ID == "" || len(req.Target.ID) > 128 || strings.ContainsRune(req.Target.ID, '\x00') || len(req.Input) > 1<<20 || len(req.IdempotencyKey) > 96 {
		return Result{}, ErrInvalid
	}
	if d.DynamicTarget && s.AuthorizeTarget == nil {
		return Result{}, ErrDenied
	}
	if s.AuthorizeTarget != nil {
		if err := s.AuthorizeTarget(ctx, p, d, req.Target); err != nil {
			return Result{}, ErrDenied
		}
	}
	if req.IdempotencyKey == "" {
		req.IdempotencyKey = "o" + rand.Text()
	}
	if len(req.Input) == 0 {
		req.Input = json.RawMessage(`{}`)
	}
	s.mu.RLock()
	b := s.bindings[d.TenantID+"\x00"+d.Name]
	s.mu.RUnlock()
	if err := b.validate(req.Input); err != nil {
		return Result{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	var input any
	decoder := json.NewDecoder(strings.NewReader(string(req.Input)))
	decoder.UseNumber()
	if err := decoder.Decode(&input); err != nil {
		return Result{}, ErrInvalid
	}
	canonical, err := json.Marshal(struct {
		Capability, Version, Actor string
		Target                     Target
		Input                      any
	}{d.Name, d.Version, p.ActorID, req.Target, input})
	if err != nil {
		return Result{}, ErrInvalid
	}
	digest := sha256.Sum256(canonical)
	now := time.Now().UnixMilli()
	record := Record{ReadOnly: d.ReadOnly, TimeoutMS: d.TimeoutMS, ID: "o" + rand.Text(), TenantID: p.TenantID, ActorID: p.ActorID, Capability: d.Name, CapabilityVersion: d.Version, Target: req.Target, State: Queued, Version: 1, CreatedAt: now, UpdatedAt: now}
	if s.Store == nil {
		return Result{}, fmt.Errorf("操作存储未就绪")
	}
	record, created, err := s.Store.ReserveOperation(ctx, record, req.IdempotencyKey, hex.EncodeToString(digest[:]))
	if err != nil {
		return Result{}, err
	}
	if !created {
		var output json.RawMessage
		if record.State == Succeeded {
			if store, ok := s.Store.(ResultStore); ok {
				var err error
				output, err = store.OperationOutput(ctx, p.TenantID, record.ID)
				if err != nil {
					return Result{Operation: record, Replayed: true}, err
				}
			}
		}
		return Result{Operation: record, Output: output, Replayed: true}, nil
	}
	ctx = WithRecord(ctx, record)
	if s.AcquireExecution != nil {
		resourceCtx, release, err := s.AcquireExecution(ctx, p, d, req.Target)
		if err != nil {
			if release != nil {
				release()
			}
			return s.finishQueued(record, "execution_resource_unavailable")
		}
		if release == nil || resourceCtx == nil {
			if release != nil {
				release()
			}
			return s.finishQueued(record, "execution_resource_invalid")
		}
		defer release()
		ctx = resourceCtx
	}
	waitCtx, waitCancel := context.WithTimeout(ctx, 5*time.Second)
	defer waitCancel()
	// 等待并发名额也受调用方取消约束；未执行的操作可明确记为失败。
	budget := s.sem
	if d.Orchestrator {
		budget = s.orchestratorSem
	}
	select {
	case budget <- struct{}{}:
		defer func() { <-budget }()
	case <-waitCtx.Done():
		return s.finishQueued(record, "canceled_before_start")
	}
	lockKey := p.TenantID + "\x00" + req.Target.Kind + "\x00" + req.Target.ID
	unlock, err := s.lock(waitCtx, lockKey)
	if err != nil {
		return s.finishQueued(record, "canceled_before_start")
	}
	defer unlock()
	if ctx.Err() != nil {
		return s.finishQueued(record, "canceled_before_start")
	}
	claimed, err := s.Store.AcquireOperationTarget(ctx, record)
	if err != nil {
		return Result{Operation: record}, err
	}
	if !claimed {
		return s.finishQueued(record, "target_busy")
	}
	if s.Authorize != nil {
		if authErr := s.Authorize(ctx, p, d); authErr != nil {
			cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
			_ = s.Store.ReleaseOperationTarget(cleanupCtx, p.TenantID, req.Target, record.ID)
			cleanupCancel()
			return s.finishQueued(record, "authorization_revoked")
		}
	}
	if s.AuthorizeTarget != nil {
		if err := s.AuthorizeTarget(ctx, p, d, req.Target); err != nil {
			cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
			_ = s.Store.ReleaseOperationTarget(cleanupCtx, p.TenantID, req.Target, record.ID)
			cleanupCancel()
			return s.finishQueued(record, "target_authorization_revoked")
		}
	}
	running, err := s.Store.ChangeOperation(ctx, p.TenantID, record.ID, Queued, Running, "")
	if err != nil {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		_ = s.Store.ReleaseOperationTarget(cleanupCtx, p.TenantID, req.Target, record.ID)
		cleanupCancel()
		if errors.Is(err, ErrCapacity) {
			result, finishErr := s.finishQueued(record, "tenant_capacity")
			if finishErr != nil {
				return result, finishErr
			}
			return result, ErrCapacity
		}
		return Result{}, err
	}
	record = running
	ctx = WithRecord(ctx, record)
	execCtx, cancel := context.WithTimeout(ctx, time.Duration(d.TimeoutMS)*time.Millisecond)
	var output json.RawMessage
	var execErr error
	if guard, ok := s.Store.(ExecutionGuard); ok {
		if err := guard.CheckOperationStart(execCtx, p.TenantID, record.ID, record.Version); err != nil {
			execErr = fmt.Errorf("%w: 执行预约已变化", ErrNotExecuted)
		}
	}
	if execErr == nil {
		output, execErr = executeSafely(execCtx, b.execute, p, req.Input)
	}
	if execErr == nil {
		execErr = execCtx.Err()
	}
	cancel()
	state, code := Succeeded, ""
	if execErr != nil {
		state, code = Unknown, "execution_uncertain"
		if d.ReadOnly || errors.Is(execErr, ErrNotExecuted) || errors.Is(execErr, ErrExecutionFailed) {
			state, code = Failed, "execution_failed"
		}
	}
	if len(output) > 2<<20 || (len(output) > 0 && !json.Valid(output)) {
		state, code = Unknown, "invalid_output"
		output = nil
		if d.ReadOnly {
			state = Failed
		}
	}
	// 客户端取消后仍尝试保存终态，记录不能随请求上下文一起丢失。
	finishCtx, finishCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer finishCancel()
	var finished Record
	if store, ok := s.Store.(ResultStore); ok {
		persisted := output
		if state != Succeeded {
			persisted = nil
		}
		finished, err = store.ChangeOperationResult(finishCtx, p.TenantID, record.ID, Running, state, code, persisted)
	} else {
		finished, err = s.Store.ChangeOperation(finishCtx, p.TenantID, record.ID, Running, state, code)
	}
	if err != nil {
		record.State = Unknown
		record.ErrorCode = "journal_unavailable"
		if s.OnUncertain != nil {
			s.OnUncertain(ctx, record)
		}
		return Result{Operation: record}, err
	}
	if state == Unknown && s.OnUncertain != nil {
		s.OnUncertain(ctx, finished)
	}
	if state != Succeeded {
		output = nil
	}
	return Result{Operation: finished, Output: output}, nil
}

// Shutdown 先拒绝新调用并取消在途执行，再等待终态保存；超时不意味着外部副作用已撤销。
func (s *Service) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	s.closed = true
	s.cancel()
	s.mu.Unlock()
	done := make(chan struct{})
	go func() { s.active.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Service) finishQueued(r Record, code string) (Result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	record, err := s.Store.ChangeOperation(ctx, r.TenantID, r.ID, Queued, Failed, code)
	return Result{Operation: record}, err
}
func executeSafely(ctx context.Context, fn Executor, p Principal, input json.RawMessage) (out json.RawMessage, err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("执行器内部异常")
		}
	}()
	return fn(ctx, p, input)
}
