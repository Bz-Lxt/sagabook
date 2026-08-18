package digest

import "testing"

func TestSumStable(t *testing.T) {
	a := SumString("hello")
	b := SumString("hello")
	if a != b {
		t.Fatal("sum not stable")
	}
	if a == SumString("world") {
		t.Fatal("collision")
	}
}

func TestEncodeDecode(t *testing.T) {
	b := []byte{0x01, 0x02, 0xff}
	s := Encode(b)
	out, err := Decode(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != len(b) || out[0] != b[0] || out[2] != b[2] {
		t.Fatalf("decode mismatch %v", out)
	}
}

func TestNormalizeID(t *testing.T) {
	got := NormalizeID("GHIJ!@#abc123")
	if got != "abc123" {
		t.Fatalf("normalize=%s want abc123", got)
	}
}

func TestChainAndVerify(t *testing.T) {
	ids := []string{"a", "b", "c"}
	if !VerifyChain(ids) {
		t.Fatal("verify should pass")
	}
}

func TestShort(t *testing.T) {
	s := "0123456789abcdef"
	if Short(s, 4) != "0123" {
		t.Fatalf("short=%s", Short(s, 4))
	}
	if Short(s, 100) != s {
		t.Fatal("short over-long should return original")
	}
}

func TestCRC32(t *testing.T) {
	got := CRC32([]byte("123456789"))
	if got != 0xCBF43926 {
		t.Fatalf("crc32=0x%x want 0xCBF43926", got)
	}
}

func TestMix64Deterministic(t *testing.T) {
	a := Mix64Strings("x", "y")
	b := Mix64Strings("x", "y")
	if a != b {
		t.Fatal("mix64 not deterministic")
	}
}

func TestPadHex(t *testing.T) {
	if PadHex("abc", 5) != "abc00" {
		t.Fatalf("pad=%s", PadHex("abc", 5))
	}
	if LeftPadHex("abc", 5) != "00abc" {
		t.Fatalf("leftpad=%s", LeftPadHex("abc", 5))
	}
}

func TestIsHex(t *testing.T) {
	if !IsHex("0123456789abcdef") {
		t.Fatal("should be hex")
	}
	if IsHex("xyz") {
		t.Fatal("should not be hex")
	}
}

func TestFingerprint(t *testing.T) {
	fp := Fingerprint([]byte("saga"))
	if len(fp) != 12 {
		t.Fatalf("fingerprint len=%d want 12", len(fp))
	}
}

func TestCanonical(t *testing.T) {
	if Canonical("  A\tB  C ") != "a b c" {
		t.Fatalf("canonical=%q", Canonical("  A\tB  C "))
	}
	if Canonical("") != "" {
		t.Fatal("empty canonical")
	}
}

func TestCheckDigitRoundtrip(t *testing.T) {
	s := "abc123"
	c := AppendCheck(s)
	if !VerifyCheck(c) {
		t.Fatalf("verify failed for %s", c)
	}
	// 篡改一位后应校验失败
	tampered := c[:len(c)-2] + "0" + string(c[len(c)-1])
	if VerifyCheck(tampered) {
		t.Fatal("tampered should fail verify")
	}
	if VerifyCheck("a") {
		t.Fatal("too short should fail")
	}
}

func TestDistanceAndPrefix(t *testing.T) {
	if Distance("abc", "abd") != 1 {
		t.Fatal("distance")
	}
	if Distance("ab", "abc") != -1 {
		t.Fatal("unequal length distance")
	}
	if PrefixMatch("abcdef", "abxyz") != 2 {
		t.Fatal("prefix match")
	}
}

func TestMask(t *testing.T) {
	if Mask("abcdef", 2) != "ab**ef" {
		t.Fatalf("mask=%s", Mask("abcdef", 2))
	}
	if Mask("ab", 2) != "**" {
		t.Fatalf("short mask=%s", Mask("ab", 2))
	}
}
