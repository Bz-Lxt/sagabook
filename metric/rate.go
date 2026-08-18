package metric

// Ratio 返回 ok 占 all 的比例；all 非正返回 0。
func Ratio(ok, all int64) float64 {
	if all <= 0 {
		return 0
	}
	return float64(ok) / float64(all)
}

// Percent 返回 0-100 的百分比整数。
func Percent(ok, all int64) int {
	if all <= 0 {
		return 0
	}
	p := ok * 100 / all
	if p > 100 {
		p = 100
	}
	return int(p)
}

// Rate 记录一次成功与总次数，便于计算成功率。
type Rate struct {
	OK   int64
	All  int64
}

// Success 把一次成功与否并入。
func (r *Rate) Success(ok bool) {
	r.All++
	if ok {
		r.OK++
	}
}

// Value 返回当前成功率。
func (r *Rate) Value() float64 { return Ratio(r.OK, r.All) }

// Pct 返回当前成功率百分比。
func (r *Rate) Pct() int { return Percent(r.OK, r.All) }

// Reset 清零。
func (r *Rate) Reset() { r.OK, r.All = 0, 0 }

// Failure 返回失败次数。
func (r *Rate) Failure() int64 {
	if r.All < r.OK {
		return 0
	}
	return r.All - r.OK
}
