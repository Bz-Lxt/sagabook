package wal

import (
	"fmt"
	"os"
)

// ReplayFile 读取并重放整个日志文件，按帧序解析为记录切片。
// 文件不存在视为空日志，返回 nil 与 nil 错误。
func ReplayFile(path string) ([]Record, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Record
	i := 0
	for i+HeaderLen <= len(raw) {
		n := int(uint32(raw[i+4])<<24 | uint32(raw[i+5])<<16 | uint32(raw[i+6])<<8 | uint32(raw[i+7]))
		end := i + HeaderLen + n
		if n < 0 || end > len(raw) {
			break
		}
		rec, err := Decode(raw[i:end])
		if err != nil {
			return nil, fmt.Errorf("replay offset %d: %w", i, err)
		}
		out = append(out, rec)
		i = end
	}
	return out, nil
}

// FilterOp 按操作名过滤记录列表。
func FilterOp(recs []Record, op string) []Record {
	out := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Op == op {
			out = append(out, rec)
		}
	}
	return out
}

// LastSeq 返回记录列表中的最大序号；空列表返回 0。
func LastSeq(recs []Record) uint64 {
	var n uint64
	for _, rec := range recs {
		if rec.Seq > n {
			n = rec.Seq
		}
	}
	return n
}

// FirstOp 返回第一条指定操作名的记录；不存在返回 false。
func FirstOp(recs []Record, op string) (Record, bool) {
	for _, rec := range recs {
		if rec.Op == op {
			return rec, true
		}
	}
	return Record{}, false
}

// LastOp 返回最后一条指定操作名的记录；不存在返回 false。
func LastOp(recs []Record, op string) (Record, bool) {
	for i := len(recs) - 1; i >= 0; i-- {
		if recs[i].Op == op {
			return recs[i], true
		}
	}
	return Record{}, false
}

// ForEach 按顺序遍历记录，对每条调用 fn；fn 返回 false 时提前停止。
func ForEach(recs []Record, fn func(Record) bool) {
	for _, rec := range recs {
		if !fn(rec) {
			return
		}
	}
}
