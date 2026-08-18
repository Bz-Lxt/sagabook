package policy

import (
	"errors"
	"testing"
)

func TestMaxSteps(t *testing.T) {
	if MaxSteps(0) != 64 {
		t.Fatal("default max steps")
	}
	if MaxSteps(99999) != 4096 {
		t.Fatal("cap max steps")
	}
	if MaxSteps(10) != 10 {
		t.Fatal("pass-through max steps")
	}
}

func TestBackoff(t *testing.T) {
	if BackoffSeconds(1) != 1 {
		t.Fatal("backoff 1")
	}
	if BackoffSeconds(2) != 2 {
		t.Fatal("backoff 2")
	}
	if BackoffSeconds(4) != 8 {
		t.Fatalf("backoff 4=%d want 8", BackoffSeconds(4))
	}
	if BackoffSeconds(10) != 64 {
		t.Fatalf("backoff cap=%d", BackoffSeconds(10))
	}
}

func TestShouldRetry(t *testing.T) {
	if !ShouldRetry(1, 3) {
		t.Fatal("should retry 1")
	}
	if ShouldRetry(3, 3) {
		t.Fatal("should not retry at limit")
	}
}

func TestApproveSteps(t *testing.T) {
	if ApproveSteps(0, 64) == nil {
		t.Fatal("0 steps should error")
	}
	if ApproveSteps(5, 64) != nil {
		t.Fatal("5 steps ok")
	}
	if ApproveSteps(10000, 64) == nil {
		t.Fatal("too many steps should error")
	}
}

func TestRemaining(t *testing.T) {
	if Remaining(1, 3) != 2 {
		t.Fatalf("remaining=%d", Remaining(1, 3))
	}
}

func TestRetryBudget(t *testing.T) {
	if RetryBudget(3) <= 0 {
		t.Fatal("budget should be positive")
	}
}

func TestClassify(t *testing.T) {
	if Classify(errors.New("invalid key")) != ClassPermanent {
		t.Fatal("invalid should be permanent")
	}
	if Classify(errors.New("request timed out")) != ClassTransient {
		t.Fatal("timed out should be transient")
	}
	if Classify(errors.New("something odd")) != ClassUnknown {
		t.Fatal("unrecognized should be unknown")
	}
	if !ClassTransient.Retryable() {
		t.Fatal("transient should be retryable")
	}
	if ClassPermanent.Retryable() {
		t.Fatal("permanent should not be retryable")
	}
}

func TestDecideVerbose(t *testing.T) {
	v := DecideVerbose(errors.New("timed out"), 1, 3)
	if v.GiveUp || v.WaitSec <= 0 {
		t.Fatalf("transient should retry: %+v", v)
	}
	v = DecideVerbose(errors.New("invalid"), 1, 3)
	if !v.GiveUp {
		t.Fatal("permanent should give up")
	}
	v = DecideVerbose(errors.New("timed out"), 9, 3)
	if !v.GiveUp {
		t.Fatal("exhausted should give up")
	}
	v = DecideVerbose(nil, 1, 3)
	if v.Class != ClassUnknown {
		t.Fatal("nil err should be unknown")
	}
}

func TestBackoffTable(t *testing.T) {
	tbl := BackoffTable(3)
	if len(tbl) != 3 || tbl[0] != 1 || tbl[2] != 4 {
		t.Fatalf("table=%v", tbl)
	}
	if BackoffTable(0) != nil {
		t.Fatal("zero table should be nil")
	}
}

func TestBudget(t *testing.T) {
	b := NewBudget(5)
	if !b.Spend(3) {
		t.Fatal("spend 3 of 5")
	}
	if b.Remaining() != 2 {
		t.Fatalf("remaining=%d want 2", b.Remaining())
	}
	if b.Spend(3) {
		t.Fatal("should not overspend")
	}
	b.Reset()
	if b.Used != 0 {
		t.Fatal("reset failed")
	}
	zero := NewBudget(0)
	if zero.Spend(1) || zero.Remaining() != 0 {
		t.Fatal("zero budget should deny all spend")
	}
	u := NewBudget(-1)
	if !u.Spend(1000) || u.Remaining() != -1 {
		t.Fatal("unbounded budget should allow any spend")
	}
}

func TestPlan(t *testing.T) {
	s, err := Plan(errors.New("timed out"), 3, 100)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if s.Tries < 1 || len(s.Delays) != s.Tries || s.TotalSec <= 0 {
		t.Fatalf("bad schedule: %+v", s)
	}
	if _, err := Plan(errors.New("invalid"), 3, 100); err == nil {
		t.Fatal("permanent should not plan")
	}
	if _, err := Plan(errors.New("timed out"), 3, 0); err == nil {
		t.Fatal("no budget should error")
	}
}
