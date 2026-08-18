package action

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

// numeric 是内置数值动作共享的载荷：一个 key 加一个可选的整数增量。
// 为了不破坏既有 Incr/Decr 的纯字符串载荷契约，这里单独定义一套数值动作，
// 调用方传 {"key":"...","delta":N} 或省略 delta（按 1 处理）。
type numeric struct {
	Key   string `json:"key"`
	Delta int64  `json:"delta,omitempty"`
}

// keyed 是只带 key 的载荷，用于 set/get/remove/has 等键值动作。
type keyed struct {
	Key   string          `json:"key"`
	Value json.RawMessage `json:"value,omitempty"`
}

// numericOut 是数值动作的统一产物，便于观测前后值与变更量。
type numericOut struct {
	Key   string `json:"key"`
	From  int64  `json:"from"`
	To    int64  `json:"to"`
	Delta int64  `json:"delta"`
}

// decodeNumeric 把载荷解析为 numeric；delta 默认按 1，但显式给 0 时保留 0
// （数值动作各自决定 0 是否合法，例如 Multiply 视 0 为非法因子）。
func decodeNumeric(in json.RawMessage) (numeric, error) {
	n := numeric{Delta: 1}
	if len(in) == 0 {
		return n, errors.New("missing key")
	}
	if err := json.Unmarshal(in, &n); err != nil {
		return n, err
	}
	if n.Key == "" {
		return n, errors.New("missing key")
	}
	return n, nil
}

// decodeKeyed 把载荷解析为 keyed。
func decodeKeyed(in json.RawMessage) (keyed, error) {
	var k keyed
	if len(in) == 0 {
		return k, errors.New("missing key")
	}
	if err := json.Unmarshal(in, &k); err != nil {
		return k, err
	}
	if k.Key == "" {
		return k, errors.New("missing key")
	}
	return k, nil
}

// numResult 把一次数值动作的结果编码为 JSON。
func numResult(key string, from, to, delta int64) (json.RawMessage, error) {
	return Encode(numericOut{Key: key, From: from, To: to, Delta: delta})
}

// Set 把 key 对应的计数器设为指定值并返回前后差值。
// 载荷为 {"key":"...","delta":V}，delta 即目标值。
func (b *Builtin) Set(_ context.Context, in json.RawMessage) (json.RawMessage, error) {
	n, err := decodeNumeric(in)
	if err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	from := b.counters[n.Key]
	to := n.Delta
	b.counters[n.Key] = to
	return numResult(n.Key, from, to, to-from)
}

// Add 把 key 对应的计数器加上 delta（可为负）并返回新值。
func (b *Builtin) Add(_ context.Context, in json.RawMessage) (json.RawMessage, error) {
	n, err := decodeNumeric(in)
	if err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	from := b.counters[n.Key]
	to := from + n.Delta
	b.counters[n.Key] = to
	return numResult(n.Key, from, to, n.Delta)
}

// Multiply 把 key 对应的计数器乘以 factor 并返回新值。
// factor 经 delta 字段传入，0 视为非法（避免把状态清零造成歧义）。
func (b *Builtin) Multiply(_ context.Context, in json.RawMessage) (json.RawMessage, error) {
	n, err := decodeNumeric(in)
	if err != nil {
		return nil, err
	}
	if n.Delta == 0 {
		return nil, errors.New("zero factor")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	from := b.counters[n.Key]
	to := from * n.Delta
	b.counters[n.Key] = to
	return numResult(n.Key, from, to, to-from)
}

// BoundedIncr 把 key 对应的计数器加一，但不超过 cap；到顶则失败。
// 载荷为 {"key":"...","delta":cap}，delta 字段在此复用为上限。
func (b *Builtin) BoundedIncr(_ context.Context, in json.RawMessage) (json.RawMessage, error) {
	n, err := decodeNumeric(in)
	if err != nil {
		return nil, err
	}
	cap := n.Delta
	if cap < 1 {
		cap = 1
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	from := b.counters[n.Key]
	if from >= cap {
		return nil, errors.New("capacity reached")
	}
	to := from + 1
	b.counters[n.Key] = to
	return numResult(n.Key, from, to, 1)
}

// Threshold 报告 key 对应的计数器是否已达到 delta 阈值；不修改状态。
// 达到返回成功，否则返回错误，便于编排“条件门”步骤。
func (b *Builtin) Threshold(_ context.Context, in json.RawMessage) (json.RawMessage, error) {
	n, err := decodeNumeric(in)
	if err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	cur := b.counters[n.Key]
	out, _ := Encode(struct {
		Key     string `json:"key"`
		Value   int64  `json:"value"`
		Need    int64  `json:"need"`
		Reached bool   `json:"reached"`
	}{Key: n.Key, Value: cur, Need: n.Delta, Reached: cur >= n.Delta})
	if cur < n.Delta {
		return out, errors.New("below threshold")
	}
	return out, nil
}

// Push 把 value 推入以 key 命名的列表尾部，返回新长度。
// 载荷为 {"key":"list名","value":"..."}，缺省 key 走 _default。
func (b *Builtin) Push(_ context.Context, in json.RawMessage) (json.RawMessage, error) {
	var k struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(in, &k); err != nil {
		return nil, err
	}
	if k.Key == "" {
		k.Key = "_default"
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lists[k.Key] = append(b.lists[k.Key], k.Value)
	return Encode(struct {
		List string `json:"list"`
		Len  int    `json:"len"`
	}{List: k.Key, Len: len(b.lists[k.Key])})
}

// Pop 弹出以 key 命名的列表尾部元素，作为 Push 的补偿，返回新长度。
func (b *Builtin) Pop(_ context.Context, in json.RawMessage) (json.RawMessage, error) {
	var k keyed
	if len(in) > 0 {
		if err := json.Unmarshal(in, &k); err != nil {
			return nil, err
		}
	}
	if k.Key == "" {
		k.Key = "_default"
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	cur := b.lists[k.Key]
	if n := len(cur); n > 0 {
		b.lists[k.Key] = cur[:n-1]
	}
	return Encode(struct {
		List string `json:"list"`
		Len  int    `json:"len"`
	}{List: k.Key, Len: len(b.lists[k.Key])})
}

// ListOf 返回以 key 命名的列表的拷贝；不存在返回空切片。
func (b *Builtin) ListOf(key string) []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	cur := b.lists[key]
	out := make([]string, len(cur))
	copy(out, cur)
	return out
}

// ListLen 返回以 key 命名的列表长度。
func (b *Builtin) ListLen(key string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.lists[key])
}

// Has 报告 key 是否在计数器集合里出现。
func (b *Builtin) Has(key string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	_, ok := b.counters[key]
	return ok
}

// CounterValue 返回 key 的计数器值（不存在的 key 返回 0）。
func (b *Builtin) CounterValue(key string) int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.counters[key]
}

// SnapshotCounters 返回全部计数器的副本。
func (b *Builtin) SnapshotCounters() map[string]int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make(map[string]int64, len(b.counters))
	for k, v := range b.counters {
		out[k] = v
	}
	return out
}

// SnapshotLists 返回全部列表的副本。
func (b *Builtin) SnapshotLists() map[string][]string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make(map[string][]string, len(b.lists))
	for k, v := range b.lists {
		cp := make([]string, len(v))
		copy(cp, v)
		out[k] = cp
	}
	return out
}

// ImportCounters 用给定 map 覆盖内置计数器，便于在恢复后把外部状态灌入。
func (b *Builtin) ImportCounters(m map[string]int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.counters = make(map[string]int64, len(m))
	for k, v := range m {
		b.counters[k] = v
	}
}

// ImportLists 用给定 map 覆盖内置列表。
func (b *Builtin) ImportLists(m map[string][]string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lists = make(map[string][]string, len(m))
	for k, v := range m {
		cp := make([]string, len(v))
		copy(cp, v)
		b.lists[k] = cp
	}
}

// FormatCounters 把计数器集合渲染成 “key=value” 按字典序排列的多行串。
// 供运维页与日志使用，避免在热路径引入额外依赖。
func FormatCounters(m map[string]int64) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sortStrings(keys)
	var sb strings.Builder
	for _, k := range keys {
		sb.WriteString(k)
		sb.WriteByte('=')
		sb.WriteString(strconv.FormatInt(m[k], 10))
		sb.WriteByte('\n')
	}
	return sb.String()
}

// sortStrings 对字符串切片做简单插入排序，保持无外部依赖且确定。
func sortStrings(a []string) {
	for i := 1; i < len(a); i++ {
		j := i
		for j > 0 && a[j-1] > a[j] {
			a[j-1], a[j] = a[j], a[j-1]
			j--
		}
	}
}
