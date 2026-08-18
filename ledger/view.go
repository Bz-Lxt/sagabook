package ledger

// View 是账本的一个聚合视图。
type View struct {
	Total    int
	ByKind   map[string]int
	BySaga   map[string]int
	FirstAt  string
	LastAt   string
}

// Summarize 把记录列表压缩成一个视图。
func Summarize(items []Entry) View {
	v := View{
		Total:  len(items),
		ByKind: map[string]int{},
		BySaga: map[string]int{},
	}
	for _, it := range items {
		v.ByKind[it.Kind]++
		v.BySaga[it.SagaID]++
		if it.Stamp != "" {
			if v.FirstAt == "" || it.Stamp < v.FirstAt {
				v.FirstAt = it.Stamp
			}
			if it.Stamp > v.LastAt {
				v.LastAt = it.Stamp
			}
		}
	}
	return v
}

// GroupByKind 按类别把记录分组。
func GroupByKind(items []Entry) map[string][]Entry {
	out := map[string][]Entry{}
	for _, it := range items {
		out[it.Kind] = append(out[it.Kind], it)
	}
	return out
}

// GroupBySaga 按 saga id 把记录分组。
func GroupBySaga(items []Entry) map[string][]Entry {
	out := map[string][]Entry{}
	for _, it := range items {
		out[it.SagaID] = append(out[it.SagaID], it)
	}
	return out
}

// SagaIDs 返回出现过的不重复 saga id（按首次出现顺序）。
func SagaIDs(items []Entry) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(items))
	for _, it := range items {
		if _, ok := seen[it.SagaID]; ok {
			continue
		}
		seen[it.SagaID] = struct{}{}
		out = append(out, it.SagaID)
	}
	return out
}

// Kinds 返回出现过的不重复类别（按首次出现顺序）。
func Kinds(items []Entry) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(items))
	for _, it := range items {
		if _, ok := seen[it.Kind]; ok {
			continue
		}
		seen[it.Kind] = struct{}{}
		out = append(out, it.Kind)
	}
	return out
}

// NoteOf 把记录的备注拼成一个用分号分隔的串。
func NoteOf(items []Entry) string {
	out := ""
	for i, it := range items {
		if it.Note == "" {
			continue
		}
		if i > 0 {
			out += ";"
		}
		out += it.Note
	}
	return out
}
