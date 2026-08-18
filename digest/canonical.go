package digest

import "strings"

// Canonical 把任意串归一成可比较的形式：去首尾空白、小写、把连续空白压成单空格。
// 与 NormalizeID 不同，它不丢弃非十六进制字符，用于把用户输入归一为展示与比较基准。
func Canonical(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" {
		return ""
	}
	out := make([]byte, 0, len(raw))
	prevSpace := false
	for i := 0; i < len(raw); i++ {
		c := raw[i]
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

// CheckDigit 用 Luhn 风格算法给十六进制串算一个校验字符（0-9a-f）。
// 把 Canonical(a) 与 CheckDigit 拼起来得到一个带自检能力的 id。
func CheckDigit(hex string) byte {
	if hex == "" {
		return '0'
	}
	sum := 0
	double := false
	for i := len(hex) - 1; i >= 0; i-- {
		c := hex[i]
		v := hexVal(c)
		if double {
			v *= 2
			if v > 15 {
				v -= 16
			}
		}
		sum += v
		double = !double
	}
	rem := sum % 16
	check := (16 - rem) % 16
	return hexDigit(byte(check))
}

// hexVal 把单个十六进制字符转成 0..15；非法字符按 0。
func hexVal(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	default:
		return 0
	}
}

// hexDigit 把 0..15 转成小写十六进制字符。
func hexDigit(b byte) byte {
	if b < 10 {
		return '0' + b
	}
	return 'a' + (b - 10)
}

// AppendCheck 给串追加一个校验字符，返回带校验的串。
func AppendCheck(hex string) string {
	return hex + string(CheckDigit(hex))
}

// VerifyCheck 报告带校验串的最后一位是否与前面内容算出的校验一致。
func VerifyCheck(hex string) bool {
	if len(hex) < 2 {
		return false
	}
	body := hex[:len(hex)-1]
	got := hex[len(hex)-1]
	return got == CheckDigit(body)
}

// Distance 返回两个等长十六进制串的汉明距离（不同字符数）。
// 长度不同返回 -1。
func Distance(a, b string) int {
	if len(a) != len(b) {
		return -1
	}
	n := 0
	for i := 0; i < len(a); i++ {
		if hexVal(a[i]) != hexVal(b[i]) {
			n++
		}
	}
	return n
}

// PrefixMatch 返回两个串的最长公共前缀长度（按字节）。
func PrefixMatch(a, b string) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			return i
		}
	}
	return n
}

// Mask 把串除前 keep 与后 keep 外的字符替换为 '*'，用于日志脱敏。
func Mask(s string, keep int) string {
	if keep < 0 {
		keep = 0
	}
	if len(s) <= keep*2 {
		return strings.Repeat("*", len(s))
	}
	var sb strings.Builder
	sb.WriteString(s[:keep])
	sb.WriteString(strings.Repeat("*", len(s)-keep*2))
	sb.WriteString(s[len(s)-keep:])
	return sb.String()
}
