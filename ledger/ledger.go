package ledger

import "sync"

// Ledger 是一个进程内的补偿账本，追加记录、按需检索。
type Ledger struct {
	mu    sync.Mutex
	items []Entry
	cap   int
}

// New 构造一个不限容量的账本。
func New() *Ledger { return &Ledger{} }

// NewCapped 构造一个容量为 cap 的账本；满则丢弃最老记录。
func NewCapped(cap int) *Ledger {
	if cap <= 0 {
		return New()
	}
	return &Ledger{cap: cap}
}

// Record 追加一条记录并返回其拷贝。
func (l *Ledger) Record(e Entry) Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cap > 0 && len(l.items) >= l.cap {
		l.items = l.items[1:]
	}
	l.items = append(l.items, clone(e))
	return e
}

// Entries 返回全部记录的拷贝。
func (l *Ledger) Entries() []Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]Entry, len(l.items))
	copy(out, l.items)
	return out
}

// BySaga 返回属于指定 saga 的记录（拷贝）。
func (l *Ledger) BySaga(sagaID string) []Entry {
	return FilterSaga(l.Entries(), sagaID)
}

// Last 返回最近 n 条记录。
func (l *Ledger) Last(n int) []Entry {
	items := l.Entries()
	if n <= 0 {
		return nil
	}
	if len(items) <= n {
		return items
	}
	out := make([]Entry, n)
	copy(out, items[len(items)-n:])
	return out
}

// Len 返回记录数。
func (l *Ledger) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.items)
}

// Clear 清空账本。
func (l *Ledger) Clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.items = l.items[:0]
}

// ForSaga 遍历属于指定 saga 的记录，对每条调用 fn。
func (l *Ledger) ForSaga(sagaID string, fn func(Entry) bool) {
	items := l.BySaga(sagaID)
	for _, it := range items {
		if !fn(it) {
			return
		}
	}
}

// ResetTo 清空并重置容量上限。
func (l *Ledger) ResetTo(cap int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.items = l.items[:0]
	l.cap = cap
}
