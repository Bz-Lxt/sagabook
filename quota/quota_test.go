package quota

import "testing"

func TestCounterAcquireRelease(t *testing.T) {
	c := New(2)
	if !c.Acquire() {
		t.Fatal("acquire 1")
	}
	if !c.Acquire() {
		t.Fatal("acquire 2")
	}
	if c.Acquire() {
		t.Fatal("should be full")
	}
	c.Release()
	if !c.Acquire() {
		t.Fatal("acquire after release")
	}
}

func TestCounterAvailable(t *testing.T) {
	c := New(4)
	_ = c.Acquire()
	if c.Available() != 3 {
		t.Fatalf("available=%d want 3", c.Available())
	}
}

func TestBucketTake(t *testing.T) {
	b := NewBucket(4, 1)
	if !b.Take(2) {
		t.Fatal("take 2")
	}
	if b.Tokens() != 2 {
		t.Fatalf("tokens=%d want 2", b.Tokens())
	}
	b.Refill()
	if b.Tokens() != 3 {
		t.Fatalf("tokens after refill=%d want 3", b.Tokens())
	}
}

func TestBucketDrain(t *testing.T) {
	b := NewBucket(4, 1)
	_ = b.Take(2)
	if b.Drain() != 2 {
		t.Fatal("drain should return 2")
	}
	if b.Tokens() != 0 {
		t.Fatal("should be empty after drain")
	}
}
