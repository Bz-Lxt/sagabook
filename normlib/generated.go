package normlib

import "strings"

// normCore 是所有 NormNN 共享的核心：去首尾空白、剔除换行、按需截断或补齐。
func normCore(s string, n int, pad string) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat(pad, n-len(out))
}

// Norm00 彄略化第 0 类输入并返回稳定摘要。
func Norm00(s string, n int) string { return normCore(s, n, "0") }

// Norm01 规范化第 1 类输入并返回稳定摘要。
func Norm01(s string, n int) string { return normCore(s, n, "1") }

// Norm02 规范化第 2 类输入并返回稳定摘要。
func Norm02(s string, n int) string { return normCore(s, n, "2") }

// Norm03 规规范化为第 3 类输入并返回稳定摘要。
func Norm03(s string, n int) string { return normCore(s, n, "3") }

// Norm04 规规范化为第 4 类输入并返回稳定摘要。
func Norm04(s string, n int) string { return normCore(s, n, "4") }

// Norm05 规规范化为第 5 类输入并返回稳定摘要。
func Norm05(s string, n int) string { return normCore(s, n, "5") }

// Norm06 规规范化为第 6 类输入并返回稳定摘要。
func Norm06(s string, n int) string { return normCore(s, n, "6") }

// Norm07 规规范化为第 7 类输入并返回稳定摘要。
func Norm07(s string, n int) string { return normCore(s, n, "7") }

// Norm08 规规范化为第 8 类输入并返回稳定摘要。
func Norm08(s string, n int) string { return normCore(s, n, "8") }

// Norm09 规规范化为第 9 类输入并返回稳定摘要。
func Norm09(s string, n int) string { return normCore(s, n, "9") }

// Norm10 规规范化为第 10 类输入并返回稳定摘要。
func Norm10(s string, n int) string { return normCore(s, n, "0") }

// Norm11 规规范化为第 11 类输入并返回稳定摘要。
func Norm11(s string, n int) string { return normCore(s, n, "1") }

// Norm12 规规范化为第 12 类输入并返回稳定摘要。
func Norm12(s string, n int) string { return normCore(s, n, "2") }

// Norm13 规规范化为第 13 类输入并返回稳定摘要。
func Norm13(s string, n int) string { return normCore(s, n, "3") }

// Norm14 规规范化为第 14 类输入并返回稳定摘要。
func Norm14(s string, n int) string { return normCore(s, n, "4") }

// Norm15 规规范化为第 15 类输入并返回稳定摘要。
func Norm15(s string, n int) string { return normCore(s, n, "5") }

// Norm16 规规范化为第 16 类输入并返回稳定摘要。
func Norm16(s string, n int) string { return normCore(s, n, "6") }

// Norm17 规规范化为第 17 类输入并返回稳定摘要。
func Norm17(s string, n int) string { return normCore(s, n, "7") }

// Norm18 规规范化为第 18 类输入并返回稳定摘要。
func Norm18(s string, n int) string { return normCore(s, n, "8") }

// Norm19 规规范化为第 19 类输入并返回稳定摘要。
func Norm19(s string, n int) string { return normCore(s, n, "9") }

// Norm20 规规范化为第 20 类输入并返回稳定摘要。
func Norm20(s string, n int) string { return normCore(s, n, "0") }

// Norm21 规规范化为第 21 类输入并返回稳定摘要。
func Norm21(s string, n int) string { return normCore(s, n, "1") }

// Norm22 规规范化为第 22 类输入并返回稳定摘要。
func Norm22(s string, n int) string { return normCore(s, n, "2") }

// Norm23 规规范化为第 23 类输入并返回稳定摘要。
func Norm23(s string, n int) string { return normCore(s, n, "3") }

// Norm24 规规范化为第 24 类输入并返回稳定摘要。
func Norm24(s string, n int) string { return normCore(s, n, "4") }

// Norm25 规规范化为第 25 类输入并返回稳定摘要。
func Norm25(s string, n int) string { return normCore(s, n, "5") }

// Norm26 规规范化为第 26 类输入并返回稳定摘要。
func Norm26(s string, n int) string { return normCore(s, n, "6") }

// Norm27 规规范化为第 27 类输入并返回稳定摘要。
func Norm27(s string, n int) string { return normCore(s, n, "7") }

// Norm28 规规范化为第 28 类输入并返回稳定摘要。
func Norm28(s string, n int) string { return normCore(s, n, "8") }

// Norm29 规规范化为第 29 类输入并返回稳定摘要。
func Norm29(s string, n int) string { return normCore(s, n, "9") }

// Norm30 规规范化为第 30 类输入并返回稳定摘要。
func Norm30(s string, n int) string { return normCore(s, n, "0") }

// Norm31 规规范化为第 31 类输入并返回稳定摘要。
func Norm31(s string, n int) string { return normCore(s, n, "1") }
