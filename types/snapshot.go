package types

import "encoding/json"

// StepState 记录某一步在运行期的状态与产物摘要。
// 为支持重启后继续推进或补偿，把动作名与输入载荷一并持久化在状态里，
// 使快照对执行引擎自包含。
type StepState struct {
	Idx        int             `json:"idx"`
	Name       string          `json:"name"`
	Action     string          `json:"action"`
	CompAction string          `json:"comp_action,omitempty"`
	ForwardIn  json.RawMessage `json:"forward_in,omitempty"`
	CompIn     json.RawMessage `json:"comp_in,omitempty"`
	Forward    string          `json:"forward"`
	Comp       string          `json:"comp"`
	Attempts   int             `json:"attempts"`
	Result     json.RawMessage `json:"result,omitempty"`
	Err        string          `json:"err,omitempty"`
	Started    string          `json:"started,omitempty"`
	Finished   string          `json:"finished,omitempty"`
}

// ForwardDone 标记该步正向动作已完成。
func (st StepState) ForwardDone() bool { return st.Forward == StepDone }

// ForwardFailed 标记该步正向动作失败。
func (st StepState) ForwardFailed() bool { return st.Forward == StepFailed }

// CompDone 标记该步补偿已完成。
func (st StepState) CompDone() bool { return st.Comp == CompDone }

// Clone 返回深拷贝。
func (st StepState) Clone() StepState {
	out := st
	if len(st.Result) > 0 {
		out.Result = append([]byte(nil), st.Result...)
	}
	if len(st.ForwardIn) > 0 {
		out.ForwardIn = append([]byte(nil), st.ForwardIn...)
	}
	if len(st.CompIn) > 0 {
		out.CompIn = append([]byte(nil), st.CompIn...)
	}
	return out
}

// Snapshot 是一个 saga 在某一时刻的完整可观测状态。
type Snapshot struct {
	ID         string      `json:"id"`
	Title      string      `json:"title"`
	Status     string      `json:"status"`
	Steps      []StepState `json:"steps"`
	Cursor     int         `json:"cursor"`
	CompCursor int         `json:"comp_cursor"`
	Created    string      `json:"created"`
	Updated    string      `json:"updated"`
	LastError  string      `json:"last_error,omitempty"`
}

// ForwardDone 统计正向已完成的步骤数。
func (s Snapshot) ForwardDone() int {
	n := 0
	for _, st := range s.Steps {
		if st.ForwardDone() {
			n++
		}
	}
	return n
}

// CompDone 统计补偿已完成的步骤数。
func (s Snapshot) CompDone() int {
	n := 0
	for _, st := range s.Steps {
		if st.CompDone() {
			n++
		}
	}
	return n
}

// CurrentStep 返回游标指向的正向步骤；游标越界返回 false。
func (s Snapshot) CurrentStep() (StepState, bool) {
	if s.Cursor < 0 || s.Cursor >= len(s.Steps) {
		return StepState{}, false
	}
	return s.Steps[s.Cursor], true
}

// AllDone 表示所有正向步骤都已完成。
func (s Snapshot) AllDone() bool { return s.ForwardDone() == len(s.Steps) }

// Clone 返回深拷贝，包括步骤切片与每步的产物载荷。
func (s Snapshot) Clone() Snapshot {
	out := s
	if len(s.Steps) > 0 {
		out.Steps = make([]StepState, len(s.Steps))
		for i, st := range s.Steps {
			out.Steps[i] = st.Clone()
		}
	}
	return out
}

// Summary 把快照压缩成一行可读摘要，供列表与运维页使用。
func (s Snapshot) Summary() Summary {
	return Summary{
		ID:          s.ID,
		Title:       s.Title,
		Status:      s.Status,
		Total:       len(s.Steps),
		ForwardDone: s.ForwardDone(),
		CompDone:    s.CompDone(),
		LastError:   s.LastError,
		Updated:     s.Updated,
	}
}

// FindStep 按名字查找步骤状态；不存在返回 false。
func (s Snapshot) FindStep(name string) (StepState, bool) {
	for _, st := range s.Steps {
		if st.Name == name {
			return st, true
		}
	}
	return StepState{}, false
}
