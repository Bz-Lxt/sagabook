package digest

import "strings"

// NormalizeID 把任意串归一为小写十六进制字符序列：只保留 0-9a-f，其余丢弃。
func NormalizeID(raw string) string {
	raw = strings.TrimSpace(strings.ToLower(raw))
	out := make([]byte, 0, len(raw))
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') {
			out = append(out, c)
		}
	}
	return string(out)
}

// PadHex 用 '0' 在右侧把串补齐到 n 字符；串更长则截断到 n。
func PadHex(s string, n int) string {
	if len(s) >= n {
		return s[:n]
	}
	return s + strings.Repeat("0", n-len(s))
}

// LeftPadHex 用 '0' 在左侧把串补齐到 n 字符；串更长则截断。
func LeftPadHex(s string, n int) string {
	if len(s) >= n {
		return s[:n]
	}
	return strings.Repeat("0", n-len(s)) + s
}

// IsHex 报告 s 是否全部由十六进制字符组成。
func IsHex(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// CountRunes 返回串的码点数，用于判断是否超长。
func CountRunes(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}
