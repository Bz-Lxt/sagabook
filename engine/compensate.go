package engine

import (
	"context"

	"github.com/Bz-Lxt/sagabook/clock"
	"github.com/Bz-Lxt/sagabook/event"
	"github.com/Bz-Lxt/sagabook/ledger"
	"github.com/Bz-Lxt/sagabook/types"
)

// Compensate 按逆序执行补偿：从最后完成的正向步骤回退到第一步，
// 对每一步执行补偿动作。全部补偿成功则标记 aborted；任一补偿失败则标记 failed。
// 已补偿的步骤不会再次执行；已到终态则拒绝（ErrCompleted）。
func (c *Coordinator) Compensate(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	snap, err := c.db.GetSaga(ctx, id)
	if err != nil {
		return err
	}
	if types.Terminal(snap.Status) {
		return types.ErrCompleted
	}
	if snap.Status == types.StatusRunning && !hasFailedStep(snap) {
		return types.ErrNoComp
	}
	return c.compensateAll(ctx, &snap)
}

// compensateAll 是补偿主循环，被 Compensate 与 Recover 共享。
// 从 cursor-1 向下遍历，跳过未完成正向或已补偿的步骤。
func (c *Coordinator) compensateAll(ctx context.Context, snap *types.Snapshot) error {
	snap.Status = types.StatusCompensating
	snap.Updated = clock.Format(c.clock.Now())
	if err := c.persist(ctx, "compensate", *snap, "start"); err != nil {
		return err
	}

	start := snap.Cursor - 1
	if start < 0 {
		start = -1
	}
	failed := false
	for i := start; i >= 0; i-- {
		st := snap.Steps[i]
		if !st.ForwardDone() {
			continue
		}
		if st.CompDone() {
			continue
		}
		st.Started = clock.Format(c.clock.Now())
		out, runErr := c.runCompensate(ctx, st)
		st.Finished = clock.Format(c.clock.Now())
		if runErr != nil {
			st.Comp = types.CompFailed
			st.Err = runErr.Error()
			snap.Steps[i] = st
			snap.LastError = runErr.Error()
			snap.Status = types.StatusFailed
			snap.Updated = st.Finished
			_ = c.persist(ctx, "comp_failed", *snap, runErr.Error())
			c.events.Publish(event.Event{Kind: event.KindCompFailed, ID: snap.ID, Step: i, Stamp: snap.Updated})
			c.metric.Add("comp_failed", 1)
			failed = true
			break
		}
		st.Comp = types.CompDone
		if len(out) > 0 {
			st.Result = out
		}
		snap.Steps[i] = st
		snap.Updated = st.Finished
		_ = c.persist(ctx, "compensate", *snap, "")
		c.metric.Add("compensated", 1)
	}

	if !failed {
		snap.Status = types.StatusAborted
		snap.Updated = clock.Format(c.clock.Now())
		if err := c.persist(ctx, "abort", *snap, "rollback done"); err != nil {
			return err
		}
		c.events.Publish(event.Event{Kind: event.KindAbort, ID: snap.ID, Stamp: snap.Updated})
		c.metric.Add("aborted", 1)
		c.gauge.Dec()
	}
	return nil
}

// hasFailedStep 报告快照里是否存在正向失败的步骤。
func hasFailedStep(snap types.Snapshot) bool {
	for _, st := range snap.Steps {
		if st.ForwardFailed() {
			return true
		}
	}
	return false
}

// entryOf 把一次转换组装成账本记录。
func entryOf(op string, snap types.Snapshot, note string) ledger.Entry {
	return ledger.Entry{
		Kind:    op,
		SagaID:  snap.ID,
		StepIdx:  snap.Cursor,
		Note:    note,
		Stamp:   snap.Updated,
	}
}

// ledgerEntryOf 与 entryOf 等价，保留独立名字便于阅读区分。
func ledgerEntryOf(op string, snap types.Snapshot, note string) ledger.Entry {
	return entryOf(op, snap, note)
}
