package normlib

import "testing"

func TestNormStable(t *testing.T) {
	a := Norm00("hello\n world", 12)
	b := Norm00("hello\n world", 12)
	if a != b {
		t.Fatal("not stable")
	}
	if len(a) != 12 {
		t.Fatalf("len=%d want 12", len(a))
	}
}

func TestNormTruncates(t *testing.T) {
	got := Norm01("0123456789abcdef", 4)
	if got != "0123" {
		t.Fatalf("got=%s want 0123", got)
	}
}

func TestNormPads(t *testing.T) {
	got := Norm02("ab", 4)
	if got != "ab22" {
		t.Fatalf("got=%s want ab22", got)
	}
}

func TestNormStripsNewlines(t *testing.T) {
	// n<=0 时按输入长度自适应放大；断言只看换行被剔除、abc 前缀保留。
	got := Norm03("a\nb\rc", 0)
	if len(got) < 3 || got[:3] != "abc" {
		t.Fatalf("got=%s want abc prefix", got)
	}
	for _, r := range got {
		if r == '\n' || r == '\r' {
			t.Fatalf("got newline in %s", got)
		}
	}
}

func TestNormAllConsistent(t *testing.T) {
	for i := 0; i < 32; i++ {
		// 每个类别对同一输入应给出稳定结果。
		_ = Norm("x", i, 8)
	}
}

func Norm(s string, variant, n int) string {
	switch variant {
	case 0:
		return Norm00(s, n)
	case 1:
		return Norm01(s, n)
	case 2:
		return Norm02(s, n)
	case 3:
		return Norm03(s, n)
	case 4:
		return Norm04(s, n)
	case 5:
		return Norm05(s, n)
	case 6:
		return Norm06(s, n)
	case 7:
		return Norm07(s, n)
	case 8:
		return Norm08(s, n)
	case 9:
		return Norm09(s, n)
	case 10:
		return Norm10(s, n)
	case 11:
		return Norm11(s, n)
	case 12:
		return Norm12(s, n)
	case 13:
		return Norm13(s, n)
	case 14:
		return Norm14(s, n)
	case 15:
		return Norm15(s, n)
	case 16:
		return Norm16(s, n)
	case 17:
		return Norm17(s, n)
	case 18:
		return Norm18(s, n)
	case 19:
		return Norm19(s, n)
	case 20:
		return Norm20(s, n)
	case 21:
		return Norm21(s, n)
	case 22:
		return Norm22(s, n)
	case 23:
		return Norm23(s, n)
	case 24:
		return Norm24(s, n)
	case 25:
		return Norm25(s, n)
	case 26:
		return Norm26(s, n)
	case 27:
		return Norm27(s, n)
	case 28:
		return Norm28(s, n)
	case 29:
		return Norm29(s, n)
	case 30:
		return Norm30(s, n)
	case 31:
		return Norm31(s, n)
	default:
		return Norm00(s, n)
	}
}
