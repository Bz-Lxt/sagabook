package idgen

// Many 生成 n 个互不相同的 id；n 非正返回 nil。
func Many(prefix string, n int) []string {
	if n <= 0 {
		return nil
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, Next(prefix, nil))
	}
	return out
}

// TagMany 给一组 id 加上前缀标签。
func TagMany(prefix string, ids []string) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, Tag(prefix, id))
	}
	return out
}

// Unique 报告 ids 中是否存在重复。
func Unique(ids []string) bool {
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			return false
		}
		seen[id] = struct{}{}
	}
	return true
}

// CountUnique 返回 ids 中不重复元素的个数。
func CountUnique(ids []string) int {
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		seen[id] = struct{}{}
	}
	return len(seen)
}
