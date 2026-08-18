package event

// FilterKind 按类别过滤事件列表。
func FilterKind(evs []Event, kind string) []Event {
	out := make([]Event, 0, len(evs))
	for _, ev := range evs {
		if ev.Kind == kind {
			out = append(out, ev)
		}
	}
	return out
}

// FilterID 按 saga id 过滤事件列表。
func FilterID(evs []Event, id string) []Event {
	out := make([]Event, 0, len(evs))
	for _, ev := range evs {
		if ev.ID == id {
			out = append(out, ev)
		}
	}
	return out
}

// Recent 返回最近 n 条事件（按原顺序取尾部）。
func Recent(evs []Event, n int) []Event {
	if n <= 0 {
		return nil
	}
	if len(evs) <= n {
		out := make([]Event, len(evs))
		copy(out, evs)
		return out
	}
	out := make([]Event, n)
	copy(out, evs[len(evs)-n:])
	return out
}

// Failures 返回所有失败类事件。
func Failures(evs []Event) []Event {
	out := make([]Event, 0, len(evs))
	for _, ev := range evs {
		if ev.IsFailure() {
			out = append(out, ev)
		}
	}
	return out
}

// CountKind 统计某类别事件出现次数。
func CountKind(evs []Event, kind string) int {
	n := 0
	for _, ev := range evs {
		if ev.Kind == kind {
			n++
		}
	}
	return n
}

// Terminals 返回所有终态事件。
func Terminals(evs []Event) []Event {
	out := make([]Event, 0, len(evs))
	for _, ev := range evs {
		if ev.IsTerminal() {
			out = append(out, ev)
		}
	}
	return out
}
