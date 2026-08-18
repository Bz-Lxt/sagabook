package store

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"

	"github.com/Bz-Lxt/sagabook/clock"

	_ "modernc.org/sqlite"
)

// DB 是 SQLite 的薄封装，承担 saga 的持久化与可查询视图。
// 并发安全由 sqlDB.SetMaxOpenConns(1) 在驱动层串行化保证，
// 因此不需要额外的互斥锁。
type DB struct {
	sql   *sql.DB
	clock clock.Clock
	path  string
}

// Open 打开或创建 SQLite 库，建表并设置 pragma。clk 为 nil 时用北京时间。
func Open(path string, clk clock.Clock) (*DB, error) {
	if clk == nil {
		clk = clock.Beijing{}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	if _, err := sqlDB.Exec(schemaSQL); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if _, err := sqlDB.Exec(PragmasSQL); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return &DB{sql: sqlDB, clock: clk, path: path}, nil
}

// Close 关闭库连接。
func (db *DB) Close() error {
	if db == nil || db.sql == nil {
		return nil
	}
	return db.sql.Close()
}

// SQL 暴露底层 *sql.DB，便于上层做自定义查询。
func (db *DB) SQL() *sql.DB { return db.sql }

// Clock 返回库使用的时钟。
func (db *DB) Clock() clock.Clock { return db.clock }

// Path 返回库文件路径。
func (db *DB) Path() string { return db.path }

// Ping 检查连接是否可用。
func (db *DB) Ping(ctx context.Context) error {
	return db.sql.PingContext(ctx)
}

// SetMeta 写入或更新一个 meta 键值对。
func (db *DB) SetMeta(ctx context.Context, key, value string) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO meta(key,value) VALUES(?,?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// Meta 读取一个 meta 键；不存在返回空串与 nil 错误。
func (db *DB) Meta(ctx context.Context, key string) (string, error) {
	var v string
	err := db.sql.QueryRowContext(ctx, `SELECT value FROM meta WHERE key=?`, key).Scan(&v)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return v, err
}

// DeleteMeta 删除一个 meta 键。
func (db *DB) DeleteMeta(ctx context.Context, key string) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM meta WHERE key=?`, key)
	return err
}

// AllMeta 返回全部 meta 键值对。
func (db *DB) AllMeta(ctx context.Context) (map[string]string, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT key, value FROM meta`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

// Exec 执行任意无返回行 SQL，便于上层做维护。
func (db *DB) Exec(ctx context.Context, query string, args ...any) (int64, error) {
	res, err := db.sql.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}
