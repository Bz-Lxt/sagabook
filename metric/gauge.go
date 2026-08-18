package metric

import "sync"

// Gauge 是一个可设置可增减的当前值计量。
type Gauge struct {
	mu  sync.Mutex
	val int64
}

// NewGauge 构造一个初值为 0 的计量。
func NewGauge() *Gauge { return &Gauge{} }

// Set 把值设为 v。
func (g *Gauge) Set(v int64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.val = v
}

// Add 把值增减 n。
func (g *Gauge) Add(n int64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.val += n
}

// Inc 把值加一。
func (g *Gauge) Inc() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.val++
}

// Dec 把值减一。
func (g *Gauge) Dec() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.val--
}

// Value 返回当前值。
func (g *Gauge) Value() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.val
}

// Reset 把值清零。
func (g *Gauge) Reset() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.val = 0
}

// SnapshotMap 把多个 Gauge 的当前值装入一个 map。
func SnapshotMap(gauges map[string]*Gauge) map[string]int64 {
	out := make(map[string]int64, len(gauges))
	for k, g := range gauges {
		if g != nil {
			out[k] = g.Value()
		}
	}
	return out
}
