package clock

import "time"

// Format 把时刻格式化为本地秒级串；零值返回空串。
func Format(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

// Parse 把 Format 的产物解析回时刻；空串返回零值。
func Parse(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	return time.ParseInLocation("2006-01-02 15:04:05", s, Zone())
}

// Since 返回 now 相对 t 的经过时长；任一为零则返回 0。
func Since(now, t time.Time) time.Duration {
	if t.IsZero() || now.IsZero() {
		return 0
	}
	return now.Sub(t)
}

// AddSeconds 把时刻向前推 sec 秒；0 直接返回原值。
func AddSeconds(t time.Time, sec int) time.Time {
	if sec == 0 {
		return t
	}
	return t.Add(time.Duration(sec) * time.Second)
}

// AddDuration 把时刻向前推 d；d 非正直接返回原值。
func AddDuration(t time.Time, d time.Duration) time.Time {
	if d <= 0 {
		return t
	}
	return t.Add(d)
}

// Zone 返回北京时区的 *time.Location。
func Zone() *time.Location {
	return time.FixedZone("CST", int(Offset.Seconds()))
}

// StartOfDay 返回 t 所在自然日的 0 点（按北京时区）。
func StartOfDay(t time.Time) time.Time {
	loc := Zone()
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

// AgeSeconds 返回 now 相对 t 的秒数；任一为零或 t 在未来则返回 0。
func AgeSeconds(now, t time.Time) int64 {
	d := Since(now, t)
	if d <= 0 {
		return 0
	}
	return int64(d.Seconds())
}
