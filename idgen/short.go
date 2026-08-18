package idgen

import "github.com/Bz-Lxt/sagabook/digest"

// Fingerprint 返回 id 的稳定短指纹（前 12 个十六进制字符）。
func Fingerprint(id string) string { return digest.Fingerprint([]byte(id)) }

// MatchPrefix 报告 id 是否以给定十六进制前缀开头。
func MatchPrefix(id, prefix string) bool {
	if id == "" || prefix == "" {
		return false
	}
	if len(prefix) > len(id) {
		return false
	}
	return id[:len(prefix)] == prefix
}

// Length 返回 id 的字符长度。
func Length(id string) int { return len(id) }

// Valid 报告 id 是否是 16 进制串且长度足够（≥8）。
func Valid(id string) bool {
	if len(id) < 8 {
		return false
	}
	return digest.IsHex(id)
}

// Normalize 把 id 归一到小写十六进制形式。
func Normalize(id string) string { return digest.NormalizeID(id) }

// Compare 按十六进制串的字典序比较两个 id。
func Compare(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}
