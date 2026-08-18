package wal

// Intact 报告记录列表的序号是否单调非降。
func Intact(recs []Record) bool {
	var prev uint64
	for _, rec := range recs {
		if rec.Seq < prev {
			return false
		}
		prev = rec.Seq
	}
	return true
}

// ValidateMagic 报告字节切片首部是否匹配帧魔数。
func ValidateMagic(raw []byte) bool {
	if len(raw) < 4 {
		return false
	}
	return uint32(raw[0])<<24|uint32(raw[1])<<16|uint32(raw[2])<<8|uint32(raw[3]) == Magic
}

// CheckFrames 校验整段字节能否被整除为合法帧（不要求内容可解码）。
func CheckFrames(raw []byte) bool {
	i := 0
	for i+HeaderLen <= len(raw) {
		n := int(uint32(raw[i+4])<<24 | uint32(raw[i+5])<<16 | uint32(raw[i+6])<<8 | uint32(raw[i+7]))
		end := i + HeaderLen + n
		if end > len(raw) {
			return false
		}
		i = end
	}
	return i == len(raw)
}

// Gaps 返回序号序列中缺失的序号数（基于 1..max 的连续假设）。
func Gaps(recs []Record) int {
	if len(recs) == 0 {
		return 0
	}
	max := LastSeq(recs)
	seen := make(map[uint64]struct{}, len(recs))
	for _, rec := range recs {
		seen[rec.Seq] = struct{}{}
	}
	gaps := 0
	for i := uint64(1); i <= max; i++ {
		if _, ok := seen[i]; !ok {
			gaps++
		}
	}
	return gaps
}

// Duplicates 返回重复出现的序号数。
func Duplicates(recs []Record) int {
	seen := map[uint64]int{}
	for _, rec := range recs {
		seen[rec.Seq]++
	}
	n := 0
	for _, c := range seen {
		if c > 1 {
			n += c - 1
		}
	}
	return n
}

// Verify 整体校验：序号连续、无重复。
func Verify(recs []Record) bool {
	return Intact(recs) && Gaps(recs) == 0 && Duplicates(recs) == 0
}
