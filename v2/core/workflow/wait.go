package workflow

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"
)

var ErrWait = errors.New("等待节点不存在、已结束或版本冲突")

type WaitSpec struct {
	Kind           string `json:"kind"`
	Reference      string `json:"reference,omitempty"`
	SaveAs         string `json:"saveAs,omitempty"`
	TimeoutSeconds int64  `json:"timeoutSeconds"`
}
type Wait struct {
	ID        string          `json:"id"`
	TenantID  string          `json:"-"`
	RunID     string          `json:"runId"`
	Step      int             `json:"step"`
	Kind      string          `json:"kind"`
	State     string          `json:"state"`
	Version   int64           `json:"version"`
	ExpiresAt int64           `json:"expiresAt"`
	Output    json.RawMessage `json:"output,omitempty"`
}
type WaitRepository interface {
	CreateWait(context.Context, Wait, string) error
	GetWait(context.Context, string, string) (Wait, error)
	RunWaits(context.Context, string, string) ([]Wait, error)
	ResolveWait(context.Context, string, string, int64, json.RawMessage, string) (Wait, error)
	CallbackWait(context.Context, string, json.RawMessage) (Wait, error)
}
type WaitService struct{ Repository WaitRepository }

func (s WaitService) Open(ctx context.Context, tenant, run string, step int, spec WaitSpec) (Wait, string, error) {
	if tenant == "" || run == "" || step < 0 || (spec.Kind != "human" && spec.Kind != "callback") || spec.TimeoutSeconds < 1 || spec.TimeoutSeconds > 7*24*3600 {
		return Wait{}, "", ErrWait
	}
	token := rand.Text() + rand.Text()
	hash := sha256.Sum256([]byte(token))
	w := Wait{ID: "wait" + rand.Text(), TenantID: tenant, RunID: run, Step: step, Kind: spec.Kind, State: "pending", Version: 1, ExpiresAt: time.Now().Add(time.Duration(spec.TimeoutSeconds) * time.Second).UnixMilli()}
	if err := s.Repository.CreateWait(ctx, w, hex.EncodeToString(hash[:])); err != nil {
		return Wait{}, "", err
	}
	return w, token, nil
}
func (s WaitService) Await(ctx context.Context, tenant, run, id string) (json.RawMessage, error) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		w, err := s.Repository.GetWait(ctx, tenant, id)
		if err != nil || w.RunID != run {
			return nil, ErrWait
		}
		if w.State == "returned" {
			return w.Output, nil
		}
		if w.State != "pending" || time.Now().UnixMilli() >= w.ExpiresAt {
			return nil, ErrWait
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}
