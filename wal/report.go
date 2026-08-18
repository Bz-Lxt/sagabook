package wal

import (
	"encoding/json"
	"fmt"
)

// Report 是对一段日志记录列表的完整性自检报告。
type Report struct {
	Total       int            `json:"total"`
	Intact      bool           `json:"intact"`
	Gaps        int            `json:"gaps"`
	Duplicates  int            `json:"duplicates"`
	ByOp        map[string]int `json:"by_op"`
	FirstSeq    uint64         `json:"first_seq"`
	LastSeq     uint64         `json:"last_seq"`
	BodyBytes   int            `json:"body_bytes"`
	Healthy     bool           `json:"healthy"`
	OpSequence  []string       `json:"op_sequence"`
	DuplicateAt []uint64       `json:"duplicate_at,omitempty"`
	GapBefore   []uint64       `json:"gap_before,omitempty"`
}

// Analyze 对记录列表做完整性自检并返回结构化报告。
func Analyze(recs []Record) Report {
	r := Report{
		Total:      len(recs),
		Intact:     Intact(recs),
		Gaps:       Gaps(recs),
		Duplicates: Duplicates(recs),
		ByOp:       CountByOp(recs),
		Healthy:    Verify(recs),
	}
	r.OpSequence = opNames(recs)
	r.FirstSeq, r.LastSeq = rangeSeqs(recs)
	r.BodyBytes = totalBodyBytes(recs)
	r.DuplicateAt = duplicateSeqs(recs)
	r.GapBefore = gapSeqs(recs)
	return r
}

// ReportJSON 把报告序列化为 pretty JSON。
func ReportJSON(recs []Record) ([]byte, error) {
	return json.MarshalIndent(Analyze(recs), "", "  ")
}

// opNames 返回按出现顺序的各记录操作名。
func opNames(recs []Record) []string {
	out := make([]string, 0, len(recs))
	for _, r := range recs {
		out = append(out, r.Op)
	}
	return out
}

// rangeSeqs 返回最小与最大序号；空列表返回 (0,0)。
func rangeSeqs(recs []Record) (uint64, uint64) {
	if len(recs) == 0 {
		return 0, 0
	}
	min, max := recs[0].Seq, recs[0].Seq
	for _, r := range recs[1:] {
		if r.Seq < min {
			min = r.Seq
		}
		if r.Seq > max {
			max = r.Seq
		}
	}
	return min, max
}

// totalBodyBytes 统计所有记录载荷字节总和，用于预估重放成本。
func totalBodyBytes(recs []Record) int {
	n := 0
	for _, r := range recs {
		n += len(r.Body)
	}
	return n
}

// duplicateSeqs 返回出现重复的序号（去重后按升序）。
func duplicateSeqs(recs []Record) []uint64 {
	seen := map[uint64]int{}
	for _, r := range recs {
		seen[r.Seq]++
	}
	out := []uint64{}
	for s, c := range seen {
		if c > 1 {
			out = append(out, s)
		}
	}
	sortUint64s(out)
	return out
}

// gapSeqs 返回在 1..max 范围内缺失的序号（升序）。
func gapSeqs(recs []Record) []uint64 {
	if len(recs) == 0 {
		return nil
	}
	max := LastSeq(recs)
	seen := map[uint64]struct{}{}
	for _, r := range recs {
		seen[r.Seq] = struct{}{}
	}
	out := []uint64{}
	for i := uint64(1); i <= max; i++ {
		if _, ok := seen[i]; !ok {
			out = append(out, i)
		}
	}
	return out
}

// sortUint64s 对切片做简单选择排序，避免引入 sort 以保持包内零额外依赖。
func sortUint64s(a []uint64) {
	for i := 0; i < len(a); i++ {
		m := i
		for j := i + 1; j < len(a); j++ {
			if a[j] < a[m] {
				m = j
			}
		}
		if m != i {
			a[i], a[m] = a[m], a[i]
		}
	}
}

// SummaryLine 把分析报告压成一行可读串，供日志打印。
func (r Report) SummaryLine() string {
	status := "healthy"
	if !r.Healthy {
		status = "corrupt"
	}
	return fmt.Sprintf("wal %s total=%d gaps=%d dups=%d seq=%d..%d bytes=%d",
		status, r.Total, r.Gaps, r.Duplicates, r.FirstSeq, r.LastSeq, r.BodyBytes)
}

// CompactSummary 返回精简摘要 map，便于并入 /v1/stats。
func (r Report) CompactSummary() map[string]any {
	return map[string]any{
		"total":      r.Total,
		"healthy":    r.Healthy,
		"gaps":       r.Gaps,
		"duplicates": r.Duplicates,
		"first_seq":  r.FirstSeq,
		"last_seq":   r.LastSeq,
		"body_bytes": r.BodyBytes,
	}
}

// Diff 返回 a 与 b 在序号集合上的差异：a 有而 b 无的序号，按升序。
// 用于比较两份日志重放结果，定位丢失或截断的记录。
func Diff(a, b []Record) []uint64 {
	bset := map[uint64]struct{}{}
	for _, r := range b {
		bset[r.Seq] = struct{}{}
	}
	out := []uint64{}
	for _, r := range a {
		if _, ok := bset[r.Seq]; !ok {
			out = append(out, r.Seq)
		}
	}
	sortUint64s(out)
	return out
}

// Common 返回 a 与 b 都有的序号集合（按升序去重）。
func Common(a, b []Record) []uint64 {
	bset := map[uint64]struct{}{}
	for _, r := range b {
		bset[r.Seq] = struct{}{}
	}
	seen := map[uint64]struct{}{}
	out := []uint64{}
	for _, r := range a {
		if _, ok := bset[r.Seq]; !ok {
			continue
		}
		if _, dup := seen[r.Seq]; dup {
			continue
		}
		seen[r.Seq] = struct{}{}
		out = append(out, r.Seq)
	}
	sortUint64s(out)
	return out
}

// PayloadHash 把一条记录的关键字段压成稳定串，便于比对内容是否一致。
func PayloadHash(r Record) string {
	return r.Op + "|" + uintToString(r.Seq) + "|" + string(r.Body)
}

// MatchPayload 报告两条记录的载荷哈希是否一致。
func MatchPayload(a, b Record) bool { return PayloadHash(a) == PayloadHash(b) }
