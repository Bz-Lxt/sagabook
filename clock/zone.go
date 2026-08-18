package clock

// Name 返回业务时区的标准名。
func Name() string { return "Asia/Shanghai" }

// OffsetSeconds 返回业务时区相对 UTC 的偏移秒数。
func OffsetSeconds() int { return int(Offset.Seconds()) }

// OffsetHours 返回业务时区相对 UTC 的偏移小时数。
func OffsetHours() int { return int(Offset.Hours()) }

// Canonical 把任意时区名归一到本服务支持的名字；不支持则返回空。
func Canonical(name string) string {
	switch name {
	case "Asia/Shanghai", "CST", "GMT+8", "+08:00":
		return Name()
	default:
		return ""
	}
}
