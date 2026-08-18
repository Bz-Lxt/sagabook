package config

import "path/filepath"

// SQLitePath 返回数据目录下 SQLite 库文件路径。
func SQLitePath(dir string) string { return filepath.Join(dir, "sagabook.sqlite") }

// WALPath 返回数据目录下预写日志文件路径。
func WALPath(dir string) string { return filepath.Join(dir, "journal.wal") }

// BackupDir 返回数据目录下备份子目录。
func BackupDir(dir string) string { return filepath.Join(dir, "backup") }

// SchemaPath 返回数据目录下可选 schema 标记文件路径。
func SchemaPath(dir string) string { return filepath.Join(dir, "schema.stamp") }

// JournalDir 返回预写日志所在目录（与数据目录相同）。
func JournalDir(dir string) string { return dir }

// EnsurePaths 把一组路径的父目录创建出来。
func EnsurePaths(paths []string) []string {
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		out = append(out, filepath.Dir(p))
	}
	return out
}

// DataFile 返回数据目录下名为 name 的文件路径。
func DataFile(dir, name string) string { return filepath.Join(dir, name) }

// ComposePort 是写死的宿主暴露端口，禁止与其它仓共用。
const ComposePort = "18104"
