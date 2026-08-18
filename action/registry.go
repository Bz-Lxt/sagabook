package action

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/Bz-Lxt/sagabook/types"
)

// Registry 是动作名到实现的映射。
type Registry struct {
	mu sync.Mutex
	m  map[string]Action
}

// NewRegistry 构造一个空注册表。
func NewRegistry() *Registry { return &Registry{m: map[string]Action{}} }

// Register 注册或覆盖一个动作。name 与 a 为空时返回错误而非写入。
func (r *Registry) Register(name string, a Action) error {
	if name == "" {
		return types.ErrInvalid
	}
	if a == nil {
		return types.ErrInvalid
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[name] = a
	return nil
}

// MustRegister 是 Register 的 panic 变体，仅用于已知合法的常量注册。
func (r *Registry) MustRegister(name string, a Action) {
	if err := r.Register(name, a); err != nil {
		panic(err)
	}
}

// Lookup 查找一个动作；不存在返回 false。
func (r *Registry) Lookup(name string) (Action, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.m[name]
	return a, ok
}

// Has 报告动作是否已注册。
func (r *Registry) Has(name string) bool {
	_, ok := r.Lookup(name)
	return ok
}

// Execute 直接按名执行动作；未注册返回 ErrNotFound。
func (r *Registry) Execute(ctx context.Context, name string, in json.RawMessage) (json.RawMessage, error) {
	a, ok := r.Lookup(name)
	if !ok {
		return nil, types.Wrap(types.ErrNotFound, nil)
	}
	return a(ctx, in)
}

// Names 返回已注册的全部动作名（未排序）。
func (r *Registry) Names() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.m))
	for k := range r.m {
		out = append(out, k)
	}
	return out
}

// Len 返回已注册动作数。
func (r *Registry) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.m)
}

// Clone 返回一个内容相同的新注册表。
func (r *Registry) Clone() *Registry {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := NewRegistry()
	for k, v := range r.m {
		out.m[k] = v
	}
	return out
}
