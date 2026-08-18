package engine

import (
	"context"

	"github.com/Bz-Lxt/sagabook/event"
	"github.com/Bz-Lxt/sagabook/metric"
)

// Stats 返回计数器快照与库行数摘要，供运维页使用。
// 计数器来自内存计量；库行数来自 SQLite，二者合并成一个 map。
func (c *Coordinator) Stats(ctx context.Context) map[string]any {
	out := map[string]any{}
	for k, v := range c.metric.Snapshot() {
		out[k] = v
	}
	if db, err := c.db.Stats(ctx); err == nil {
		for k, v := range db {
			out[k] = v
		}
	}
	out["active"] = c.gauge.Value()
	out["quota_used"] = c.quota.Used()
	out["quota_limit"] = c.quota.Limit()
	return out
}

// MetricSnapshot 返回计数器快照。
func (c *Coordinator) MetricSnapshot() map[string]int64 {
	return c.metric.Snapshot()
}

// Gauges 返回当前内存中的计量值。
func (c *Coordinator) Gauges() map[string]int64 {
	return map[string]int64{
		"active":      c.gauge.Value(),
		"quota_used":  int64(c.quota.Used()),
		"quota_limit": int64(c.quota.Limit()),
	}
}

// Events 返回最近的事件列表。
func (c *Coordinator) Events() []event.Event {
	return c.events.List()
}

// LastEvent 返回最近一条事件。
func (c *Coordinator) LastEvent() (event.Event, bool) {
	return c.events.Last()
}

// MetricValue 返回某个计数器的当前值。
func (c *Coordinator) MetricValue(name string) int64 {
	return c.metric.Get(name)
}

// MetricInc 把某个计数器加一，便于上层统计。
func (c *Coordinator) MetricInc(name string) {
	c.metric.Inc(name)
}

// MetricAdd 把某个计数器加 n。
func (c *Coordinator) MetricAdd(name string, n int64) {
	c.metric.Add(name, n)
}

// CounterNames 返回所有计数器名。
func (c *Coordinator) CounterNames() []string {
	return c.metric.Names()
}

// GaugeValue 返回活跃 saga 计量。
func (c *Coordinator) GaugeValue() int64 {
	return c.gauge.Value()
}

// NewRate 构造一个成功率计量，便于上层复用。
func NewRate() *metric.Rate { return &metric.Rate{} }
