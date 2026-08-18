package store

const schemaSQL = `
CREATE TABLE IF NOT EXISTS meta(
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sagas(
	id TEXT PRIMARY KEY,
	title TEXT NOT NULL,
	status TEXT NOT NULL,
	step_count INTEGER NOT NULL,
	cursor INTEGER NOT NULL,
	comp_cursor INTEGER NOT NULL,
	created TEXT NOT NULL,
	updated TEXT NOT NULL,
	last_error TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_sagas_status ON sagas(status);
CREATE INDEX IF NOT EXISTS idx_sagas_updated ON sagas(updated);
CREATE TABLE IF NOT EXISTS steps(
	saga_id TEXT NOT NULL,
	idx INTEGER NOT NULL,
	name TEXT NOT NULL,
	action TEXT NOT NULL DEFAULT '',
	comp_action TEXT NOT NULL DEFAULT '',
	forward_in TEXT NOT NULL DEFAULT '',
	comp_in TEXT NOT NULL DEFAULT '',
	forward TEXT NOT NULL,
	comp TEXT NOT NULL,
	attempts INTEGER NOT NULL,
	result TEXT NOT NULL DEFAULT '',
	err TEXT NOT NULL DEFAULT '',
	started TEXT NOT NULL DEFAULT '',
	finished TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (saga_id, idx)
);
CREATE TABLE IF NOT EXISTS history(
	seq INTEGER PRIMARY KEY AUTOINCREMENT,
	saga_id TEXT NOT NULL,
	kind TEXT NOT NULL,
	step_idx INTEGER NOT NULL DEFAULT 0,
	note TEXT NOT NULL DEFAULT '',
	stamp TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_history_saga ON history(saga_id);
CREATE INDEX IF NOT EXISTS idx_history_kind ON history(kind);
`

// PragmasSQL 是建议的 SQLite 持久化 pragma 集合。
const PragmasSQL = `
PRAGMA journal_mode=WAL;
PRAGMA synchronous=NORMAL;
PRAGMA foreign_keys=ON;
PRAGMA busy_timeout=5000;
`

// MetaKey 是已知的 meta 键名。
const (
	MetaKeyCheckpoint = "checkpoint"
	MetaKeyBootSeq    = "boot_seq"
	MetaKeyVersion    = "schema_version"
	MetaKeyOpenedAt   = "opened_at"
)
