package store

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/Bz-Lxt/sagabook/types"
)

// PutSaga 把一个快照整体 upsert 到库：写入/更新 saga 行并替换全部步骤行。
func (db *DB) PutSaga(ctx context.Context, snap types.Snapshot) error {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `INSERT INTO sagas(
	id,title,status,step_count,cursor,comp_cursor,created,updated,last_error)
	VALUES(?,?,?,?,?,?,?,?,?)
	ON CONFLICT(id) DO UPDATE SET
		title=excluded.title, status=excluded.status, step_count=excluded.step_count,
		cursor=excluded.cursor, comp_cursor=excluded.comp_cursor,
		updated=excluded.updated, last_error=excluded.last_error`,
		snap.ID, snap.Title, snap.Status, len(snap.Steps), snap.Cursor, snap.CompCursor,
		snap.Created, snap.Updated, snap.LastError); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM steps WHERE saga_id=?`, snap.ID); err != nil {
		return err
	}
	for _, st := range snap.Steps {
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
		if _, err := tx.ExecContext(ctx, `INSERT INTO steps(
		saga_id,idx,name,action,comp_action,forward_in,comp_in,forward,comp,attempts,result,err,started,finished)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			snap.ID, st.Idx, st.Name, st.Action, st.CompAction, forwardIn, compIn,
			st.Forward, st.Comp, st.Attempts,
			result, st.Err, st.Started, st.Finished); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// GetSaga 读取一个 saga 的完整快照（含每步状态）；不存在返回 ErrNotFound。
func (db *DB) GetSaga(ctx context.Context, id string) (types.Snapshot, error) {
	var (
		snap       types.Snapshot
		stepCount  int
		lastError  string
	)
	row := db.sql.QueryRowContext(ctx, `SELECT id,title,status,step_count,cursor,comp_cursor,created,updated,last_error
		FROM sagas WHERE id=?`, id)
	if err := row.Scan(&snap.ID, &snap.Title, &snap.Status, &stepCount, &snap.Cursor,
		&snap.CompCursor, &snap.Created, &snap.Updated, &lastError); err != nil {
		if err == sql.ErrNoRows {
			return snap, types.ErrNotFound
		}
		return snap, err
	}
	snap.LastError = lastError
	steps, err := db.listSteps(ctx, id)
	if err != nil {
		return snap, err
	}
	snap.Steps = steps
	return snap, nil
}

// DeleteSaga 删除一个 saga 及其全部步骤与历史。
func (db *DB) DeleteSaga(ctx context.Context, id string) error {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM steps WHERE saga_id=?`, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM history WHERE saga_id=?`, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sagas WHERE id=?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// UpdateSagaStatus 只更新状态与游标字段，用于轻量状态机迁移。
func (db *DB) UpdateSagaStatus(ctx context.Context, id, status string, cursor, compCursor int, updated, lastError string) error {
	_, err := db.sql.ExecContext(ctx, `UPDATE sagas SET status=?, cursor=?, comp_cursor=?, updated=?, last_error=? WHERE id=?`,
		status, cursor, compCursor, updated, lastError, id)
	return err
}

// ListSagas 按创建时间升序列出全部 saga 的摘要。
func (db *DB) ListSagas(ctx context.Context) ([]types.Summary, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT id,title,status,step_count,updated,last_error FROM sagas ORDER BY created`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSummaries(rows)
}

// ListRecent 按更新时间降序列出最近 limit 个 saga 摘要。
func (db *DB) ListRecent(ctx context.Context, limit int) ([]types.Summary, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT id,title,status,step_count,updated,last_error
		FROM sagas ORDER BY updated DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSummaries(rows)
}

// CountSagas 返回 saga 总数。
func (db *DB) CountSagas(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM sagas`).Scan(&n)
	return n, err
}

// SagaExists 报告指定 id 是否存在。
func (db *DB) SagaExists(ctx context.Context, id string) (bool, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM sagas WHERE id=?`, id).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// scanSummaries 把行集扫描成 Summary 切片。
func scanSummaries(rows *sql.Rows) ([]types.Summary, error) {
	out := make([]types.Summary, 0)
	for rows.Next() {
		var s types.Summary
		var lastError string
		if err := rows.Scan(&s.ID, &s.Title, &s.Status, &s.Total, &s.Updated, &lastError); err != nil {
			return nil, err
		}
		s.LastError = lastError
		out = append(out, s)
	}
	return out, rows.Err()
}

// SnapshotBody 把快照序列化为 WAL 载荷。
func SnapshotBody(snap types.Snapshot) (json.RawMessage, error) {
	b, err := json.Marshal(snap)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(b), nil
}

// ParseSnapshot 把 WAL 载荷反序列化为快照。
func ParseSnapshot(body json.RawMessage) (types.Snapshot, error) {
	var snap types.Snapshot
	if len(body) == 0 {
		return snap, nil
	}
	if err := json.Unmarshal(body, &snap); err != nil {
		return snap, err
	}
	return snap, nil
}
