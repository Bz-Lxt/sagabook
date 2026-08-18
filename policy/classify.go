package policy

import (
	"errors"
	"strings"
)

// Class 把一次动作的失败原因归类，决定是否值得重试。
// 瞬时类（transient）允许重试；永久类（permanent）立即放弃。
type Class int

const (
	// ClassUnknown 表示未能识别的错误，保守按瞬时处理。
	ClassUnknown Class = iota
	// ClassTransient 表示瞬时失败（如冲突、忙碌、超时），值得重试。
	ClassTransient
	// ClassPermanent 表示永久失败（如非法输入、未注册、越界），不应重试。
	ClassPermanent
)

// String 返回类别的可读名。
func (c Class) String() string {
	switch c {
	case ClassTransient:
		return "transient"
	case ClassPermanent:
		return "permanent"
	default:
		return "unknown"
	}
}

// Retryable 报告该类别是否允许重试。
func (c Class) Retryable() bool { return c != ClassPermanent }

// Classify 根据错误文本把失败归类。空错误按未知处理。
// 用文本匹配而非类型断言，是因为动作返回的 error 多为 fmt 风格，
// 引擎层不应依赖每个动作的自定义错误类型。
func Classify(err error) Class {
	if err == nil {
		return ClassUnknown
	}
	s := strings.ToLower(err.Error())
	if isPermanent(s) {
		return ClassPermanent
	}
	if isTransient(s) {
		return ClassTransient
	}
	return ClassUnknown
}

// permanentHints 是倾向于“不该再试”的错误文本片段。
var permanentHints = []string{
	"invalid", "missing key", "not found", "unknown action",
	"not registered", "no steps", "zero factor", "below threshold",
	"capacity reached", "bad input", "length mismatch", "bad magic",
	"odd hex", "addr must", "dir invalid",
}

// transientHints 是倾向于“可以再试”的错误文本片段。
var transientHints = []string{
	"timeout", "timed out", "deadline", "busy", "conflict",
	"again", "unavailable", "temporary", "retry",
}

func isPermanent(s string) bool {
	for _, h := range permanentHints {
		if strings.Contains(s, h) {
			return true
		}
	}
	return false
}

func isTransient(s string) bool {
	for _, h := range transientHints {
		if strings.Contains(s, h) {
			return true
		}
	}
	return false
}

// Verdict 是一次重试判定的结果，附带原因与等待时间。
type Verdict struct {
	Class   Class
	Tries   int
	WaitSec int
	GiveUp  bool
	Reason  string
}

// DecideVerbose 在已尝试 tries 次后给出带原因的决策。
// limit 控制最大尝试次数；tries<=0 按 1 处理。
func DecideVerbose(err error, tries, limit int) Verdict {
	if err == nil {
		return Verdict{Class: ClassUnknown, Tries: tries, Reason: "ok"}
	}
	c := Classify(err)
	mx := MaxAttempts(limit)
	if tries < 1 {
		tries = 1
	}
	if !c.Retryable() {
		return Verdict{Class: c, Tries: tries, GiveUp: true, Reason: "permanent"}
	}
	if tries >= mx {
		return Verdict{Class: c, Tries: tries, GiveUp: true, Reason: "exhausted"}
	}
	return Verdict{Class: c, Tries: tries, WaitSec: BackoffSeconds(tries), GiveUp: false, Reason: "retry"}
}

// BackoffTable 返回前 n 次重试的退避序列（秒）。
// n<=0 返回 nil；超出 64 秒上限后保持 64。
func BackoffTable(n int) []int {
	if n <= 0 {
		return nil
	}
	out := make([]int, n)
	for i := 0; i < n; i++ {
		out[i] = BackoffSeconds(i + 1)
	}
	return out
}

// Budget 是一个累计的重试预算跟踪器：记录已用等待秒数与剩余秒数。
type Budget struct {
	Limit int
	Used  int
}

// NewBudget 构造一个上限为 limit 的预算。
// limit<0 视为无界；limit==0 为零预算（任何正数等待都不可花）。
func NewBudget(limit int) *Budget {
	if limit < 0 {
		return &Budget{Limit: -1}
	}
	return &Budget{Limit: limit}
}

// Spend 报告是否还能再花 sec 秒；能则扣减并返回 true。
func (b *Budget) Spend(sec int) bool {
	if sec <= 0 {
		return true
	}
	if b.Limit < 0 {
		b.Used += sec
		return true
	}
	if b.Used+sec > b.Limit {
		return false
	}
	b.Used += sec
	return true
}

// Remaining 返回剩余预算；无界返回 -1。
func (b *Budget) Remaining() int {
	if b.Limit < 0 {
		return -1
	}
	r := b.Limit - b.Used
	if r < 0 {
		return 0
	}
	return r
}

// Reset 把已用预算清零。
func (b *Budget) Reset() { b.Used = 0 }

// Schedule 描述一次重试调度计划。
type Schedule struct {
	Tries    int
	Delays   []int
	TotalSec int
}

// Plan 返回在 limit 次尝试上限与预算约束下的重试调度。
// 永久类错误或预算耗尽会提前截断。
func Plan(err error, limit, budgetSec int) (Schedule, error) {
	if err == nil {
		return Schedule{}, nil
	}
	if Classify(err) == ClassPermanent {
		return Schedule{}, errors.New("permanent failure")
	}
	mx := MaxAttempts(limit)
	delays := make([]int, 0, mx)
	total := 0
	bud := NewBudget(budgetSec)
	for i := 1; i <= mx; i++ {
		w := BackoffSeconds(i)
		if !bud.Spend(w) {
			break
		}
		delays = append(delays, w)
		total += w
	}
	if len(delays) == 0 {
		return Schedule{}, errors.New("no retry budget")
	}
	return Schedule{Tries: len(delays), Delays: delays, TotalSec: total}, nil
}
