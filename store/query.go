package store

import "context"

// CountAll 返回 saga 总数。
func (db *DB) CountAll(ctx context.Context) (int, error) {
	return db.CountSagas(ctx)
}

// CountByStatus 按状态分组统计 saga 数。
func (db *DB) CountByStatus(ctx context.Context) (map[string]int, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT status, COUNT(1) FROM sagas GROUP BY status`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			return nil, err
		}
		out[status] = n
	}
	return out, rows.Err()
}

// ListByStatus 按状态列出 saga 摘要。
func (db *DB) ListByStatus(ctx context.Context, status string) ([]string, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT id FROM sagas WHERE status=? ORDER BY updated`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// ListTerminal 列出所有终态 saga 的 id。
func (db *DB) ListTerminal(ctx context.Context) ([]string, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT id FROM sagas WHERE status IN ('done','aborted','failed') ORDER BY updated`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// EarliestCreated 返回最早的创建时间串；无 saga 返回空。
func (db *DB) EarliestCreated(ctx context.Context) (string, error) {
	var created string
	err := db.sql.QueryRowContext(ctx, `SELECT MIN(created) FROM sagas`).Scan(&created)
	return created, err
}

// LatestUpdated 返回最近的更新时间串；无 saga 返回空。
func (db *DB) LatestUpdated(ctx context.Context) (string, error) {
	var updated string
	err := db.sql.QueryRowContext(ctx, `SELECT MAX(updated) FROM sagas`).Scan(&updated)
	return updated, err
}

// Vacuum 对库做一次 VACUUM，回收空间。
func (db *DB) Vacuum(ctx context.Context) error {
	_, err := db.sql.ExecContext(ctx, `VACUUM`)
	return err
}

// Stats 返回库的行数摘要，供运维页使用。
func (db *DB) Stats(ctx context.Context) (map[string]int, error) {
	out := map[string]int{}
	if n, err := db.CountSagas(ctx); err == nil {
		out["sagas"] = n
	}
	if byStatus, err := db.CountByStatus(ctx); err == nil {
		for k, v := range byStatus {
			out["status_"+k] = v
		}
	}
	var steps int
	_ = db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM steps`).Scan(&steps)
	out["steps"] = steps
	var hist int
	_ = db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM history`).Scan(&hist)
	out["history"] = hist
	return out, nil
}
