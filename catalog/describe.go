package catalog

import "github.com/Bz-Lxt/sagabook/types"

// Describe 把 saga 状态翻译成中文标签。
func Describe(status string) string {
	switch status {
	case types.StatusPending:
		return "待执行"
	case types.StatusRunning:
		return "执行中"
	case types.StatusDone:
		return "已完成"
	case types.StatusCompensating:
		return "补偿中"
	case types.StatusAborted:
		return "已回滚"
	case types.StatusFailed:
		return "失败"
	default:
		return status
	}
}

// DescribeStep 把单步正向状态翻译成中文标签。
func DescribeStep(state string) string {
	switch state {
	case types.StepPending:
		return "待执行"
	case types.StepDone:
		return "已完成"
	case types.StepFailed:
		return "失败"
	default:
		return state
	}
}

// DescribeComp 把单步补偿状态翻译成中文标签。
func DescribeComp(state string) string {
	switch state {
	case types.CompPending:
		return "待补偿"
	case types.CompDone:
		return "已补偿"
	case types.CompFailed:
		return "补偿失败"
	case types.CompSkipped:
		return "跳过"
	default:
		return state
	}
}

// Severity 返回状态的严重级别：ok/warn/error。
func Severity(status string) string {
	switch status {
	case types.StatusDone, types.StatusPending, types.StatusRunning:
		return "ok"
	case types.StatusCompensating, types.StatusAborted:
		return "warn"
	case types.StatusFailed:
		return "error"
	default:
		return "ok"
	}
}

// TerminalLabel 描述终态 saga 的可读结果。
func TerminalLabel(status string) string {
	switch status {
	case types.StatusDone:
		return "事务成功提交"
	case types.StatusAborted:
		return "事务已回滚"
	case types.StatusFailed:
		return "事务失败"
	default:
		return Describe(status)
	}
}

// ProgressLabel 把百分比映射成简短阶段标签。
func ProgressLabel(p int) string {
	switch {
	case p <= 0:
		return "未开始"
	case p >= 100:
		return "全部完成"
	case p < 34:
		return "初期"
	case p < 67:
		return "中期"
	default:
		return "末期"
	}
}
