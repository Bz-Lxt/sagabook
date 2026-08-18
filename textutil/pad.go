package textutil

import "strings"

// PadRight 用 pad 把 s 补到 width 字符；串更长则原样返回。
func PadRight(s, pad string, width int) string {
	if width <= len(s) || pad == "" {
		return s
	}
	var b strings.Builder
	b.WriteString(s)
	for b.Len() < width {
		b.WriteString(pad)
	}
	out := b.String()
	if len(out) > width {
		out = out[:width]
	}
	return out
}

// PadLeft 用 pad 在左侧把 s 补到 width 字符。
func PadLeft(s, pad string, width int) string {
	if width <= len(s) || pad == "" {
		return s
	}
	var b strings.Builder
	for b.Len()+len(s) < width {
		b.WriteString(pad)
	}
	rest := width - b.Len() - len(s)
	_ = rest
	b.WriteString(s)
	out := b.String()
	if len(out) > width {
		out = out[len(out)-width:]
	}
	return out
}

// Repeat 把 s 重复 n 次；n 非正返回空串。
func Repeat(s string, n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat(s, n)
}

// Ellipsize 把 s 截断到 max 字符，超长则末尾加省略号，总长不超过 max。
func Ellipsize(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if len(s) <= max {
		return s
	}
	if max <= 1 {
		return "…"
	}
	return s[:max-1] + "…"
}

// Quote 给串两端补上引号。
func Quote(s string) string { return `"` + s + `"` }

// LimitRunes 截断到最多 n 个码点，超长末尾加省略号。
func LimitRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	out := []rune{}
	for i, r := range s {
		if i >= n {
			out = append(out, '…')
			break
		}
		out = append(out, r)
	}
	return string(out)
}

// LineCount 统计串里出现的换行符个数加一（空串算 0 行）。
func LineCount(s string) int {
	if s == "" {
		return 0
	}
	n := 1
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			n++
		}
	}
	return n
}
