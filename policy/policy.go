package policy

import "github.com/Bz-Lxt/sagabook/types"

// MaxSteps 返回不超过 limit 的合理步骤上限；limit 非正按 64。
func MaxSteps(limit int) int {
	if limit <= 0 {
		return 64
	}
	if limit > 4096 {
		return 4096
	}
	return limit
}

// MaxAttempts 返回单步最大尝试次数；limit 非正按 3，上限 32。
func MaxAttempts(limit int) int {
	if limit <= 0 {
		return 3
	}
	if limit > 32 {
		return 32
	}
	return limit
}

// StepLimit 返回给定 limit 与配置 limit 的较小者，保证不超过全局上限。
func StepLimit(limit, global int) int {
	a := MaxSteps(limit)
	b := MaxSteps(global)
	if a < b {
		return a
	}
	return b
}

// ShouldRetry 报告在已尝试 tries 次后是否还允许重试。
func ShouldRetry(tries, limit int) bool { return tries < MaxAttempts(limit) }

// WithinLimit 报告 saga 步骤数是否在允许范围内。
func WithinLimit(steps, limit int) bool { return steps > 0 && steps <= MaxSteps(limit) }

// ApproveSteps 校验步骤数是否合法，非法返回 ErrInvalid。
func ApproveSteps(steps, limit int) error {
	if steps <= 0 {
		return types.ErrNoSteps
	}
	if steps > MaxSteps(limit) {
		return types.ErrInvalid
	}
	return nil
}
