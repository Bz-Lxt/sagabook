package policy

// BackoffSeconds 返回第 tries 次重试前应等待的秒数（指数退避，上限 64 秒）。
func BackoffSeconds(tries int) int {
	if tries <= 1 {
		return 1
	}
	n := 1
	for i := 1; i < tries && n < 64; i++ {
		n *= 2
	}
	return n
}

// BackoffMillis 返回退避毫秒数。
func BackoffMillis(tries int) int {
	return BackoffSeconds(tries) * 1000
}

// RetryBudget 返回总共可用的重试秒数预算。
func RetryBudget(tries int) int {
	total := 0
	for i := 1; i <= tries; i++ {
		total += BackoffSeconds(i)
	}
	return total
}

// JitterSeconds 在退避秒数上叠加一个固定抖动，避免多实例同步重试。
func JitterSeconds(tries, jitter int) int {
	base := BackoffSeconds(tries)
	if jitter <= 0 {
		return base
	}
	return base + (jitter % (base + 1))
}

// MaxBackoff 返回退避序列的上限。
func MaxBackoff() int { return 64 }
