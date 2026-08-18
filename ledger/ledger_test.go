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

func TestTimelineRenderAndFilter(t *testing.T) {
	items := []Entry{
		{Kind: "begin", SagaID: "s1", Stamp: "2026-08-19 01:00:00", Note: "start"},
		{Kind: "advance", SagaID: "s1", Stamp: "2026-08-19 02:00:00"},
		{Kind: "begin", SagaID: "s2", Stamp: "2026-08-19 01:30:00"},
	}
	tl := NewTimeline(items).SortByStamp()
	if tl.Items[0].SagaID != "s1" {
		t.Fatalf("sort by stamp first=%s", tl.Items[0].SagaID)
	}
	only := tl.FilterBySaga("s2")
	if len(only.Items) != 1 {
		t.Fatalf("filter saga len=%d", len(only.Items))
	}
	out := tl.Render()
	if !contains(out, "begin") || !contains(out, "start") {
		t.Fatalf("render missing content: %q", out)
	}
}

func TestTransitionsAndSpan(t *testing.T) {
	items := []Entry{
		{Kind: "begin", SagaID: "s1", Stamp: "01"},
		{Kind: "advance", SagaID: "s1", Stamp: "02"},
		{Kind: "abort", SagaID: "s1", Stamp: "03"},
	}
	tr := Transitions(items, "s1")
	if len(tr) != 3 || tr[2] != "abort" {
		t.Fatalf("transitions=%v", tr)
	}
	first, last := Span(items, "s1")
	if first != "01" || last != "03" {
		t.Fatalf("span=%s..%s", first, last)
	}
}

func TestPerSaga(t *testing.T) {
	items := []Entry{
		{Kind: "begin", SagaID: "s1", Stamp: "01"},
		{Kind: "advance", SagaID: "s1", Stamp: "02"},
		{Kind: "begin", SagaID: "s2", Stamp: "03"},
	}
	cs := PerSaga(items)
	if len(cs) != 2 {
		t.Fatalf("per saga len=%d", len(cs))
	}
	if cs[0].Total != 2 || cs[0].ByKind["begin"] != 1 {
		t.Fatalf("per saga s1=%+v", cs[0])
	}
}

func TestCSV(t *testing.T) {
	items := []Entry{
		{Kind: "be,gin", SagaID: "s1", Note: `he"llo`, Stamp: "01"},
	}
	out := CSV(items)
	if !contains(out, `"be,gin"`) || !contains(out, `"he""llo"`) {
		t.Fatalf("csv escaping failed: %q", out)
	}
}

func TestHistogramByKind(t *testing.T) {
	items := []Entry{
		{Kind: "begin"},
		{Kind: "begin"},
		{Kind: "advance"},
	}
	h := HistogramByKind(items)
	if len(h) != 2 || h[0].Kind != "begin" || h[0].Count != 2 {
		t.Fatalf("histogram=%+v", h)
	}
}

func contains(s, sub string) bool { return len(s) >= len(sub) && (indexOf(s, sub) >= 0) }

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
