package ledger

import "testing"

func TestLedgerRecordAndBySaga(t *testing.T) {
	l := New()
	l.Record(Entry{Kind: "begin", SagaID: "s1"})
	l.Record(Entry{Kind: "advance", SagaID: "s1"})
	l.Record(Entry{Kind: "begin", SagaID: "s2"})
	if l.Len() != 3 {
		t.Fatalf("len=%d", l.Len())
	}
	if len(l.BySaga("s1")) != 2 {
		t.Fatal("by saga s1")
	}
}

func TestLedgerCapped(t *testing.T) {
	l := NewCapped(2)
	l.Record(Entry{Kind: "a"})
	l.Record(Entry{Kind: "b"})
	l.Record(Entry{Kind: "c"})
	if l.Len() != 2 {
		t.Fatalf("len=%d want 2", l.Len())
	}
	if l.Entries()[0].Kind != "b" {
		t.Fatalf("oldest=%s want b", l.Entries()[0].Kind)
	}
}

func TestSummarize(t *testing.T) {
	items := []Entry{
		{Kind: "begin", SagaID: "s1", Stamp: "2026-08-19 01:00:00"},
		{Kind: "advance", SagaID: "s1", Stamp: "2026-08-19 02:00:00"},
	}
	v := Summarize(items)
	if v.Total != 2 || v.ByKind["begin"] != 1 {
		t.Fatalf("view=%+v", v)
	}
	if v.FirstAt != "2026-08-19 01:00:00" || v.LastAt != "2026-08-19 02:00:00" {
		t.Fatalf("time range=%s..%s", v.FirstAt, v.LastAt)
	}
}

func TestGroupByKind(t *testing.T) {
	items := []Entry{
		{Kind: "begin"},
		{Kind: "begin"},
		{Kind: "advance"},
	}
	g := GroupByKind(items)
	if len(g["begin"]) != 2 {
		t.Fatalf("begin group len=%d", len(g["begin"]))
	}
}

func TestFilterAndCount(t *testing.T) {
	items := []Entry{
		{Kind: "begin", SagaID: "s1"},
		{Kind: "advance", SagaID: "s1"},
		{Kind: "begin", SagaID: "s2"},
	}
	if CountKind(items, "begin") != 2 {
		t.Fatal("count kind")
	}
	if len(FilterSaga(items, "s2")) != 1 {
		t.Fatal("filter saga")
	}
}

func TestSagaIDs(t *testing.T) {
	items := []Entry{
		{SagaID: "s1"},
		{SagaID: "s2"},
		{SagaID: "s1"},
	}
	if len(SagaIDs(items)) != 2 {
		t.Fatalf("saga ids=%v", SagaIDs(items))
	}
}
