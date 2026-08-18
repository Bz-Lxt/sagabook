package textutil

import "strings"

// Clip 去掉首尾空白后截断到 n 字符；n 非正或串更短则原样返回。
func Clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}

// NonEmpty 报告去空白后是否非空。
func NonEmpty(s string) bool { return strings.TrimSpace(s) != "" }

// Trim 去掉首尾空白。
func Trim(s string) string { return strings.TrimSpace(s) }

// Clean 去掉首尾空白并把中间连续空白压成单空格。
func Clean(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	out := make([]byte, 0, len(s))
	prevSpace := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			if !prevSpace {
				out = append(out, ' ')
				prevSpace = true
			}
			continue
		}
		out = append(out, c)
		prevSpace = false
	}
	return string(out)
}

// SplitCSV 按逗号切分并去空白、丢空段。
func SplitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// JoinCSV 把切片用逗号拼成串，跳过空串。
func JoinCSV(items []string) string {
	clean := make([]string, 0, len(items))
	for _, it := range items {
		it = strings.TrimSpace(it)
		if it != "" {
			clean = append(clean, it)
		}
	}
	return strings.Join(clean, ",")
}

// LowerClip 小写化后再 Clip。
func LowerClip(s string, n int) string { return Clip(strings.ToLower(s), n) }

// EnsurePrefix 如果 s 没有 prefix 则补上。
func EnsurePrefix(s, prefix string) string {
	if prefix == "" || strings.HasPrefix(s, prefix) {
		return s
	}
	return prefix + s
}

// EnsureSuffix 如果 s 没有 suffix 则补上。
func EnsureSuffix(s, suffix string) string {
	if suffix == "" || strings.HasSuffix(s, suffix) {
		return s
	}
	return s + suffix
}

// CountNonEmpty 统计切片里去空白后非空的元素个数。
func CountNonEmpty(items []string) int {
	n := 0
	for _, it := range items {
		if NonEmpty(it) {
			n++
		}
	}
	return n
}
