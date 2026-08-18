package store

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/Bz-Lxt/sagabook/types"
)

// listSteps 按 idx 升序读取某 saga 的全部步骤状态。
func (db *DB) listSteps(ctx context.Context, sagaID string) ([]types.StepState, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT idx,name,action,comp_action,forward_in,comp_in,forward,comp,attempts,result,err,started,finished
		FROM steps WHERE saga_id=? ORDER BY idx`, sagaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]types.StepState, 0)
	for rows.Next() {
		var (
			st        types.StepState
			result    string
			forwardIn string
			compIn    string
		)
		if err := rows.Scan(&st.Idx, &st.Name, &st.Action, &st.CompAction, &forwardIn, &compIn,
			&st.Forward, &st.Comp, &st.Attempts,
			&result, &st.Err, &st.Started, &st.Finished); err != nil {
			return nil, err
		}
		if result != "" {
			st.Result = json.RawMessage(result)
		}
		if forwardIn != "" {
			st.ForwardIn = json.RawMessage(forwardIn)
		}
		if compIn != "" {
			st.CompIn = json.RawMessage(compIn)
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// GetStep 读取单个步骤状态；不存在返回 ErrNotFound。
func (db *DB) GetStep(ctx context.Context, sagaID string, idx int) (types.StepState, error) {
	var (
		st        types.StepState
		result    string
		forwardIn string
		compIn    string
	)
	err := db.sql.QueryRowContext(ctx, `SELECT idx,name,action,comp_action,forward_in,comp_in,forward,comp,attempts,result,err,started,finished
		FROM steps WHERE saga_id=? AND idx=?`, sagaID, idx).Scan(
		&st.Idx, &st.Name, &st.Action, &st.CompAction, &forwardIn, &compIn,
		&st.Forward, &st.Comp, &st.Attempts,
		&result, &st.Err, &st.Started, &st.Finished)
	if err == sql.ErrNoRows {
		return st, types.ErrNotFound
	}
	if err != nil {
		return st, err
	}
	if result != "" {
		st.Result = json.RawMessage(result)
	}
	if forwardIn != "" {
		st.ForwardIn = json.RawMessage(forwardIn)
	}
	if compIn != "" {
		st.CompIn = json.RawMessage(compIn)
	}
	return st, nil
}

// PutStep 插入或替换单个步骤行。
func (db *DB) PutStep(ctx context.Context, sagaID string, st types.StepState) error {
	result := ""
	if len(st.Result) > 0 {
		result = string(st.Result)
	}
	forwardIn := ""
	if len(st.ForwardIn) > 0 {
		forwardIn = string(st.ForwardIn)
	}
	compIn := ""
	if len(st.CompIn) > 0 {
		compIn = string(st.CompIn)
	}
	_, err := db.sql.ExecContext(ctx, `INSERT INTO steps(
	saga_id,idx,name,action,comp_action,forward_in,comp_in,forward,comp,attempts,result,err,started,finished)
	VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)
	ON CONFLICT(saga_id,idx) DO UPDATE SET
		name=excluded.name, action=excluded.action, comp_action=excluded.comp_action,
		forward_in=excluded.forward_in, comp_in=excluded.comp_in,
		forward=excluded.forward, comp=excluded.comp,
		attempts=excluded.attempts, result=excluded.result, err=excluded.err,
		started=excluded.started, finished=excluded.finished`,
		sagaID, st.Idx, st.Name, st.Action, st.CompAction, forwardIn, compIn,
		st.Forward, st.Comp, st.Attempts,
		result, st.Err, st.Started, st.Finished)
	return err
}

// UpdateStepForward 更新某步的正向状态与产物。
func (db *DB) UpdateStepForward(ctx context.Context, sagaID string, idx int, status, result, errStr, finished string) error {
	_, err := db.sql.ExecContext(ctx, `UPDATE steps SET forward=?, result=?, err=?, finished=? WHERE saga_id=? AND idx=?`,
		status, result, errStr, finished, sagaID, idx)
	return err
}

// UpdateStepComp 更新某步的补偿状态。
func (db *DB) UpdateStepComp(ctx context.Context, sagaID string, idx int, status, finished string) error {
	_, err := db.sql.ExecContext(ctx, `UPDATE steps SET comp=?, finished=? WHERE saga_id=? AND idx=?`,
		status, finished, sagaID, idx)
	return err
}

// IncrementAttempts 把某步的尝试次数加一，返回新值。
func (db *DB) IncrementAttempts(ctx context.Context, sagaID string, idx int) (int, error) {
	res, err := db.sql.ExecContext(ctx, `UPDATE steps SET attempts=attempts+1 WHERE saga_id=? AND idx=?`, sagaID, idx)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return 0, types.ErrNotFound
	}
	var attempts int
	if err := db.sql.QueryRowContext(ctx, `SELECT attempts FROM steps WHERE saga_id=? AND idx=?`, sagaID, idx).Scan(&attempts); err != nil {
		return 0, err
	}
	return attempts, nil
}

// CountSteps 返回某 saga 的步骤数。
func (db *DB) CountSteps(ctx context.Context, sagaID string) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM steps WHERE saga_id=?`, sagaID).Scan(&n)
	return n, err
}
