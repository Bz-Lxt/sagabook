package engine

import (
	"context"

	"github.com/Bz-Lxt/sagabook/ledger"
	"github.com/Bz-Lxt/sagabook/types"
)

// Get 返回指定 saga 的完整快照（每步状态与产物摘要）。
func (c *Coordinator) Get(ctx context.Context, id string) (types.Snapshot, error) {
	return c.db.GetSaga(ctx, id)
}

// List 返回全部 saga 的摘要（按创建时间升序）。
func (c *Coordinator) List(ctx context.Context) ([]types.Summary, error) {
	return c.db.ListSagas(ctx)
}

// Recent 返回最近更新的 limit 个 saga 摘要。
func (c *Coordinator) Recent(ctx context.Context, limit int) ([]types.Summary, error) {
	return c.db.ListRecent(ctx, limit)
}

// History 返回某 saga 的历史记录（按时间升序）。
func (c *Coordinator) History(ctx context.Context, id string) ([]ledger.Entry, error) {
	return c.db.ListHistory(ctx, id)
}

// RecentHistory 返回最近的全局历史记录。
func (c *Coordinator) RecentHistory(ctx context.Context, limit int) ([]ledger.Entry, error) {
	return c.db.RecentHistory(ctx, limit)
}

// RecentFailures 返回最近的失败相关历史。
func (c *Coordinator) RecentFailures(ctx context.Context, limit int) ([]ledger.Entry, error) {
	return c.db.RecentFailures(ctx, limit)
}

// Summary 返回某 saga 的单行摘要。
func (c *Coordinator) Summary(ctx context.Context, id string) (types.Summary, error) {
	snap, err := c.db.GetSaga(ctx, id)
	if err != nil {
		return types.Summary{}, err
	}
	return snap.Summary(), nil
}

// Exists 报告 saga 是否存在。
func (c *Coordinator) Exists(ctx context.Context, id string) (bool, error) {
	return c.db.SagaExists(ctx, id)
}

// Count 返回 saga 总数。
func (c *Coordinator) Count(ctx context.Context) (int, error) {
	return c.db.CountSagas(ctx)
}

// Statuses 返回按状态分组的 saga 计数。
func (c *Coordinator) Statuses(ctx context.Context) (map[string]int, error) {
	return c.db.CountByStatus(ctx)
}

// Delete 删除一个 saga 及其步骤与历史。仅用于运维清理。
func (c *Coordinator) Delete(ctx context.Context, id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.db.DeleteSaga(ctx, id); err != nil {
		return err
	}
	c.gauge.Dec()
	return nil
}

// ListTerminal 列出所有终态 saga 的 id。
func (c *Coordinator) ListTerminal(ctx context.Context) ([]string, error) {
	return c.db.ListTerminal(ctx)
}
