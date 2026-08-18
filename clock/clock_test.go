package clock

import (
	"testing"
	"time"
)

func TestBeijingZone(t *testing.T) {
	now := Beijing{}.Now()
	if now.Location().String() != "CST" {
		t.Fatalf("zone=%s want CST", now.Location())
	}
}

func TestFormatParse(t *testing.T) {
	ts := time.Date(2026, 8, 19, 10, 20, 30, 0, Zone())
	s := Format(ts)
	if s != "2026-08-19 10:20:30" {
		t.Fatalf("format=%s", s)
	}
	got, err := Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Equal(ts) {
		t.Fatalf("parse roundtrip %v != %v", got, ts)
	}
}

func TestParseEmpty(t *testing.T) {
	got, err := Parse("")
	if err != nil || !got.IsZero() {
		t.Fatalf("parse empty want zero got %v %v", got, err)
	}
}

func TestStepClock(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, Zone())
	s := NewStep(start, time.Second)
	a := s.Now()
	b := s.Now()
	if !a.Before(b) {
		t.Fatal("step not advancing")
	}
}

func TestFixedClock(t *testing.T) {
	ts := time.Date(2026, 1, 1, 0, 0, 0, 0, Zone())
	f := Fixed{T: ts}
	if !f.Now().Equal(ts) {
		t.Fatal("fixed not fixed")
	}
}

func TestStartOfDay(t *testing.T) {
	ts := time.Date(2026, 8, 19, 15, 30, 0, 0, Zone())
	d := StartOfDay(ts)
	if d.Hour() != 0 || d.Day() != 19 {
		t.Fatalf("start of day=%v", d)
	}
}

func TestAgeSeconds(t *testing.T) {
	now := time.Date(2026, 8, 19, 10, 0, 0, 0, Zone())
	earlier := now.Add(-120 * time.Second)
	if AgeSeconds(now, earlier) != 120 {
		t.Fatalf("age=%d want 120", AgeSeconds(now, earlier))
	}
}

func TestRealNil(t *testing.T) {
	c := Real(nil)
	if _, ok := c.(Beijing); !ok {
		t.Fatal("Real(nil) should return Beijing")
	}
}

func TestCanonical(t *testing.T) {
	if Canonical("Asia/Shanghai") != Name() {
		t.Fatal("canonical mismatch")
	}
	if Canonical("garbage") != "" {
		t.Fatal("garbage should be empty")
	}
}
