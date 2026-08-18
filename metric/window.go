package metric

import "sync"

// Window 是一个固定长度的环形滑动窗口，记录最近 N 个采样值。
// 用于计算近期的成功率、延迟分位等，避免被历史长尾拉偏。
type Window struct {
	mu   sync.Mutex
	buf  []int64
	head int
	used int
	cap  int
}

// NewWindow 构造一个容量为 cap 的滑动窗口；cap<1 按 16。
func NewWindow(cap int) *Window {
	if cap < 1 {
		cap = 16
	}
	return &Window{buf: make([]int64, cap), cap: cap}
}

// Push 把一个采样值写入窗口；满则覆盖最老的。
func (w *Window) Push(v int64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.used < w.cap {
		w.buf[w.used] = v
		w.used++
		return
	}
	w.buf[w.head] = v
	w.head = (w.head + 1) % w.cap
}

// Values 返回窗口内当前采样值按写入顺序的拷贝。
func (w *Window) Values() []int64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make([]int64, w.used)
	if w.used < w.cap {
		copy(out, w.buf[:w.used])
		return out
	}
	copy(out, w.buf[w.head:])
	copy(out[w.cap-w.head:], w.buf[:w.head])
	return out
}

// Sum 返回窗口内采样值之和。
func (w *Window) Sum() int64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	var s int64
	for i := 0; i < w.used; i++ {
		s += w.buf[i]
	}
	return s
}

// Avg 返回窗口内采样值的平均；空窗口返回 0。
func (w *Window) Avg() float64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.used == 0 {
		return 0
	}
	var s int64
	for i := 0; i < w.used; i++ {
		s += w.buf[i]
	}
	return float64(s) / float64(w.used)
}

// Min 返回窗口内最小采样值；空返回 0。
func (w *Window) Min() int64 {
	ws := w.Values()
	if len(ws) == 0 {
		return 0
	}
	m := ws[0]
	for _, v := range ws[1:] {
		if v < m {
			m = v
		}
	}
	return m
}

// Max 返回窗口内最大采样值；空返回 0。
func (w *Window) Max() int64 {
	ws := w.Values()
	if len(ws) == 0 {
		return 0
	}
	m := ws[0]
	for _, v := range ws[1:] {
		if v > m {
			m = v
		}
	}
	return m
}

// Len 返回当前窗口内采样个数。
func (w *Window) Len() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.used
}

// Clear 清空窗口。
func (w *Window) Clear() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.head = 0
	w.used = 0
}

// SuccessRate 是一个面向布尔结果的滑动窗口成功率计量。
// 用 1/0 表示成功/失败，写入 Window 后由 Sum/used 得到近期成功率。
type SuccessRate struct {
	w *Window
}

// NewSuccessRate 构造一个容量为 cap 的成功率窗口。
func NewSuccessRate(cap int) *SuccessRate { return &SuccessRate{w: NewWindow(cap)} }

// Observe 记录一次结果。
func (s *SuccessRate) Observe(ok bool) {
	if ok {
		s.w.Push(1)
		return
	}
	s.w.Push(0)
}

// Rate 返回近期的成功率（0..1）。
func (s *SuccessRate) Rate() float64 {
	if s.w.Len() == 0 {
		return 0
	}
	return float64(s.w.Sum()) / float64(s.w.Len())
}

// Count 返回窗口内样本数。
func (s *SuccessRate) Count() int { return s.w.Len() }

// Histogram 是一个固定桶的直方图，按预设边界把采样值分桶计数。
type Histogram struct {
	mu     sync.Mutex
	bounds []int64
	counts []int64
	total  int64
}

// NewHistogram 构造一个边界为 bounds 的直方图。
// bounds 必须升序；采样值 v 落入最后一个 v>bounds[i] 的桶。
// 超出最大边界的样本计入末尾桶。
func NewHistogram(bounds []int64) *Histogram {
	if len(bounds) == 0 {
		bounds = []int64{1, 10, 100}
	}
	cp := make([]int64, len(bounds))
	copy(cp, bounds)
	return &Histogram{bounds: cp, counts: make([]int64, len(cp)+1)}
}

// Observe 把一个采样值并入直方图。
func (h *Histogram) Observe(v int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	idx := 0
	for i, b := range h.bounds {
		if v > b {
			idx = i + 1
		} else {
			break
		}
	}
	h.counts[idx]++
	h.total++
}

// Buckets 返回各桶边界与其计数，按边界升序。
// 返回切片长度为 len(bounds)+1，最后一个为溢出桶。
func (h *Histogram) Buckets() []Bucket {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]Bucket, len(h.bounds)+1)
	for i, b := range h.bounds {
		out[i] = Bucket{Bound: b, Count: h.counts[i]}
	}
	out[len(h.bounds)] = Bucket{Bound: -1, Count: h.counts[len(h.bounds)]}
	return out
}

// Total 返回观测到的样本总数。
func (h *Histogram) Total() int64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.total
}

// Percentile 返回第 p 百分位所在桶的下界（近似分位）。
// p 越界按 0 或 100 截断；空直方图返回 0。
func (h *Histogram) Percentile(p int) int64 {
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.total == 0 {
		return 0
	}
	target := h.total * int64(p) / 100
	var acc int64
	for i, c := range h.counts {
		acc += c
		if acc >= target && target > 0 {
			if i < len(h.bounds) {
				return h.bounds[i]
			}
			return -1
		}
	}
	if len(h.bounds) > 0 {
		return h.bounds[0]
	}
	return 0
}

// Bucket 描述直方图里一个桶的边界与计数。
type Bucket struct {
	Bound int64
	Count int64
}

// Merge 把两个直方图的计数相加，返回新直方图。
// 两个直方图应有相同边界；边界不同时以 h 的边界为准。
func (h *Histogram) Merge(other *Histogram) *Histogram {
	out := NewHistogram(h.bounds)
	if other != nil {
		ob := other.Buckets()
		mine := h.Buckets()
		for i := range mine {
			if i < len(ob) {
				out.counts[i] = mine[i].Count + ob[i].Count
				out.total += out.counts[i]
			}
		}
	}
	return out
}
