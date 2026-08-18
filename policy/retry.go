package policy

// RetryDecision 描述一次重试决策。
type RetryDecision struct {
	Attempts int
	GiveUp   bool
}

// Decide 在已尝试 tries 次后给出决策；超过上限则 GiveUp=true。
func Decide(tries, limit int) RetryDecision {
	if ShouldRetry(tries, limit) {
		return RetryDecision{Attempts: tries + 1, GiveUp: false}
	}
	return RetryDecision{Attempts: tries, GiveUp: true}
}

// WaitSeconds 是 BackoffSeconds 的语义别名，用于补偿退避场景。
func WaitSeconds(tries int) int { return BackoffSeconds(tries) }

// Exhausted 报告尝试次数是否已耗尽。
func Exhausted(tries, limit int) bool { return tries >= MaxAttempts(limit) }

// Remaining 报告剩余可重试次数；非负。
func Remaining(tries, limit int) int {
	mx := MaxAttempts(limit)
	if tries >= mx {
		return 0
	}
	return mx - tries
}

// NextAttempt 把尝试次数加一并返回新值，同时给出是否耗尽。
func NextAttempt(tries, limit int) (int, bool) {
	next := tries + 1
	return next, Exhausted(next, limit)
}
