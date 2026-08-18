package textutil

import "strings"

// Chunk 把 body 按 size 切片成多段；size 非正按 4096 处理，空输入返回 nil。
func Chunk(body []byte, size int) [][]byte {
	if size <= 0 {
		size = 4096
	}
	if len(body) == 0 {
		return nil
	}
	out := make([][]byte, 0, (len(body)+size-1)/size)
	for i := 0; i < len(body); i += size {
		j := i + size
		if j > len(body) {
			j = len(body)
		}
		part := make([]byte, j-i)
		copy(part, body[i:j])
		out = append(out, part)
	}
	return out
}

// Concat 把多段字节按顺序拼回。
func Concat(parts [][]byte) []byte {
	n := 0
	for _, p := range parts {
		n += len(p)
	}
	out := make([]byte, 0, n)
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// Lines 按 \n 切分串，去掉每行首尾空白，丢空行。
func Lines(s string) []string {
	parts := strings.Split(s, "\n")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// JoinLines 用换行符把切片拼成多行串。
func JoinLines(items []string) string {
	clean := make([]string, 0, len(items))
	for _, it := range items {
		it = strings.TrimSpace(it)
		if it != "" {
			clean = append(clean, it)
		}
	}
	return strings.Join(clean, "\n")
}

// Partition 把切片按谓词分成满足与不满足两组。
func Partition(items []string, pred func(string) bool) (yes, no []string) {
	for _, it := range items {
		if pred(it) {
			yes = append(yes, it)
			continue
		}
		no = append(no, it)
	}
	return yes, no
}

// DedupeStrings 按出现顺序去重。
func DedupeStrings(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, it := range items {
		if _, ok := seen[it]; ok {
			continue
		}
		seen[it] = struct{}{}
		out = append(out, it)
	}
	return out
}

// TruncateBytes 把字节切片截断到 n 字节；n 非正返回空切片。
func TruncateBytes(b []byte, n int) []byte {
	if n <= 0 {
		return nil
	}
	if len(b) <= n {
		out := make([]byte, len(b))
		copy(out, b)
		return out
	}
	out := make([]byte, n)
	copy(out, b)
	return out
}
