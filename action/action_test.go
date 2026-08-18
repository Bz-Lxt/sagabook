package action

import (
	"context"
	"encoding/json"
	"testing"
)

func newReg() *Registry {
	r := NewRegistry()
	b := NewBuiltin()
	b.Register(r)
	return r
}

func TestIncrDecrCancel(t *testing.T) {
	r := newReg()
	b := NewBuiltin()
	b.Register(r)
	ctx := context.Background()
	out, err := r.Execute(ctx, "incr", EncodeString("k"))
	if err != nil {
		t.Fatalf("incr: %v", err)
	}
	if string(out) == "" {
		t.Fatal("empty output")
	}
	if v := b.Value("k"); v != 1 {
		t.Fatalf("value=%d want 1", v)
	}
	_, err = r.Execute(ctx, "decr", EncodeString("k"))
	if err != nil {
		t.Fatal(err)
	}
	if v := b.Value("k"); v != 0 {
		t.Fatalf("value=%d want 0 after decr", v)
	}
}

func TestFail(t *testing.T) {
	r := newReg()
	_, err := r.Execute(context.Background(), "fail", nil)
	if err == nil {
		t.Fatal("fail should error")
	}
}

func TestAppendTruncate(t *testing.T) {
	r := newReg()
	b := NewBuiltin()
	b.Register(r)
	ctx := context.Background()
	_, _ = r.Execute(ctx, "append", EncodeString("a"))
	_, _ = r.Execute(ctx, "append", EncodeString("b"))
	if l := b.List(); len(l) != 2 {
		t.Fatalf("list len=%d want 2", len(l))
	}
	_, _ = r.Execute(ctx, "truncate", nil)
	if l := b.List(); len(l) != 1 {
		t.Fatalf("after truncate len=%d want 1", len(l))
	}
}

func TestResolveUnknown(t *testing.T) {
	r := newReg()
	_, err := Resolve(r, "ghost")
	if err == nil {
		t.Fatal("unknown should error")
	}
}

func TestSafeExecuteRecovers(t *testing.T) {
	panicFn := Action(func(ctx context.Context, in Raw) (Raw, error) {
		panic("boom")
	})
	_, err := SafeExecute(context.Background(), panicFn, nil)
	if err == nil {
		t.Fatal("panic should yield error")
	}
}

func TestExecuteOrNoop(t *testing.T) {
	r := newReg()
	out, err := ExecuteOrNoop(context.Background(), r, "", EncodeString("z"))
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `"z"` {
		t.Fatalf("noop passthrough=%s", string(out))
	}
}

func TestRegistryClone(t *testing.T) {
	r := newReg()
	c := r.Clone()
	if c.Len() != r.Len() {
		t.Fatalf("clone len=%d want %d", c.Len(), r.Len())
	}
}

func TestRegisterRejectsInvalid(t *testing.T) {
	r := NewRegistry()
	if err := r.Register("", nil); err == nil {
		t.Fatal("empty name should error")
	}
}

func TestSetAddMultiply(t *testing.T) {
	r := newReg()
	b := NewBuiltin()
	b.Register(r)
	ctx := context.Background()
	set, _ := json.Marshal(map[string]any{"key": "c", "delta": 5})
	if _, err := r.Execute(ctx, "set", set); err != nil {
		t.Fatalf("set: %v", err)
	}
	if v := b.CounterValue("c"); v != 5 {
		t.Fatalf("set value=%d want 5", v)
	}
	add, _ := json.Marshal(map[string]any{"key": "c", "delta": -2})
	if _, err := r.Execute(ctx, "add", add); err != nil {
		t.Fatalf("add: %v", err)
	}
	if v := b.CounterValue("c"); v != 3 {
		t.Fatalf("add value=%d want 3", v)
	}
	mul, _ := json.Marshal(map[string]any{"key": "c", "delta": 3})
	if _, err := r.Execute(ctx, "multiply", mul); err != nil {
		t.Fatalf("multiply: %v", err)
	}
	if v := b.CounterValue("c"); v != 9 {
		t.Fatalf("multiply value=%d want 9", v)
	}
}

func TestMultiplyRejectsZero(t *testing.T) {
	r := newReg()
	mul, _ := json.Marshal(map[string]any{"key": "z", "delta": 0})
	if _, err := r.Execute(context.Background(), "multiply", mul); err == nil {
		t.Fatal("zero factor should error")
	}
}

func TestBoundedIncr(t *testing.T) {
	r := newReg()
	b := NewBuiltin()
	b.Register(r)
	ctx := context.Background()
	payload, _ := json.Marshal(map[string]any{"key": "b", "delta": 2})
	if _, err := r.Execute(ctx, "bounded_incr", payload); err != nil {
		t.Fatalf("first incr: %v", err)
	}
	if _, err := r.Execute(ctx, "bounded_incr", payload); err != nil {
		t.Fatalf("second incr: %v", err)
	}
	if v := b.CounterValue("b"); v != 2 {
		t.Fatalf("value=%d want 2", v)
	}
	if _, err := r.Execute(ctx, "bounded_incr", payload); err == nil {
		t.Fatal("third incr over cap should error")
	}
}

func TestThresholdGate(t *testing.T) {
	r := newReg()
	b := NewBuiltin()
	b.Register(r)
	ctx := context.Background()
	gate, _ := json.Marshal(map[string]any{"key": "g", "delta": 3})
	if _, err := r.Execute(ctx, "threshold", gate); err == nil {
		t.Fatal("below threshold should error")
	}
	add, _ := json.Marshal(map[string]any{"key": "g", "delta": 3})
	_, _ = r.Execute(ctx, "add", add)
	if _, err := r.Execute(ctx, "threshold", gate); err != nil {
		t.Fatalf("at threshold should pass: %v", err)
	}
}

func TestPushPop(t *testing.T) {
	r := newReg()
	b := NewBuiltin()
	b.Register(r)
	ctx := context.Background()
	push, _ := json.Marshal(map[string]any{"key": "L", "value": "x"})
	if _, err := r.Execute(ctx, "push", push); err != nil {
		t.Fatalf("push: %v", err)
	}
	if n := b.ListLen("L"); n != 1 {
		t.Fatalf("len=%d want 1", n)
	}
	pop, _ := json.Marshal(map[string]any{"key": "L"})
	if _, err := r.Execute(ctx, "pop", pop); err != nil {
		t.Fatalf("pop: %v", err)
	}
	if n := b.ListLen("L"); n != 0 {
		t.Fatalf("after pop len=%d want 0", n)
	}
}

func TestImportExportSnapshots(t *testing.T) {
	b := NewBuiltin()
	b.ImportCounters(map[string]int64{"a": 1, "b": 2})
	b.ImportLists(map[string][]string{"L": {"x", "y"}})
	if b.CounterValue("a") != 1 || b.CounterValue("b") != 2 {
		t.Fatal("import counters failed")
	}
	if l := b.ListOf("L"); len(l) != 2 || l[1] != "y" {
		t.Fatalf("import lists failed: %v", l)
	}
	cs := b.SnapshotCounters()
	if cs["b"] != 2 {
		t.Fatal("snapshot counters failed")
	}
	ls := b.SnapshotLists()
	if len(ls["L"]) != 2 {
		t.Fatal("snapshot lists failed")
	}
}

func TestFormatCounters(t *testing.T) {
	out := FormatCounters(map[string]int64{"b": 2, "a": 1})
	if out != "a=1\nb=2\n" {
		t.Fatalf("format=%q", out)
	}
}
