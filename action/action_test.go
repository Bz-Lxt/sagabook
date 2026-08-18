package action

import (
	"context"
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
