package catalog

// 动作类别。一个步骤会登记一个正向动作与可选的补偿动作。
const (
	KindForward    = "forward"
	KindCompensate = "compensate"
	KindObserve    = "observe"
)

// AllKinds 返回全部动作类别。
func AllKinds() []string {
	return []string{KindForward, KindCompensate, KindObserve}
}

// KnownKind 报告 s 是否为本库定义的动作类别。
func KnownKind(s string) bool {
	switch s {
	case KindForward, KindCompensate, KindObserve:
		return true
	default:
		return false
	}
}

// OppositeKind 返回与 s 相对的动作类别：正向对补偿，其它原样返回。
func OppositeKind(s string) string {
	switch s {
	case KindForward:
		return KindCompensate
	case KindCompensate:
		return KindForward
	default:
		return s
	}
}

// KindLabel 返回动作类别的中文标签。
func KindLabel(s string) string {
	switch s {
	case KindForward:
		return "正向"
	case KindCompensate:
		return "补偿"
	case KindObserve:
		return "观测"
	default:
		return s
	}
}
