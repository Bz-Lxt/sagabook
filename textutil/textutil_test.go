package textutil

import "testing"

func TestClip(t *testing.T) {
	if Clip("  hello  ", 3) != "hel" {
		t.Fatalf("clip=%s", Clip("  hello  ", 3))
	}
	if Clip("hi", 10) != "hi" {
		t.Fatal("clip should not pad")
	}
}

func TestNonEmpty(t *testing.T) {
	if NonEmpty("   ") {
		t.Fatal("blank should be empty")
	}
	if !NonEmpty("x") {
		t.Fatal("x should be non-empty")
	}
}

func TestSplitJoinCSV(t *testing.T) {
	parts := SplitCSV("a, b ,c,")
	if len(parts) != 3 || parts[1] != "b" {
		t.Fatalf("split=%v", parts)
	}
	if JoinCSV([]string{"a", "", "b"}) != "a,b" {
		t.Fatalf("join=%s", JoinCSV([]string{"a", "", "b"}))
	}
}

func TestChunkConcat(t *testing.T) {
	parts := Chunk([]byte("abcdef"), 2)
	if len(parts) != 3 || string(parts[1]) != "cd" {
		t.Fatalf("chunk=%v", parts)
	}
	if string(Concat(parts)) != "abcdef" {
		t.Fatal("concat mismatch")
	}
}

func TestDedupe(t *testing.T) {
	got := DedupeStrings([]string{"a", "b", "a", "c"})
	if len(got) != 3 || got[2] != "c" {
		t.Fatalf("dedupe=%v", got)
	}
}

func TestPadRight(t *testing.T) {
	if PadRight("ab", "0", 4) != "ab00" {
		t.Fatalf("padright=%s", PadRight("ab", "0", 4))
	}
}

func TestEllipsize(t *testing.T) {
	if Ellipsize("abcdef", 4) != "abc…" {
		t.Fatalf("ellipsize=%s", Ellipsize("abcdef", 4))
	}
}

func TestClean(t *testing.T) {
	if Clean("a  b\n c") != "a b c" {
		t.Fatalf("clean=%s", Clean("a  b\n c"))
	}
}

func TestPartition(t *testing.T) {
	yes, no := Partition([]string{"a", "bb", "c"}, func(s string) bool { return len(s) == 1 })
	if len(yes) != 2 || len(no) != 1 {
		t.Fatalf("partition yes=%v no=%v", yes, no)
	}
}

func TestLimitRunes(t *testing.T) {
	if LimitRunes("abcde", 3) != "abc…" {
		t.Fatalf("limitrunes=%s", LimitRunes("abcde", 3))
	}
}
