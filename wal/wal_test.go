package wal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEncodeDecodeRoundtrip(t *testing.T) {
	rec := Record{Op: "begin", Seq: 7, Body: []byte(`{"id":"abc"}`), Stamp: "2026-08-19 01:00:00"}
	frame, err := Encode(rec)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	out, err := Decode(frame)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Op != rec.Op || out.Seq != rec.Seq || string(out.Body) != string(rec.Body) {
		t.Fatalf("roundtrip mismatch: %+v", out)
	}
}

func TestDecodeBadMagic(t *testing.T) {
	_, err := Decode([]byte{0, 0, 0, 0, 0, 0, 0, 0})
	if err == nil {
		t.Fatal("want bad magic error")
	}
}

func TestJournalAppendAndReplay(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "journal.wal")
	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if err := j.Append(Record{Op: "advance", Body: []byte(`{"i":1}`)}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	if got := j.Seq(); got != 3 {
		t.Fatalf("seq=%d want 3", got)
	}
	if err := j.Close(); err != nil {
		t.Fatal(err)
	}
	recs, err := ReplayFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 3 {
		t.Fatalf("replay len=%d", len(recs))
	}
	if !Intact(recs) {
		t.Fatal("not intact")
	}
	if Gaps(recs) != 0 {
		t.Fatalf("gaps=%d", Gaps(recs))
	}
}

func TestJournalReopenRestoresSeq(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "journal.wal")
	j, _ := Open(path)
	_ = j.Append(Record{Op: "begin"})
	_ = j.Append(Record{Op: "advance"})
	_ = j.Close()
	j2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := j2.Seq(); got != 2 {
		t.Fatalf("seq=%d want 2", got)
	}
	_ = j2.Close()
}

func TestTruncatePrefix(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "journal.wal")
	j, _ := Open(path)
	for i := 0; i < 5; i++ {
		_ = j.Append(Record{Op: "advance"})
	}
	if err := j.TruncatePrefix(3); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	recs, _ := ReplayFile(path)
	if len(recs) != 3 {
		t.Fatalf("after truncate len=%d want 3", len(recs))
	}
	_ = j.Close()
}

func TestReplayMissingFile(t *testing.T) {
	recs, err := ReplayFile(filepath.Join(t.TempDir(), "nope.wal"))
	if err != nil {
		t.Fatalf("missing file: %v", err)
	}
	if recs != nil {
		t.Fatalf("want nil got %v", recs)
	}
}

func TestRotateClears(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "journal.wal")
	j, _ := Open(path)
	_ = j.Append(Record{Op: "advance"})
	_ = j.Append(Record{Op: "advance"})
	if err := j.Rotate(); err != nil {
		t.Fatal(err)
	}
	if got := j.Seq(); got != 0 {
		t.Fatalf("seq=%d want 0 after rotate", got)
	}
	_ = j.Close()
	recs, _ := ReplayFile(path)
	if len(recs) != 0 {
		t.Fatalf("after rotate len=%d want 0", len(recs))
	}
}

func TestCheckFramesAndCountByOp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "j.wal")
	j, _ := Open(path)
	_ = j.Append(Record{Op: "begin"})
	_ = j.Append(Record{Op: "advance"})
	_ = j.Append(Record{Op: "advance"})
	_ = j.Close()
	raw, _ := os.ReadFile(path)
	if !CheckFrames(raw) {
		t.Fatal("CheckFrames should pass on written log")
	}
	recs, _ := ReplayFile(path)
	if c := CountByOp(recs)["advance"]; c != 2 {
		t.Fatalf("advance count=%d want 2", c)
	}
	if len(Ops(recs)) != 2 {
		t.Fatalf("ops len=%d want 2", len(Ops(recs)))
	}
}

func TestAnalyzeHealthy(t *testing.T) {
	recs := []Record{
		{Op: "begin", Seq: 1, Body: []byte(`{"a":1}`)},
		{Op: "advance", Seq: 2, Body: []byte(`{"b":2}`)},
	}
	r := Analyze(recs)
	if !r.Healthy || r.Total != 2 || r.FirstSeq != 1 || r.LastSeq != 2 {
		t.Fatalf("report=%+v", r)
	}
	if r.BodyBytes != 14 {
		t.Fatalf("body bytes=%d", r.BodyBytes)
	}
	if r.SummaryLine() == "" {
		t.Fatal("summary line empty")
	}
	if r.CompactSummary()["total"].(int) != 2 {
		t.Fatal("compact summary total")
	}
}

func TestAnalyzeGapsAndDup(t *testing.T) {
	recs := []Record{
		{Op: "begin", Seq: 1},
		{Op: "advance", Seq: 1}, // 重复
		{Op: "advance", Seq: 3}, // 缺 2
	}
	r := Analyze(recs)
	if r.Gaps != 1 || r.Duplicates != 1 {
		t.Fatalf("gaps=%d dups=%d", r.Gaps, r.Duplicates)
	}
	if r.Healthy {
		t.Fatal("should be unhealthy")
	}
	if len(r.DuplicateAt) != 1 || r.DuplicateAt[0] != 1 {
		t.Fatalf("duplicate at=%v", r.DuplicateAt)
	}
	if len(r.GapBefore) != 1 || r.GapBefore[0] != 2 {
		t.Fatalf("gap before=%v", r.GapBefore)
	}
}

func TestDiffCommon(t *testing.T) {
	a := []Record{{Seq: 1}, {Seq: 2}, {Seq: 3}}
	b := []Record{{Seq: 2}, {Seq: 3}, {Seq: 4}}
	if d := Diff(a, b); len(d) != 1 || d[0] != 1 {
		t.Fatalf("diff=%v", d)
	}
	if c := Common(a, b); len(c) != 2 || c[0] != 2 {
		t.Fatalf("common=%v", c)
	}
}

func TestPayloadHash(t *testing.T) {
	x := Record{Op: "begin", Seq: 1, Body: []byte(`x`)}
	y := Record{Op: "begin", Seq: 1, Body: []byte(`x`)}
	z := Record{Op: "begin", Seq: 1, Body: []byte(`y`)}
	if !MatchPayload(x, y) {
		t.Fatal("identical should match")
	}
	if MatchPayload(x, z) {
		t.Fatal("different body should not match")
	}
}
