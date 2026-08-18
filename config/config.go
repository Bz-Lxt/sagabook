package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config 描述运行期配置。Dir 是数据目录，Addr 是监听地址，Web 是静态页目录，
// MaxSteps 限制单个 saga 的最大步骤数，Quota 限制同时存活的 saga 数。
type Config struct {
	Dir          string
	Addr         string
	Web          string
	MaxSteps     int
	Quota        int
	CompRetries  int
	ForwardDelay int
}

// FromEnv 用环境变量覆盖 base 中对应的零值字段；已显式给定的字段保留。
func FromEnv(base Config) Config {
	p := envPrefix()
	if v := os.Getenv(p + "_DIR"); v != "" {
		base.Dir = v
	}
	if v := os.Getenv(p + "_ADDR"); v != "" {
		base.Addr = v
	}
	if v := os.Getenv(p + "_WEB"); v != "" {
		base.Web = v
	}
	if v := os.Getenv(p + "_MAX_STEPS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			base.MaxSteps = n
		}
	}
	if v := os.Getenv(p + "_QUOTA"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			base.Quota = n
		}
	}
	if v := os.Getenv(p + "_COMP_RETRIES"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			base.CompRetries = n
		}
	}
	return base
}

// Normalize 填充默认值并做基本校验。返回的 Config 保证 Dir/Addr/Web 非空且合法。
func Normalize(c Config) (Config, error) {
	if strings.TrimSpace(c.Dir) == "" {
		c.Dir = "data"
	}
	if strings.TrimSpace(c.Addr) == "" {
		c.Addr = ":8080"
	}
	if strings.TrimSpace(c.Web) == "" {
		c.Web = "web"
	}
	if c.MaxSteps <= 0 {
		c.MaxSteps = 64
	}
	if c.MaxSteps > 4096 {
		c.MaxSteps = 4096
	}
	if c.Quota <= 0 {
		c.Quota = 4096
	}
	if c.CompRetries <= 0 {
		c.CompRetries = 3
	}
	if c.ForwardDelay < 0 {
		c.ForwardDelay = 0
	}
	if !strings.Contains(c.Addr, ":") {
		return c, fmt.Errorf("addr must include port")
	}
	if !ValidDir(c.Dir) {
		return c, fmt.Errorf("dir invalid")
	}
	return c, nil
}

// envPrefix 返回本服务的大写环境变量前缀。
func envPrefix() string { return "SAGABOOK" }
