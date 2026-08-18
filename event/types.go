package event

// 事件类别常量。
const (
	KindBegin       = "begin"
	KindAdvance     = "advance"
	KindCompensate  = "compensate"
	KindComplete    = "complete"
	KindAbort       = "abort"
	KindRecover     = "recover"
	KindCompFailed  = "comp_failed"
	KindStepFailed  = "step_failed"
)

// Event 描述一次领域事件。
type Event struct {
	Kind   string `json:"kind"`
	ID     string `json:"id"`
	Step   int    `json:"step,omitempty"`
	Note   string `json:"note,omitempty"`
	Stamp  string `json:"stamp,omitempty"`
}

// IsTerminal 报告事件是否描述一个终态转换。
func (e Event) IsTerminal() bool {
	switch e.Kind {
	case KindComplete, KindAbort:
		return true
	default:
		return false
	}
}

// IsFailure 报告事件是否携带失败信息。
func (e Event) IsFailure() bool {
	switch e.Kind {
	case KindStepFailed, KindCompFailed:
		return true
	default:
		return false
	}
}

// AllKinds 返回全部事件类别。
func AllKinds() []string {
	return []string{
		KindBegin, KindAdvance, KindCompensate, KindComplete, KindAbort,
		KindRecover, KindCompFailed, KindStepFailed,
	}
}

// KnownKind 报告 s 是否为已知事件类别。
func KnownKind(s string) bool {
	for _, k := range AllKinds() {
		if k == s {
			return true
		}
	}
	return false
}
