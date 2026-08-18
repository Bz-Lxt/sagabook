package config

import "strings"

// ValidDir 报告 dir 是否合法：非空、非根、不含空字节。
func ValidDir(dir string) bool {
	dir = strings.TrimSpace(dir)
	if dir == "" || dir == "/" {
		return false
	}
	return !strings.Contains(dir, "\x00")
}

// ValidAddr 报告 addr 是否含端口且不含空白。
func ValidAddr(addr string) bool {
	return strings.Contains(addr, ":") && !strings.Contains(addr, " ")
}

// ValidPort 报告端口串是否在 1-65535。
func ValidPort(port string) bool {
	if port == "" {
		return false
	}
	for i := 0; i < len(port); i++ {
		if port[i] < '0' || port[i] > '9' {
			return false
		}
	}
	n := 0
	for i := 0; i < len(port); i++ {
		n = n*10 + int(port[i]-'0')
		if n > 65535 {
			return false
		}
	}
	return n >= 1 && n <= 65535
}

// HostPort 从 addr 切出主机与端口两部分；无端口返回原串与空。
func HostPort(addr string) (string, string) {
	i := strings.LastIndex(addr, ":")
	if i < 0 {
		return addr, ""
	}
	return addr[:i], addr[i+1:]
}

// CleanAddr 去掉空白；空串返回 :8080。
func CleanAddr(addr string) string {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return ":8080"
	}
	return addr
}
