package engine

import (
	"context"

	"github.com/Bz-Lxt/sagabook/clock"
	"github.com/Bz-Lxt/sagabook/event"
	"github.com/Bz-Lxt/sagabook/store"
	"github.com/Bz-Lxt/sagabook/types"
	"github.com/Bz-Lxt/sagabook/wal"
)

// Recover 在进程重启后从检查点恢复：重放 WAL 把最后提交可见，并对
// 处于 compensating 状态的 saga 自动回滚。
func (c *Coordinator) Recover(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.replay(); err != nil {
		return err
	}
	if err := c.recoverCompensating(ctx); err != nil {
		return err
	}
	_ = c.db.SetMeta(ctx, store.MetaKeyCheckpoint, clock.Format(c.clock.Now()))
	c.metric.Add("recover", 1)
	c.events.Publish(event.Event{Kind: event.KindRecover, Stamp: clock.Format(c.clock.Now())})
	return nil
}

// replay 重放预写日志，把每条记录的快照 upsert 到库，使最后一次成功提交可见。
func (c *Coordinator) replay() error {
	recs, err := wal.ReplayFile(c.wal.Path())
	if err != nil {
		return err
	}
	ctx := context.Background()
	for _, rec := range recs {
		snap, err := store.ParseSnapshot(rec.Body)
		if err != nil {
			return err
		}
		if err := c.db.PutSaga(ctx, snap); err != nil {
			return err
		}
	}
	return nil
}

// recoverCompensating 找出所有处于 compensating 的 saga，继续它们的补偿回滚。
func (c *Coordinator) recoverCompensating(ctx context.Context) error {
	ids, err := c.db.ListByStatus(ctx, types.StatusCompensating)
	if err != nil {
		return err
	}
	for _, id := range ids {
		snap, err := c.db.GetSaga(ctx, id)
		if err != nil {
			if types.IsNotFound(err) {
				continue
			}
			return err
		}
		if err := c.compensateAll(ctx, &snap); err != nil {
			c.metric.Add("recover_fail", 1)
		}
	}
	return nil
}

// Checkpoint 显式写一个检查点到 meta 表。
func (c *Coordinator) Checkpoint(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.db.SetMeta(ctx, store.MetaKeyCheckpoint, clock.Format(c.clock.Now()))
}

// Compact 裁剪 WAL 中早于 keepFrom 序号的记录，回收日志空间。
func (c *Coordinator) Compact(keepFrom uint64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.wal.TruncatePrefix(keepFrom)
}

// WALRecords 读取当前 WAL 的全部记录，供运维页或校验使用。
func (c *Coordinator) WALRecords() ([]wal.Record, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return wal.ReplayFile(c.wal.Path())
}
