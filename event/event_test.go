package event

import "testing"

func TestBusRing(t *testing.T) {
	b := New(4)
	b.Publish(Event{Kind: "begin", ID: "1"})
	b.Publish(Event{Kind: "advance", ID: "1"})
	b.Publish(Event{Kind: "compensate", ID: "1"})
	b.Publish(Event{Kind: "abort", ID: "1"})
	b.Publish(Event{Kind: "recover", ID: "1"})
	b.Publish(Event{Kind: "complete", ID: "1"})
	list := b.List()
	if len(list) != 4 {
		t.Fatalf("len=%d want 4 (capped)", len(list))
	}
	if list[0].Kind != "compensate" {
		t.Fatalf("oldest=%s want compensate", list[0].Kind)
	}
	if list[3].Kind != "complete" {
		t.Fatalf("newest=%s want complete", list[3].Kind)
	}
}

func TestBusLast(t *testing.T) {
	b := New(8)
	if _, ok := b.Last(); ok {
		t.Fatal("empty bus last should be false")
	}
	b.Publish(Event{Kind: "begin"})
	if e, ok := b.Last(); !ok || e.Kind != "begin" {
		t.Fatalf("last=%v", e)
	}
}

func TestFilterAndRecent(t *testing.T) {
	evs := []Event{
		{Kind: "begin"},
		{Kind: "advance"},
		{Kind: "step_failed"},
		{Kind: "comp_failed"},
	}
	if len(Failures(evs)) != 2 {
		t.Fatal("failures count")
	}
	if len(Recent(evs, 2)) != 2 {
		t.Fatal("recent 2")
	}
	if CountKind(evs, "advance") != 1 {
		t.Fatal("count kind")
	}
}

func TestKnownKind(t *testing.T) {
	if !KnownKind(KindBegin) {
		t.Fatal("begin known")
	}
	if KnownKind("zzz") {
		t.Fatal("unknown should be false")
	}
}
