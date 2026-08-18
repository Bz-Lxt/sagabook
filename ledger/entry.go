package ledger

// Entry 描述补偿账本里的一条记录：某 saga 的某次状态转换。
type Entry struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	SagaID  string `json:"saga_id"`
	StepIdx int    `json:"step_idx"`
	Note    string `json:"note,omitempty"`
	Stamp   string `json:"stamp,omitempty"`
}

// CountKind 统计列表里某类别的记录数。
func CountKind(items []Entry, kind string) int {
	n := 0
	for _, it := range items {
		if it.Kind == kind {
			n++
		}
	}
	return n
}

// CountSaga 统计列表里属于某 saga 的记录数。
func CountSaga(items []Entry, sagaID string) int {
	n := 0
	for _, it := range items {
		if it.SagaID == sagaID {
			n++
		}
	}
	return n
}

// clone 返回 Entry 的拷贝（值类型，已足够）。
func clone(e Entry) Entry { return e }

// FilterKind 按类别过滤记录。
func FilterKind(items []Entry, kind string) []Entry {
	out := make([]Entry, 0, len(items))
	for _, it := range items {
		if it.Kind == kind {
			out = append(out, it)
		}
	}
	return out
}

// FilterSaga 按 saga id 过滤记录。
func FilterSaga(items []Entry, sagaID string) []Entry {
	out := make([]Entry, 0, len(items))
	for _, it := range items {
		if it.SagaID == sagaID {
			out = append(out, it)
		}
	}
	return out
}

// FirstKind 返回列表中第一条指定类别的记录；不存在返回 false。
func FirstKind(items []Entry, kind string) (Entry, bool) {
	for _, it := range items {
		if it.Kind == kind {
			return it, true
		}
	}
	return Entry{}, false
}

// LastKind 返回列表中最后一条指定类别的记录；不存在返回 false。
func LastKind(items []Entry, kind string) (Entry, bool) {
	for i := len(items) - 1; i >= 0; i-- {
		if items[i].Kind == kind {
			return items[i], true
		}
	}
	return Entry{}, false
}
