package types

// Summary 是 saga 的压缩视图，用于列表与最近错误页。
type Summary struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Status      string `json:"status"`
	Total       int    `json:"total"`
	ForwardDone int    `json:"forward_done"`
	CompDone    int    `json:"comp_done"`
	LastError   string `json:"last_error,omitempty"`
	Updated     string `json:"updated"`
}

// Progress 返回 0-100 的完成百分比（正向完成数 / 总步骤数）。
func (sm Summary) Progress() int {
	if sm.Total <= 0 {
		return 0
	}
	p := sm.ForwardDone * 100 / sm.Total
	if p > 100 {
		p = 100
	}
	return p
}

// Healthy 表示 saga 未进入补偿或失败状态。
func (sm Summary) Healthy() bool {
	switch sm.Status {
	case StatusDone, StatusRunning, StatusPending:
		return true
	default:
		return false
	}
}

// Summaries 把多个 Summary 按更新时间稳定的原顺序返回（不排序，保留插入序）。
func Summaries(items []Summary) []Summary {
	out := make([]Summary, len(items))
	copy(out, items)
	return out
}

// FilterStatus 按状态过滤摘要列表。
func FilterStatus(items []Summary, status string) []Summary {
	out := make([]Summary, 0, len(items))
	for _, it := range items {
		if it.Status == status {
			out = append(out, it)
		}
	}
	return out
}

// CountStatus 统计某状态在列表中的出现次数。
func CountStatus(items []Summary, status string) int {
	n := 0
	for _, it := range items {
		if it.Status == status {
			n++
		}
	}
	return n
}
