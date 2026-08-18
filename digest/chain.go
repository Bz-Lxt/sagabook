package digest

// Chain 把前一个摘要与下一个值拼接后再次取摘要，构造一条依赖链。
func Chain(prev, next string) string {
	return SumString(prev + "|" + next)
}

// VerifyChain 报告 ids 是否可以串成一条非空链。
func VerifyChain(ids []string) bool {
	if len(ids) == 0 {
		return true
	}
	acc := ids[0]
	for i := 1; i < len(ids); i++ {
		acc = Chain(acc, ids[i])
	}
	return acc != ""
}

// ChainFrom 从给定起点依次把后续值并入，返回最终摘要。
func ChainFrom(seed string, more ...string) string {
	acc := seed
	for _, m := range more {
		acc = Chain(acc, m)
	}
	return acc
}

// LinkSingle 返回单步链的摘要，等价于对 seed|next 取摘要。
func LinkSingle(seed, next string) string { return Chain(seed, next) }

// ChainLength 返回 ids 链上需要执行的摘要次数（n-1，n<1 返回 0）。
func ChainLength(ids []string) int {
	if len(ids) <= 1 {
		return 0
	}
	return len(ids) - 1
}
