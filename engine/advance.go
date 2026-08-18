package engine

import (
	"context"
	"encoding/json"

	"github.com/Bz-Lxt/sagabook/action"
	"github.com/Bz-Lxt/sagabook/clock"
	"github.com/Bz-Lxt/sagabook/event"
	"github.com/Bz-Lxt/sagabook/types"
)

// Advance 推进 saga 的下一个正向步骤。成功推进游标，全部完成则标记 done；
// 步骤失败则标记 compensating，等待 Compensate 调用。
// ctx 已取消时立即返回 ErrCanceled 且不落盘。
func (c *Coordinator) Advance(ctx context.Context, id string) error {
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
	if snap.Status == types.StatusCompensating {
		return types.ErrConflict
	}
	if snap.Cursor >= len(snap.Steps) {
		snap.Status = types.StatusDone
		snap.Updated = clock.Format(c.clock.Now())
		if err := c.persist(ctx, "complete", snap, ""); err != nil {
			return err
		}
		c.metric.Add("completed", 1)
		return types.ErrCompleted
	}

	idx := snap.Cursor
	st := snap.Steps[idx]
	st.Attempts++
	st.Started = clock.Format(c.clock.Now())

	out, runErr := c.runForward(ctx, st)
	st.Finished = clock.Format(c.clock.Now())
	if runErr != nil {
		st.Forward = types.StepFailed
		st.Err = runErr.Error()
		snap.Steps[idx] = st
		snap.LastError = runErr.Error()
		snap.Status = types.StatusCompensating
		snap.Updated = snap.Steps[idx].Finished
		if err := c.persist(ctx, "advance", snap, runErr.Error()); err != nil {
			return err
		}
		c.events.Publish(event.Event{Kind: event.KindStepFailed, ID: id, Step: idx, Stamp: snap.Updated})
		c.metric.Add("step_failed", 1)
		return runErr
	}

	st.Forward = types.StepDone
	st.Result = out
	st.Err = ""
	snap.Steps[idx] = st
	snap.Cursor++
	snap.Updated = snap.Steps[idx].Finished
	if snap.Cursor >= len(snap.Steps) {
		snap.Status = types.StatusDone
		if err := c.persist(ctx, "complete", snap, ""); err != nil {
			return err
		}
		c.metric.Add("completed", 1)
		c.events.Publish(event.Event{Kind: event.KindComplete, ID: id, Stamp: snap.Updated})
	} else {
		snap.Status = types.StatusRunning
		if err := c.persist(ctx, "advance", snap, ""); err != nil {
			return err
		}
		c.metric.Add("advanced", 1)
	}
	return nil
}

// runForward 执行某步的正向动作，返回产物与错误。动作不存在视为失败。
func (c *Coordinator) runForward(ctx context.Context, st types.StepState) (json.RawMessage, error) {
	a, err := action.Resolve(c.actions, st.Action)
	if err != nil {
		return nil, err
	}
	return action.SafeExecute(ctx, a, st.ForwardIn)
}

// runCompensate 执行某步的补偿动作，返回产物与错误。无补偿动作则跳过（视为成功）。
func (c *Coordinator) runCompensate(ctx context.Context, st types.StepState) (json.RawMessage, error) {
	if st.CompAction == "" {
		return nil, nil
	}
	a, err := action.Resolve(c.actions, st.CompAction)
	if err != nil {
		return nil, err
	}
	return action.SafeExecute(ctx, a, st.CompIn)
}
