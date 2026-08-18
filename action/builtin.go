package action

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
)

// Builtin 是一组带共享状态的内置确定性动作。计数器与列表跨 saga 共享，
// 靠调用方传入的 key 区分，便于在测试里观察“正向 + 补偿”是否真正抵消。
type Builtin struct {
	mu       sync.Mutex
	counters map[string]int64
	lists    map[string][]string
}

// NewBuiltin 构造一个空的内置动作集。
func NewBuiltin() *Builtin {
	return &Builtin{
		counters: map[string]int64{},
		lists:    map[string][]string{},
	}
}

// Register 把全部内置动作注册到 r。
func (b *Builtin) Register(r *Registry) {
	r.MustRegister("noop", b.Noop)
	r.MustRegister("echo", b.Echo)
	r.MustRegister("fail", b.Fail)
	r.MustRegister("incr", b.Incr)
	r.MustRegister("decr", b.Decr)
	r.MustRegister("append", b.Append)
	r.MustRegister("truncate", b.Truncate)
	r.MustRegister("constant", b.Constant)
	r.MustRegister("set", b.Set)
	r.MustRegister("add", b.Add)
	r.MustRegister("multiply", b.Multiply)
	r.MustRegister("bounded_incr", b.BoundedIncr)
	r.MustRegister("threshold", b.Threshold)
	r.MustRegister("push", b.Push)
	r.MustRegister("pop", b.Pop)
}

// Noop 原样返回输入，永远成功。
func (b *Builtin) Noop(_ context.Context, in json.RawMessage) (json.RawMessage, error) {
	return CopyInput(in), nil
}

// Echo 原样返回输入。
func (b *Builtin) Echo(_ context.Context, in json.RawMessage) (json.RawMessage, error) {
	return CopyInput(in), nil
}

// Fail 总是返回错误，用于触发补偿。
func (b *Builtin) Fail(_ context.Context, _ json.RawMessage) (json.RawMessage, error) {
	return nil, errors.New("action fail")
}

// Incr 把 key 对应的计数器加一并返回新值。载荷为 JSON 字符串 key。
func (b *Builtin) Incr(_ context.Context, in json.RawMessage) (json.RawMessage, error) {
	key, err := DecodeString(in)
	if err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.counters[key]++
	return Encode(struct {
		Key   string `json:"key"`
		Value int64  `json:"value"`
	}{Key: key, Value: b.counters[key]})
}

// Decr 把 key 对应的计数器减一并返回新值，作为 incr 的补偿。
func (b *Builtin) Decr(_ context.Context, in json.RawMessage) (json.RawMessage, error) {
	key, err := DecodeString(in)
	if err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.counters[key]--
	return Encode(struct {
		Key   string `json:"key"`
		Value int64  `json:"value"`
	}{Key: key, Value: b.counters[key]})
}

// Append 把 value 追加到 list 名下的共享列表，返回新长度。载荷为 JSON 字符串 value。
func (b *Builtin) Append(_ context.Context, in json.RawMessage) (json.RawMessage, error) {
	val, err := DecodeString(in)
	if err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lists["_default"] = append(b.lists["_default"], val)
	return Encode(struct {
		List string `json:"list"`
		Len  int    `json:"len"`
	}{List: "_default", Len: len(b.lists["_default"])})
}

// Truncate 弹出共享列表末尾元素，作为 append 的补偿，返回新长度。
func (b *Builtin) Truncate(_ context.Context, _ json.RawMessage) (json.RawMessage, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	cur := b.lists["_default"]
	if n := len(cur); n > 0 {
		b.lists["_default"] = cur[:n-1]
	}
	return Encode(struct {
		List string `json:"list"`
		Len  int    `json:"len"`
	}{List: "_default", Len: len(b.lists["_default"])})
}

// Constant 返回构造时登记的常量值，便于做“只读侧效应”步骤。
func (b *Builtin) Constant(_ context.Context, in json.RawMessage) (json.RawMessage, error) {
	return CopyInput(in), nil
}

// Value 返回 key 对应的计数器当前值。
func (b *Builtin) Value(key string) int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.counters[key]
}

// List 返回共享列表的拷贝。
func (b *Builtin) List() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]string, len(b.lists["_default"]))
	copy(out, b.lists["_default"])
	return out
}

// Keys 返回所有计数器 key。
func (b *Builtin) Keys() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]string, 0, len(b.counters))
	for k := range b.counters {
		out = append(out, k)
	}
	return out
}

// Reset 清空全部共享状态。
func (b *Builtin) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.counters = map[string]int64{}
	b.lists = map[string][]string{}
}
