package policy

import "testing"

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
