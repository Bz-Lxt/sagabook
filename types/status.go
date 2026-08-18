package types

// Saga 整体状态机。
const (
	StatusPending      = "pending"
	StatusRunning      = "running"
	StatusDone         = "done"
	StatusCompensating = "compensating"
	StatusAborted      = "aborted"
	StatusFailed       = "failed"
)

// 单步正向动作的执行状态。
const (
	StepPending = "pending"
	StepDone    = "done"
	StepFailed  = "failed"
)

// 单步补偿动作的执行状态。
const (
	CompPending = "pending"
	CompDone    = "done"
	CompFailed  = "failed"
	CompSkipped = "skipped"
)

// Terminal 为 true 表示 saga 已进入终态，不再接受推进或补偿。
func Terminal(status string) bool {
	switch status {
	case StatusDone, StatusAborted, StatusFailed:
		return true
	default:
		return false
	}
}

// CanAdvance 为 true 表示当前状态允许继续推进正向步骤。
func CanAdvance(status string) bool {
	switch status {
	case StatusPending, StatusRunning:
		return true
	default:
		return false
	}
}

// CanCompensate 为 true 表示当前状态允许发起补偿。
func CanCompensate(status string) bool {
	switch status {
	case StatusCompensating, StatusRunning, StatusFailed:
		return true
	default:
		return false
	}
}

// KnownStatus 校验状态串是否来自本领域定义的集合。
func KnownStatus(s string) bool {
	switch s {
	case StatusPending, StatusRunning, StatusDone, StatusCompensating, StatusAborted, StatusFailed:
		return true
	default:
		return false
	}
}

// KnownStep 校验单步正向状态是否合法。
func KnownStep(s string) bool {
	switch s {
	case StepPending, StepDone, StepFailed:
		return true
	default:
		return false
	}
}

// KnownComp 校验单步补偿状态是否合法。
func KnownComp(s string) bool {
	switch s {
	case CompPending, CompDone, CompFailed, CompSkipped:
		return true
	default:
		return false
	}
}
