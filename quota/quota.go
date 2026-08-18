package quota

import "sync"

// Counter 是一个有上限的并发计数器，用于限制同时存活的 saga 数。
type Counter struct {
	mu    sync.Mutex
	limit int
	used  int
}

// New 构造一个容量为 limit 的计数器；limit 非正按 1024。
func New(limit int) *Counter {
	if limit <= 0 {
		limit = 1024
	}
	return &Counter{limit: limit}
}

// Acquire 尝试占用一个名额；满则返回 false。
func (c *Counter) Acquire() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.used >= c.limit {
		return false
	}
	c.used++
	return true
}

// Release 归还一个名额。
func (c *Counter) Release() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.used > 0 {
		c.used--
	}
}

// Used 返回当前已用名额。
func (c *Counter) Used() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.used
}

// Limit 返回容量上限。
func (c *Counter) Limit() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.limit
}

// Available 返回剩余可用名额。
func (c *Counter) Available() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.limit - c.used
}

// Reset 清空计数并重置上限为 limit。
func (c *Counter) Reset(limit int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.used = 0
	if limit > 0 {
		c.limit = limit
	}
}
