package digest

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// Encode 把字节切片编码为小写十六进制串。
func Encode(b []byte) string { return hex.EncodeToString(b) }

// Decode 把十六进制串解码回字节切片；奇数长度或非法字符返回错误。
func Decode(s string) ([]byte, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	if len(s)%2 != 0 {
		return nil, fmt.Errorf("odd hex length")
	}
	return hex.DecodeString(s)
}

// Short 把串截断到 n 个字符；n 非正或串更短则原样返回。
func Short(s string, n int) string {
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}

// EqualFold 比较两个十六进制串是否相等（忽略大小写与首尾空白）。
func EqualFold(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// MustDecode 是 Decode 的 panic 变体，仅用于已知合法的常量输入。
func MustDecode(s string) []byte {
	b, err := Decode(s)
	if err != nil {
		panic(err)
	}
	return b
}
