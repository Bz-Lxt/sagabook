package store

import (
	"context"

	"github.com/Bz-Lxt/sagabook/ledger"
)

// AppendHistory 写入一条历史记录，返回自增序号。
func (db *DB) AppendHistory(ctx context.Context, e ledger.Entry) (int64, error) {
	res, err := db.sql.ExecContext(ctx, `INSERT INTO history(saga_id,kind,step_idx,note,stamp) VALUES(?,?,?,?,?)`,
		e.SagaID, e.Kind, e.StepIdx, e.Note, e.Stamp)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ListHistory 按时间升序读取某 saga 的全部历史。
func (db *DB) ListHistory(ctx context.Context, sagaID string) ([]ledger.Entry, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT seq,saga_id,kind,step_idx,note,stamp FROM history WHERE saga_id=? ORDER BY seq`, sagaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ledger.Entry, 0)
	for rows.Next() {
		var e ledger.Entry
		var seq int64
		if err := rows.Scan(&seq, &e.SagaID, &e.Kind, &e.StepIdx, &e.Note, &e.Stamp); err != nil {
			return nil, err
		}
		e.ID = uintToString64(seq)
		out = append(out, e)
	}
	return out, rows.Err()
}

// RecentHistory 按时间倒序读取最近 limit 条历史。
func (db *DB) RecentHistory(ctx context.Context, limit int) ([]ledger.Entry, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT seq,saga_id,kind,step_idx,note,stamp FROM history ORDER BY seq DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ledger.Entry, 0)
	for rows.Next() {
		var e ledger.Entry
		var seq int64
		if err := rows.Scan(&seq, &e.SagaID, &e.Kind, &e.StepIdx, &e.Note, &e.Stamp); err != nil {
			return nil, err
		}
		e.ID = uintToString64(seq)
		out = append(out, e)
	}
	return out, rows.Err()
}

// RecentFailures 读取最近 limit 条失败相关历史（step_failed / comp_failed）。
func (db *DB) RecentFailures(ctx context.Context, limit int) ([]ledger.Entry, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT seq,saga_id,kind,step_idx,note,stamp FROM history
		WHERE kind IN ('step_failed','comp_failed') ORDER BY seq DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ledger.Entry, 0)
	for rows.Next() {
		var e ledger.Entry
		var seq int64
		if err := rows.Scan(&seq, &e.SagaID, &e.Kind, &e.StepIdx, &e.Note, &e.Stamp); err != nil {
			return nil, err
		}
		e.ID = uintToString64(seq)
		out = append(out, e)
	}
	return out, rows.Err()
}

// ClearHistory 清空历史表。
func (db *DB) ClearHistory(ctx context.Context) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM history`)
	return err
}

// CountHistory 返回历史记录总数。
func (db *DB) CountHistory(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM history`).Scan(&n)
	return n, err
}

// uintToString64 把 int64 序号转成十进制串。
func uintToString64(n int64) string {
	if n == 0 {
		return "0"
	}
	if n < 0 {
		return "0"
	}
	buf := [20]byte{}
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
