package catalog

import "testing"

func TestDescribe(t *testing.T) {
	if Describe("aborted") != "已回滚" {
		t.Fatalf("describe aborted=%s", Describe("aborted"))
	}
	if Describe("running") != "执行中" {
		t.Fatalf("describe running=%s", Describe("running"))
	}
}

func TestSeverity(t *testing.T) {
	if Severity("done") != "ok" {
		t.Fatal("done severity")
	}
	if Severity("failed") != "error" {
		t.Fatal("failed severity")
	}
	if Severity("compensating") != "warn" {
		t.Fatal("compensating severity")
	}
}

func TestKnownKind(t *testing.T) {
	if !KnownKind("forward") {
		t.Fatal("forward known")
	}
	if KnownKind("reverse") {
		t.Fatal("reverse unknown")
	}
}

func TestOppositeKind(t *testing.T) {
	if OppositeKind("forward") != "compensate" {
		t.Fatal("opposite of forward")
	}
	if OppositeKind("compensate") != "forward" {
		t.Fatal("opposite of compensate")
	}
}

func TestProgressLabel(t *testing.T) {
	if ProgressLabel(0) != "未开始" {
		t.Fatal("progress 0")
	}
	if ProgressLabel(100) != "全部完成" {
		t.Fatal("progress 100")
	}
}
