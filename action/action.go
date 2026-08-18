package action

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Bz-Lxt/sagabook/types"
)

// Action 是一个确定性本地动作：输入 JSON 载荷，产出 JSON 结果与错误。
type Action func(ctx context.Context, in json.RawMessage) (json.RawMessage, error)

// Raw 是 json.RawMessage 的类型别名，方便调用方书写动作签名。
type Raw = json.RawMessage

// Outcome 是一次动作执行的结果。
type Outcome struct {
	Output json.RawMessage
	Err    error
}

// Run 执行动作并把结果包成 Outcome。nil 动作视为 ErrInvalid。
func Run(ctx context.Context, a Action, in json.RawMessage) Outcome {
	if a == nil {
		return Outcome{Err: types.ErrInvalid}
	}
	out, err := a(ctx, in)
	return Outcome{Output: out, Err: err}
}

// IsFail 报告该结果是否为失败。
func (o Outcome) IsFail() bool { return o.Err != nil }

// OK 报告该结果是否成功。
func (o Outcome) OK() bool { return o.Err == nil }

// String 返回结果的简短可读串。
func (o Outcome) String() string {
	if o.Err != nil {
		return fmt.Sprintf("err=%s", o.Err)
	}
	return string(o.Output)
}

// EmptyInput 是一个空载荷常量。
var EmptyInput json.RawMessage = []byte("null")

// DecodeString 把 JSON 载荷解析为字符串；空载荷返回空串。
func DecodeString(in json.RawMessage) (string, error) {
	if len(in) == 0 {
		return "", nil
	}
	var s string
	if err := json.Unmarshal(in, &s); err != nil {
		return "", err
	}
	return s, nil
}

// DecodeInt 把 JSON 载荷解析为整数。
func DecodeInt(in json.RawMessage) (int64, error) {
	if len(in) == 0 {
		return 0, nil
	}
	var n int64
	if err := json.Unmarshal(in, &n); err != nil {
		return 0, err
	}
	return n, nil
}

// Encode 把任意值编码为 JSON 载荷。
func Encode(v any) (json.RawMessage, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(b), nil
}

// EncodeString 把字符串编码为 JSON 字符串载荷。
func EncodeString(s string) json.RawMessage {
	b, _ := json.Marshal(s)
	return json.RawMessage(b)
}

// CopyInput 返回载荷的深拷贝。
func CopyInput(in json.RawMessage) json.RawMessage {
	if len(in) == 0 {
		return nil
	}
	out := make([]byte, len(in))
	copy(out, in)
	return out
}
