package metric

import "sync"

// Counters 是一个命名的 int64 计数器集合。
type Counters struct {
	mu sync.Mutex
	m  map[string]int64
}

// New 构造一个空计数器集合。
func New() *Counters { return &Counters{m: map[string]int64{}} }

// Add 把 n 累加到 name。
func (c *Counters) Add(name string, n int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[name] += n
}

// Inc 把 name 加一。
func (c *Counters) Inc(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[name]++
}

// Get 返回 name 的当前值；不存在返回 0。
func (c *Counters) Get(name string) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[name]
}

// Set 把 name 设为 n。
func (c *Counters) Set(name string, n int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[name] = n
}

// Snapshot 返回所有计数器的副本。
func (c *Counters) Snapshot() map[string]int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]int64, len(c.m))
	for k, v := range c.m {
		out[k] = v
	}
	return out
}

// Names 返回所有计数器名（未排序）。
func (c *Counters) Names() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, 0, len(c.m))
	for k := range c.m {
		out = append(out, k)
	}
	return out
}

// Reset 清空所有计数器。
func (c *Counters) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m = map[string]int64{}
}

// AddAll 把一组计数器值合并进来。
func (c *Counters) AddAll(items map[string]int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range items {
		c.m[k] += v
	}
}
