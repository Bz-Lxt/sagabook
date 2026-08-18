package metric

import (
	"sync"
	"testing"
)

func TestCountersConcurrent(t *testing.T) {
	c := New()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Inc("x")
		}()
	}
	wg.Wait()
	if c.Get("x") != 100 {
		t.Fatalf("x=%d want 100", c.Get("x"))
	}
}

func TestCountersSnapshot(t *testing.T) {
	c := New()
	c.Add("a", 5)
	c.Add("b", 3)
	s := c.Snapshot()
	if s["a"] != 5 || s["b"] != 3 {
		t.Fatalf("snapshot=%v", s)
	}
	s["a"] = 999
	if c.Get("a") != 5 {
		t.Fatal("snapshot should be a copy")
	}
}

func TestGauge(t *testing.T) {
	g := NewGauge()
	g.Inc()
	g.Inc()
	g.Dec()
	if g.Value() != 1 {
		t.Fatalf("gauge=%d want 1", g.Value())
	}
}

func TestRate(t *testing.T) {
	r := &Rate{}
	r.Success(true)
	r.Success(false)
	r.Success(true)
	if r.All != 3 || r.OK != 2 {
		t.Fatalf("rate ok=%d all=%d", r.OK, r.All)
	}
	if r.Pct() != 66 {
		t.Fatalf("pct=%d want 66", r.Pct())
	}
}

func TestPercent(t *testing.T) {
	if Percent(1, 4) != 25 {
		t.Fatalf("percent=%d", Percent(1, 4))
	}
	if Percent(0, 0) != 0 {
		t.Fatal("percent zero denom")
	}
}

func TestWindow(t *testing.T) {
	w := NewWindow(3)
	w.Push(1)
	w.Push(2)
	w.Push(3)
	w.Push(4) // 淘汰 1
	vs := w.Values()
	if len(vs) != 3 || vs[0] != 2 || vs[2] != 4 {
		t.Fatalf("values=%v", vs)
	}
	if w.Sum() != 9 {
		t.Fatalf("sum=%d", w.Sum())
	}
	if w.Min() != 2 || w.Max() != 4 {
		t.Fatalf("min=%d max=%d", w.Min(), w.Max())
	}
}

func TestSuccessRate(t *testing.T) {
	r := NewSuccessRate(8)
	r.Observe(true)
	r.Observe(false)
	r.Observe(true)
	if r.Count() != 3 {
		t.Fatalf("count=%d", r.Count())
	}
	if got := r.Rate(); got < 0.66 || got > 0.67 {
		t.Fatalf("rate=%v want ~0.667", got)
	}
}

func TestHistogram(t *testing.T) {
	h := NewHistogram([]int64{1, 10, 100})
	h.Observe(0)   // 桶0 (<=1)
	h.Observe(5)   // 桶1
	h.Observe(50)  // 桶2
	h.Observe(500) // 桶3 (溢出)
	bs := h.Buckets()
	if len(bs) != 4 || bs[3].Count != 1 {
		t.Fatalf("buckets=%+v", bs)
	}
	if h.Total() != 4 {
		t.Fatalf("total=%d", h.Total())
	}
	p := h.Percentile(50)
	if p < 0 {
		t.Fatalf("p50=%d", p)
	}
}

func TestHistogramMerge(t *testing.T) {
	a := NewHistogram([]int64{1, 10})
	a.Observe(0)
	a.Observe(5)
	b := NewHistogram([]int64{1, 10})
	b.Observe(5)
	b.Observe(50)
	m := a.Merge(b)
	if m.Total() != 4 {
		t.Fatalf("merged total=%d", m.Total())
	}
}
