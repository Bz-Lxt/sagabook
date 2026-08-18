package event

import "sync"

// Bus 是一个定长环形事件总线，保留最近若干条事件供运维页查看。
type Bus struct {
	mu   sync.Mutex
	cap  int
	buf  []Event
	head int
}

// New 构造一个容量为 cap 的总线；cap 过小按 64。
func New(cap int) *Bus {
	if cap < 4 {
		cap = 64
	}
	return &Bus{cap: cap, buf: make([]Event, 0, cap)}
}

// Publish 把事件写入总线；满则覆盖最老的。
func (b *Bus) Publish(ev Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.buf) < b.cap {
		b.buf = append(b.buf, ev)
		return
	}
	b.buf[b.head] = ev
	b.head = (b.head + 1) % b.cap
}

// List 返回按时间顺序的快照。
func (b *Bus) List() []Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.buf) < b.cap {
		out := make([]Event, len(b.buf))
		copy(out, b.buf)
		return out
	}
	out := make([]Event, 0, b.cap)
	out = append(out, b.buf[b.head:]...)
	out = append(out, b.buf[:b.head]...)
	return out
}

// Clear 清空总线。
func (b *Bus) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf = b.buf[:0]
	b.head = 0
}

// Len 返回当前事件数。
func (b *Bus) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.buf)
}

// Cap 返回容量。
func (b *Bus) Cap() int { return b.cap }

// Last 返回最近一条事件；空则返回零值与 false。
func (b *Bus) Last() (Event, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := len(b.buf)
	if n == 0 {
		return Event{}, false
	}
	if len(b.buf) < b.cap {
		return b.buf[n-1], true
	}
	idx := (b.head - 1 + b.cap) % b.cap
	return b.buf[idx], true
}
