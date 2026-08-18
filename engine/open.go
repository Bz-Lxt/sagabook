package engine

import (
	"context"
	"path/filepath"
	"sync"

	"github.com/Bz-Lxt/sagabook/action"
	"github.com/Bz-Lxt/sagabook/clock"
	"github.com/Bz-Lxt/sagabook/config"
	"github.com/Bz-Lxt/sagabook/event"
	"github.com/Bz-Lxt/sagabook/ledger"
	"github.com/Bz-Lxt/sagabook/metric"
	"github.com/Bz-Lxt/sagabook/quota"
	"github.com/Bz-Lxt/sagabook/store"
	"github.com/Bz-Lxt/sagabook/wal"
)

// Coordinator 是补偿事务的编排器：登记 saga、推进正向步骤、按逆序补偿、
// 重启后从检查点恢复。写路径串行化，读路径直查 SQLite。
type Coordinator struct {
	mu      sync.Mutex
	cfg     config.Config
	db      *store.DB
	wal     *wal.Journal
	clock   clock.Clock
	quota   *quota.Counter
	metric  *metric.Counters
	gauge   *metric.Gauge
	events  *event.Bus
	ledger  *ledger.Ledger
	actions *action.Registry
	builtin *action.Builtin
}

// Open 打开或创建一个编排器：建库、开日志、注册内置动作、恢复 WAL。
func Open(cfg config.Config) (*Coordinator, error) {
	cfg, err := config.Normalize(cfg)
	if err != nil {
		return nil, err
	}
	clk := clock.Beijing{}
	db, err := store.Open(config.SQLitePath(cfg.Dir), clk)
	if err != nil {
		return nil, err
	}
	j, err := wal.Open(config.WALPath(cfg.Dir))
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	reg := action.NewRegistry()
	built := action.NewBuiltin()
	built.Register(reg)
	c := &Coordinator{
		cfg:     cfg,
		db:      db,
		wal:     j,
		clock:   clk,
		quota:   quota.New(cfg.Quota),
		metric:  metric.New(),
		gauge:   metric.NewGauge(),
		events:  event.New(128),
		ledger:  ledger.New(),
		actions: reg,
		builtin: built,
	}
	if err := c.Recover(context.Background()); err != nil {
		_ = c.Close()
		return nil, err
	}
	_ = db.SetMeta(context.Background(), store.MetaKeyOpenedAt, clock.Format(clk.Now()))
	c.metric.Add("open", 1)
	return c, nil
}

// Close 释放日志与库句柄。
func (c *Coordinator) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.wal != nil {
		_ = c.wal.Close()
	}
	if c.db != nil {
		return c.db.Close()
	}
	return nil
}

// DB 返回底层 store，便于上层做自定义查询。
func (c *Coordinator) DB() *store.DB { return c.db }

// WAL 返回底层预写日志。
func (c *Coordinator) WAL() *wal.Journal { return c.wal }

// Registry 返回动作注册表，调用方可登记自定义动作。
func (c *Coordinator) Registry() *action.Registry { return c.actions }

// Config 返回当前配置。
func (c *Coordinator) Config() config.Config { return c.cfg }

// Clock 返回时钟，便于测试注入确认。
func (c *Coordinator) Clock() clock.Clock { return c.clock }

// SetClock 替换时钟源；仅用于测试，必须在没有并发调用时使用。
func (c *Coordinator) SetClock(clk clock.Clock) {
	if clk == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.clock = clk
}

// dataDir 返回数据目录绝对路径（仅用于日志输出）。
func (c *Coordinator) dataDir() string { return filepath.Clean(c.cfg.Dir) }
