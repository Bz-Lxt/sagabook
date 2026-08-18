package types

import "encoding/json"

// StepSpec 描述一个步骤的正向动作与补偿动作。Action / CompAction 是注册表里的动作名，
// ForwardIn / CompIn 是它们的输入载荷（原始 JSON）。
type StepSpec struct {
	Name       string          `json:"name"`
	Action     string          `json:"action"`
	ForwardIn  json.RawMessage `json:"forward_in,omitempty"`
	CompAction string          `json:"comp_action,omitempty"`
	CompIn     json.RawMessage `json:"comp_in,omitempty"`
}

// HasCompensation 表示该步骤登记了补偿动作。
func (s StepSpec) HasCompensation() bool { return s.CompAction != "" }

// Spec 是一次补偿事务的定义：标题加有序步骤列表。
type Spec struct {
	Title string     `json:"title"`
	Steps []StepSpec `json:"steps"`
}

// Validate 检查定义是否自洽：步骤数大于 0，每步名字与正向动作名非空。
func (s Spec) Validate() error {
	if len(s.Steps) == 0 {
		return ErrNoSteps
	}
	seen := make(map[string]struct{}, len(s.Steps))
	for i, st := range s.Steps {
		if st.Name == "" {
			return Wrap(ErrInvalid, nil)
		}
		if st.Action == "" {
			return Wrap(ErrInvalid, nil)
		}
		if _, dup := seen[st.Name]; dup {
			return Wrap(ErrInvalid, nil)
		}
		seen[st.Name] = struct{}{}
		_ = i
	}
	return nil
}

// StepNames 返回按定义顺序的步骤名切片。
func (s Spec) StepNames() []string {
	out := make([]string, 0, len(s.Steps))
	for _, st := range s.Steps {
		out = append(out, st.Name)
	}
	return out
}

// StepAt 返回指定索引的步骤定义；越界返回 false。
func (s Spec) StepAt(i int) (StepSpec, bool) {
	if i < 0 || i >= len(s.Steps) {
		return StepSpec{}, false
	}
	return s.Steps[i], true
}

// IndexOf 返回指定名字的步骤索引；不存在返回 -1。
func (s Spec) IndexOf(name string) int {
	for i, st := range s.Steps {
		if st.Name == name {
			return i
		}
	}
	return -1
}

// Compensatable 返回登记了补偿动作的步骤索引列表。
func (s Spec) Compensatable() []int {
	out := make([]int, 0, len(s.Steps))
	for i, st := range s.Steps {
		if st.HasCompensation() {
			out = append(out, i)
		}
	}
	return out
}

// Clone 返回深拷贝，避免调用方无意间共享底层数据。
func (s Spec) Clone() Spec {
	out := Spec{Title: s.Title, Steps: make([]StepSpec, len(s.Steps))}
	for i, st := range s.Steps {
		out.Steps[i] = st.Clone()
	}
	return out
}

// Clone 返回 StepSpec 的深拷贝，复制原始 JSON 载荷。
func (s StepSpec) Clone() StepSpec {
	out := s
	if len(s.ForwardIn) > 0 {
		out.ForwardIn = append([]byte(nil), s.ForwardIn...)
	}
	if len(s.CompIn) > 0 {
		out.CompIn = append([]byte(nil), s.CompIn...)
	}
	return out
}

// MarshalSafe 把原始 JSON 载荷转成可读串；空载荷返回空串。
func MarshalSafe(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	return string(raw)
}
