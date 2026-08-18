package idgen

import (
	"fmt"
	"sync/atomic"

	"github.com/Bz-Lxt/sagabook/clock"
	"github.com/Bz-Lxt/sagabook/digest"
)

// seq 是进程内单调自增序号，保证同一时刻生成的 id 不会撞车。
var seq uint64

// Next 返回基于 prefix、当前时刻与自增序号的 SHA-256 摘要 id。
func Next(prefix string, clk clock.Clock) string {
	if clk == nil {
		clk = clock.Beijing{}
	}
	n := atomic.AddUint64(&seq, 1)
	raw := fmt.Sprintf("%s|%s|%d", prefix, clock.Format(clk.Now()), n)
	return digest.SumString(raw)
}

// Short 把 id 截断到 16 个十六进制字符，用于展示。
func Short(id string) string { return digest.Short(id, 16) }

// Tag 返回带前缀的短 id，例如 "saga-1a2b…"。便于日志检索。
func Tag(prefix, id string) string {
	if id == "" {
		return ""
	}
	return prefix + "-" + Short(id)
}

// IsTagged 报告 s 是否以给定前缀标签开头。
func IsTagged(s, prefix string) bool {
	return len(s) > len(prefix)+1 && s[:len(prefix)+1] == prefix+"-"
}

// Untag 去掉 Tag 加上的前缀，非标签原样返回。
func Untag(s, prefix string) string {
	if !IsTagged(s, prefix) {
		return s
	}
	return s[len(prefix)+1:]
}

// WithClock 是 Next 的显式时钟变体，等价于 Next(prefix, clk)。
func WithClock(prefix string, clk clock.Clock) string { return Next(prefix, clk) }
