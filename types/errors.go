package types

import (
	"context"
	"errors"
)

// 领域内统一的哨兵错误。HTTP 层据此映射状态码，调用方据此识别取消。
var (
	ErrNotFound  = errors.New("not found")
	ErrInvalid   = errors.New("invalid")
	ErrConflict  = errors.New("conflict")
	ErrCanceled  = errors.New("canceled")
	ErrCompleted = errors.New("completed")
	ErrNoSteps   = errors.New("no steps")
	ErrExhausted = errors.New("exhausted")
	ErrNoComp    = errors.New("no compensation")
)

// IsCanceled 判断错误是否由上下文取消引起。调用方在写路径上拿到这类错误时，
// 可以确信没有留下半提交记录。
func IsCanceled(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrCanceled) {
		return true
	}
	return errors.Is(err, context.Canceled)
}

// IsNotFound 判断是否为“查不到 saga”类错误。
func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }

// IsConflict 判断是否为状态机冲突（例如对已完成的 saga 再推进）。
func IsConflict(err error) bool { return errors.Is(err, ErrConflict) }

// IsCompleted 判断是否因 saga 已到终态而拒绝继续。
func IsCompleted(err error) bool { return errors.Is(err, ErrCompleted) }

// Wrap 将一个领域错误包上一层原因，方便跨包传递时保留调用栈语义。
func Wrap(err error, cause error) error {
	if err == nil || cause == nil {
		return err
	}
	return wrappedError{err: err, cause: cause}
}

type wrappedError struct {
	err   error
	cause error
}

func (w wrappedError) Error() string {
	if w.cause == nil {
		return w.err.Error()
	}
	return w.err.Error() + ": " + w.cause.Error()
}

func (w wrappedError) Unwrap() error {
	if w.cause != nil {
		return w.cause
	}
	return w.err
}

func (w wrappedError) Is(target error) bool { return errors.Is(w.err, target) }
