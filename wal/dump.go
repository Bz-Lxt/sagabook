package wal

import "encoding/json"

// DumpJSON 把记录列表序列化为 JSON 字节数组。
func DumpJSON(recs []Record) ([]byte, error) {
	return json.Marshal(recs)
}

// CountByOp 统计各操作名出现次数。
func CountByOp(recs []Record) map[string]int {
	out := map[string]int{}
	for _, rec := range recs {
		out[rec.Op]++
	}
	return out
}

// CountBySeq 返回记录总数（即最大序号近似值）。
func CountBySeq(recs []Record) int { return len(recs) }

// Ops 返回出现过的操作名（按首次出现顺序）。
func Ops(recs []Record) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(recs))
	for _, rec := range recs {
		if _, ok := seen[rec.Op]; ok {
			continue
		}
		seen[rec.Op] = struct{}{}
		out = append(out, rec.Op)
	}
	return out
}

// Sample 返回前 n 条记录的拷贝。
func Sample(recs []Record, n int) []Record {
	if n <= 0 {
		return nil
	}
	if len(recs) <= n {
		out := make([]Record, len(recs))
		copy(out, recs)
		return out
	}
	out := make([]Record, n)
	copy(out, recs)
	return out
}

// DumpLines 把记录压成可读的多行串，每行 “seq op stamp”。
func DumpLines(recs []Record) string {
	out := ""
	for _, rec := range recs {
		out += rec.SeqLine() + "\n"
	}
	return out
}

// SeqLine 返回单条记录的可读行。
func (r Record) SeqLine() string {
	return r.Stamp + " " + r.Op + " seq=" + uintToString(r.Seq)
}

// uintToString 把序号转成十进制串，避免在热路径引入 fmt。
func uintToString(n uint64) string {
	if n == 0 {
		return "0"
	}
	buf := [20]byte{}
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
