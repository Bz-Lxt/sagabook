package clock

import (
	"sync"
	"time"
)

// Offset 是北京时间相对 UTC 的偏移。
const Offset = 8 * time.Hour

// Clock 抽象时间源，方便注入与测试。
type Clock interface {
	Now() time.Time
}

// Beijing 以 Asia/Shanghai 为业务时钟，秒级截断。
type Beijing struct{}

// Now 返回当前北京时间，截断到秒。
func (Beijing) Now() time.Time {
	return time.Now().In(time.FixedZone("CST", int(Offset.Seconds()))).Truncate(time.Second)
}

// Fixed 返回一个固定时刻，测试用。
type Fixed struct{ T time.Time }

// Now 返回构造时给定的时刻。
func (f Fixed) Now() time.Time { return f.T }

// Step 每次调用 Now 都向前推进一个步长，保证单调且确定。
type Step struct {
	mu   sync.Mutex
	next time.Time
	step time.Duration
}

// NewStep 构造一个从 start 开始、每次推进 step 的时钟；step 非正则按一秒。
func NewStep(start time.Time, step time.Duration) *Step {
	if step <= 0 {
		step = time.Second
	}
	return &Step{next: start, step: step}
}

// Now 返回当前值并把内部时刻向前推一步。
func (s *Step) Now() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.next
	s.next = s.next.Add(s.step)
	return cur
}

// Advance 把内部时刻显式向前推进 n 步，主要用于跳过若干刻度。
func (s *Step) Advance(n int) {
	if n <= 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next = s.next.Add(s.step * time.Duration(n))
}

// Reset 把内部时刻重置到给定值。
func (s *Step) Reset(t time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next = t
}

// Real 把任意 Clock 归一为非 nil 的北京时间实现。
func Real(c Clock) Clock {
	if c == nil {
		return Beijing{}
	}
	return c
}
