package idgen

import "testing"

func TestNextUnique(t *testing.T) {
	a := Next("saga", nil)
	b := Next("saga", nil)
	if a == b {
		t.Fatal("ids should differ")
	}
	if !Valid(a) {
		t.Fatalf("id not valid hex: %s", a)
	}
}

func TestMany(t *testing.T) {
	ids := Many("s", 5)
	if len(ids) != 5 {
		t.Fatalf("many len=%d", len(ids))
	}
	if !Unique(ids) {
		t.Fatal("many not unique")
	}
}

func TestTag(t *testing.T) {
	id := Next("saga", nil)
	tagged := Tag("saga", id)
	if !IsTagged(tagged, "saga") {
		t.Fatal("should be tagged")
	}
	if Untag(tagged, "saga") != Short(id) {
		t.Fatal("untag mismatch")
	}
}

func TestShort(t *testing.T) {
	id := "0123456789abcdef0123456789abcdef"
	if Short(id) != "0123456789abcdef" {
		t.Fatalf("short=%s", Short(id))
	}
}

func TestFingerprint(t *testing.T) {
	fp := Fingerprint("abc")
	if len(fp) != 12 {
		t.Fatalf("fp len=%d", len(fp))
	}
}

func TestMatchPrefix(t *testing.T) {
	if !MatchPrefix("abcdef", "abc") {
		t.Fatal("should match prefix")
	}
	if MatchPrefix("abc", "abcdef") {
		t.Fatal("longer prefix should not match")
	}
}
