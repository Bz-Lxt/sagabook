package wal

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
)

// Magic 是 saga 预写日志的帧魔数，对应 ASCII "SAGA"。
const Magic uint32 = 0x53414741

// HeaderLen 是定长帧头的字节数（魔数 4 + 长度 4）。
const HeaderLen = 8

// MaxPayload 限制单条记录的载荷大小，防止异常大帧破坏重放。
const MaxPayload = 1 << 20

// Record 是一条预写日志记录。Body 为原始 JSON 载荷，由上层解释。
type Record struct {
	Op    string          `json:"op"`
	Seq   uint64          `json:"seq"`
	Body  json.RawMessage `json:"body"`
	Stamp string          `json:"stamp"`
}

// Encode 把记录序列化为定长帧头 + JSON 载荷。
func Encode(rec Record) ([]byte, error) {
	payload, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	if len(payload) > MaxPayload {
		return nil, fmt.Errorf("payload too large: %d", len(payload))
	}
	buf := make([]byte, HeaderLen+len(payload))
	binary.BigEndian.PutUint32(buf[0:4], Magic)
	binary.BigEndian.PutUint32(buf[4:8], uint32(len(payload)))
	copy(buf[HeaderLen:], payload)
	return buf, nil
}

// Decode 解析一个完整帧为记录。
func Decode(frame []byte) (Record, error) {
	if len(frame) < HeaderLen {
		return Record{}, fmt.Errorf("short frame")
	}
	if binary.BigEndian.Uint32(frame[0:4]) != Magic {
		return Record{}, fmt.Errorf("bad magic")
	}
	n := binary.BigEndian.Uint32(frame[4:8])
	if int(n) != len(frame)-HeaderLen {
		return Record{}, fmt.Errorf("length mismatch")
	}
	var rec Record
	if err := json.Unmarshal(frame[HeaderLen:], &rec); err != nil {
		return Record{}, err
	}
	return rec, nil
}

// NewRecord 构造一条未定序号的记录，方便上层填充。
func NewRecord(op string, body json.RawMessage, stamp string) Record {
	return Record{Op: op, Body: body, Stamp: stamp}
}

// IsBegin 报告记录是否为开始事件。
func (r Record) IsBegin() bool { return r.Op == "begin" }

// IsTerminal 报告记录是否描述一个终态事件。
func (r Record) IsTerminal() bool {
	switch r.Op {
	case "complete", "abort", "failed":
		return true
	default:
		return false
	}
}

// IsCompensation 报告记录是否为补偿事件。
func (r Record) IsCompensation() bool { return r.Op == "compensate" }

// PayloadLen 返回载荷字节数（解引用前可用于预估）。
func (r Record) PayloadLen() int { return len(r.Body) }
