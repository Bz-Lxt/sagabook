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
