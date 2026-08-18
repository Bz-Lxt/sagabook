package engine

import (
	"context"
	"encoding/json"

	"github.com/Bz-Lxt/sagabook/clock"
	"github.com/Bz-Lxt/sagabook/event"
	"github.com/Bz-Lxt/sagabook/idgen"
	"github.com/Bz-Lxt/sagabook/policy"
	"github.com/Bz-Lxt/sagabook/types"
	"github.com/Bz-Lxt/sagabook/wal"
)

// Begin 登记一条多步事务：校验定义、分配 id、初始化快照并落盘。
// ctx 已取消时立即返回 ErrCanceled，且不留半提交记录。
func (c *Coordinator) Begin(ctx context.Context, spec types.Spec) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", types.ErrCanceled
	}
	if err := spec.Validate(); err != nil {
		return "", err
	}
	if err := policy.ApproveSteps(len(spec.Steps), c.cfg.MaxSteps); err != nil {
		return "", err
	}
	if !c.quota.Acquire() {
		return "", types.ErrExhausted
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	id := idgen.Next("saga", c.clock)
	now := clock.Format(c.clock.Now())
	snap := newSnapshot(spec, id, now)
	if err := c.persist(ctx, "begin", snap, ""); err != nil {
		c.quota.Release()
		return "", err
	}
	c.metric.Add("begin", 1)
	c.gauge.Inc()
	c.events.Publish(event.Event{Kind: event.KindBegin, ID: id, Stamp: now})
	return id, nil
}

// newSnapshot 从定义构造初始快照：状态 running、所有步骤 pending、游标 0。
func newSnapshot(spec types.Spec, id, now string) types.Snapshot {
	steps := make([]types.StepState, len(spec.Steps))
	for i, st := range spec.Steps {
		steps[i] = types.StepState{
			Idx:        i,
			Name:       st.Name,
			Action:     st.Action,
			CompAction: st.CompAction,
			ForwardIn:  cloneRaw(st.ForwardIn),
			CompIn:     cloneRaw(st.CompIn),
			Forward:    types.StepPending,
			Comp:       types.CompPending,
		}
	}
	return types.Snapshot{
		ID:         id,
		Title:      spec.Title,
		Status:     types.StatusRunning,
		Steps:      steps,
		Cursor:     0,
		CompCursor: -1,
		Created:    now,
		Updated:    now,
	}
}

// cloneRaw 返回 json.RawMessage 的深拷贝；空则返回 nil。
func cloneRaw(in json.RawMessage) json.RawMessage {
	if len(in) == 0 {
		return nil
	}
	out := make([]byte, len(in))
	copy(out, in)
	return out
}

// persist 把一次转换写入 WAL（预写）与 SQLite（提交），并刷新内存账本与事件。
// 顺序保证：WAL 先落盘，再 upsert 库；崩溃后 Recover 用 WAL 补齐库。
func (c *Coordinator) persist(ctx context.Context, op string, snap types.Snapshot, note string) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	body, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	if err := c.wal.Append(wal.NewRecord(op, body, snap.Updated)); err != nil {
		return err
	}
	if err := c.db.PutSaga(ctx, snap); err != nil {
		return err
	}
	if _, err := c.db.AppendHistory(ctx, entryOf(op, snap, note)); err != nil {
		return err
	}
	c.ledger.Record(ledgerEntryOf(op, snap, note))
	c.events.Publish(event.Event{Kind: op, ID: snap.ID, Note: note, Stamp: snap.Updated})
	return nil
}
