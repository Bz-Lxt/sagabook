package wal

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Journal 是一个追加写预写日志，支持 fsync 落盘与重启重放。
type Journal struct {
	mu   sync.Mutex
	path string
	file *os.File
	seq  uint64
}

// Open 打开或创建预写日志，并重放已有记录以恢复序号水位。
func Open(path string) (*Journal, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	j := &Journal{path: path, file: f}
	recs, err := ReplayFile(path)
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if n := len(recs); n > 0 {
		j.seq = recs[n-1].Seq
	}
	return j, nil
}

// Path 返回日志文件路径。
func (j *Journal) Path() string { return j.path }

// Seq 返回当前已分配的最大序号。
func (j *Journal) Seq() uint64 {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.seq
}

// NextSeq 分配下一个序号。
func (j *Journal) NextSeq() uint64 {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.seq++
	return j.seq
}

// Append 追加一条记录并 fsync 落盘。记录的 Seq 为零时由日志分配。
func (j *Journal) Append(rec Record) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if rec.Seq == 0 {
		j.seq++
		rec.Seq = j.seq
	} else if rec.Seq > j.seq {
		j.seq = rec.Seq
	}
	frame, err := Encode(rec)
	if err != nil {
		return err
	}
	if _, err := j.file.Write(frame); err != nil {
		return err
	}
	return j.file.Sync()
}

// AppendNoSync 追加一条记录但不 fsync，用于批量提交前的缓冲。
func (j *Journal) AppendNoSync(rec Record) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if rec.Seq == 0 {
		j.seq++
		rec.Seq = j.seq
	} else if rec.Seq > j.seq {
		j.seq = rec.Seq
	}
	frame, err := Encode(rec)
	if err != nil {
		return err
	}
	_, err = j.file.Write(frame)
	return err
}

// Sync 显式把缓冲刷到磁盘。
func (j *Journal) Sync() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.file == nil {
		return nil
	}
	return j.file.Sync()
}

// Close 关闭日志文件。
func (j *Journal) Close() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.file == nil {
		return nil
	}
	err := j.file.Close()
	j.file = nil
	return err
}

// TruncatePrefix 保留 Seq >= keepFrom 的记录，重写整个日志文件。
func (j *Journal) TruncatePrefix(keepFrom uint64) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	recs, err := ReplayFile(j.path)
	if err != nil {
		return err
	}
	keep := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Seq >= keepFrom {
			keep = append(keep, rec)
		}
	}
	tmp := j.path + ".tmp"
	tf, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	for _, rec := range keep {
		frame, err := Encode(rec)
		if err != nil {
			_ = tf.Close()
			return err
		}
		if _, err := tf.Write(frame); err != nil {
			_ = tf.Close()
			return err
		}
	}
	if err := tf.Sync(); err != nil {
		_ = tf.Close()
		return err
	}
	if err := tf.Close(); err != nil {
		return err
	}
	if err := j.file.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, j.path); err != nil {
		return err
	}
	f, err := os.OpenFile(j.path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Seek(0, 2); err != nil {
		return err
	}
	j.file = f
	return nil
}

// Size 返回日志文件当前字节数。
func (j *Journal) Size() (int64, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.file == nil {
		return 0, fmt.Errorf("journal closed")
	}
	info, err := j.file.Stat()
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// Rotate 清空日志（重置为空文件），保留路径与句柄。
func (j *Journal) Rotate() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.file == nil {
		return fmt.Errorf("journal closed")
	}
	if err := j.file.Truncate(0); err != nil {
		return err
	}
	if _, err := j.file.Seek(0, 0); err != nil {
		return err
	}
	j.seq = 0
	return j.file.Sync()
}
