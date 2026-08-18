package ledger

import (
	"sort"
	"strings"
)

// Timeline 是按时间顺序排列的事件条目，附带可读串表示。
type Timeline struct {
	Items []Entry
}

// NewTimeline 从记录切片构造一个时间线。
func NewTimeline(items []Entry) Timeline {
	cp := make([]Entry, len(items))
	copy(cp, items)
	return Timeline{Items: cp}
}

// SortByStamp 把条目按 Stamp 升序排；空 Stamp 排到末尾。
func (t Timeline) SortByStamp() Timeline {
	sort.SliceStable(t.Items, func(i, j int) bool {
		a, b := t.Items[i].Stamp, t.Items[j].Stamp
		if a == "" {
			return false
		}
		if b == "" {
			return true
		}
		return a < b
	})
	return t
}

// FilterByKind 只保留指定类别。
func (t Timeline) FilterByKind(kind string) Timeline {
	out := make([]Entry, 0, len(t.Items))
	for _, it := range t.Items {
		if it.Kind == kind {
			out = append(out, it)
		}
	}
	return Timeline{Items: out}
}

// FilterBySaga 只保留指定 saga。
func (t Timeline) FilterBySaga(sagaID string) Timeline {
	out := make([]Entry, 0, len(t.Items))
	for _, it := range t.Items {
		if it.SagaID == sagaID {
			out = append(out, it)
		}
	}
	return Timeline{Items: out}
}

// Render 把时间线渲染成多行串，每行 “stamp kind saga step note”。
func (t Timeline) Render() string {
	var sb strings.Builder
	for _, it := range t.Items {
		sb.WriteString(it.Stamp)
		sb.WriteByte(' ')
		sb.WriteString(it.Kind)
		sb.WriteByte(' ')
		sb.WriteString(it.SagaID)
		if it.Note != "" {
			sb.WriteByte(' ')
			sb.WriteString(it.Note)
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

// StepCount 返回时间线里出现过的不同 step 数（按 saga+idx 去重）。
func (t Timeline) StepCount() int {
	seen := map[string]struct{}{}
	for _, it := range t.Items {
		key := it.SagaID + ":" + itoa(it.StepIdx)
		seen[key] = struct{}{}
	}
	return len(seen)
}

// Transitions 报告某 saga 的时间线里出现过的状态转换序列（按 kind 顺序）。
// 例如 ["begin","advance","advance","step_failed","compensate","abort"]。
func Transitions(items []Entry, sagaID string) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		if it.SagaID != sagaID {
			continue
		}
		out = append(out, it.Kind)
	}
	return out
}

// Span 报告某 saga 第一条与最后一条记录的时间跨度串。
// 空记录返回 ("","")。
func Span(items []Entry, sagaID string) (first, last string) {
	var got bool
	for _, it := range items {
		if it.SagaID != sagaID {
			continue
		}
		if !got {
			first = it.Stamp
			got = true
		}
		last = it.Stamp
	}
	return first, last
}

// Counter 是按 saga 聚合的计数视图。
type Counter struct {
	SagaID string
	Total  int
	ByKind map[string]int
	First  string
	Last   string
}

// PerSaga 把全局记录按 saga 聚合成计数切片。
func PerSaga(items []Entry) []Counter {
	idx := map[string]int{}
	out := []Counter{}
	for _, it := range items {
		i, ok := idx[it.SagaID]
		if !ok {
			i = len(out)
			out = append(out, Counter{SagaID: it.SagaID, ByKind: map[string]int{}})
			idx[it.SagaID] = i
		}
		out[i].Total++
		out[i].ByKind[it.Kind]++
		if it.Stamp != "" {
			if out[i].First == "" || it.Stamp < out[i].First {
				out[i].First = it.Stamp
			}
			if it.Stamp > out[i].Last {
				out[i].Last = it.Stamp
			}
		}
	}
	return out
}

// CSV 把记录渲染成 CSV 串：saga_id,kind,step_idx,note,stamp。
func CSV(items []Entry) string {
	var sb strings.Builder
	for _, it := range items {
		sb.WriteString(csvField(it.SagaID))
		sb.WriteByte(',')
		sb.WriteString(csvField(it.Kind))
		sb.WriteByte(',')
		sb.WriteString(itoa(it.StepIdx))
		sb.WriteByte(',')
		sb.WriteString(csvField(it.Note))
		sb.WriteByte(',')
		sb.WriteString(csvField(it.Stamp))
		sb.WriteByte('\n')
	}
	return sb.String()
}

// csvField 给字段加引号转义，避免逗号与换行破坏列。
func csvField(s string) string {
	if !strings.ContainsAny(s, ",\"\n") {
		return s
	}
	return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\""
}

// itoa 把非负整数转成十进制串，不依赖 strconv 以便在渲染热路径复用。
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	if n < 0 {
		return "-" + itoa(-n)
	}
	buf := [20]byte{}
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

// HistogramByKind 返回各类别出现次数的降序切片。
func HistogramByKind(items []Entry) []KindCount {
	m := map[string]int{}
	for _, it := range items {
		m[it.Kind]++
	}
	out := make([]KindCount, 0, len(m))
	for k, v := range m {
		out = append(out, KindCount{Kind: k, Count: v})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Kind < out[j].Kind
	})
	return out
}

// KindCount 是某类别与其出现次数。
type KindCount struct {
	Kind  string
	Count int
}
