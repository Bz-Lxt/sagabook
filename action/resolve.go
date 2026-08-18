package action

import (
	"context"
	"encoding/json"

	"github.com/Bz-Lxt/sagabook/types"
)

// Resolve 查找动作；未注册返回 ErrNotFound。
func Resolve(r *Registry, name string) (Action, error) {
	if r == nil {
		return nil, types.ErrNotFound
	}
	a, ok := r.Lookup(name)
	if !ok {
		return nil, types.Wrap(types.ErrNotFound, nil)
	}
	return a, nil
}

// MustResolve 是 Resolve 的 panic 变体。
func MustResolve(r *Registry, name string) Action {
	a, err := Resolve(r, name)
	if err != nil {
		panic(err)
	}
	return a
}

// ExecuteResolved 先解析再执行；未注册返回 ErrNotFound。
func ExecuteResolved(ctx context.Context, r *Registry, name string, in json.RawMessage) (json.RawMessage, error) {
	a, err := Resolve(r, name)
	if err != nil {
		return nil, err
	}
	return a(ctx, in)
}

// SafeExecute 在动作 panic 时恢复并返回错误，保证引擎不会因动作崩溃而中断。
func SafeExecute(ctx context.Context, a Action, in json.RawMessage) (out json.RawMessage, err error) {
	if a == nil {
		return nil, types.ErrInvalid
	}
	defer func() {
		if r := recover(); r != nil {
			err = types.ErrInvalid
			out = nil
		}
	}()
	return a(ctx, in)
}

// ExecuteOrNoop 在 name 为空时按 Noop 处理，否则执行已注册动作。
func ExecuteOrNoop(ctx context.Context, r *Registry, name string, in json.RawMessage) (json.RawMessage, error) {
	if name == "" {
		return CopyInput(in), nil
	}
	return ExecuteResolved(ctx, r, name, in)
}
