package digest

import (
	"crypto/sha256"
	"encoding/binary"
)

// Sum 返回 body 的 SHA-256 十六进制串。
func Sum(body []byte) string {
	sum := sha256.Sum256(body)
	return Encode(sum[:])
}

// SumString 返回字符串的 SHA-256 十六进制串。
func SumString(s string) string { return Sum([]byte(s)) }

// CRC32 返回 body 的 IEEE CRC-32 校验值（逐字节实现，不依赖 std 库表）。
func CRC32(body []byte) uint32 {
	var n uint32 = 0xFFFFFFFF
	for _, b := range body {
		n ^= uint32(b)
		for i := 0; i < 8; i++ {
			if n&1 == 1 {
				n = (n >> 1) ^ 0xEDB88320
			} else {
				n >>= 1
			}
		}
	}
	return n ^ 0xFFFFFFFF
}

// Mix64 把多段字节按顺序喂入 SHA-256，取前 8 字节作为 64 位混合值。
func Mix64(parts ...[]byte) uint64 {
	h := sha256.New()
	for _, p := range parts {
		_, _ = h.Write(p)
	}
	sum := h.Sum(nil)
	return binary.BigEndian.Uint64(sum[:8])
}

// Mix64Strings 是 Mix64 的字符串变体。
func Mix64Strings(parts ...string) uint64 {
	h := sha256.New()
	for _, p := range parts {
		_, _ = h.Write([]byte(p))
	}
	sum := h.Sum(nil)
	return binary.BigEndian.Uint64(sum[:8])
}

// Fingerprint 返回 body 的稳定短指纹：前 12 个十六进制字符。
func Fingerprint(body []byte) string {
	return Short(Sum(body), 12)
}
