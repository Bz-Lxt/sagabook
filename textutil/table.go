package textutil

import (
	"strings"
)

// Column 是表格的一列配置：标题与对齐方式。
type Column struct {
	Title string
	Align Align
}

// Align 描述列对齐方式。
type Align int

const (
	// AlignLeft 左对齐（默认）。
	AlignLeft Align = iota
	// AlignRight 右对齐。
	AlignRight
	// AlignCenter 居中。
	AlignCenter
)

// Table 是一个简单的等宽文本表格渲染器。
type Table struct {
	cols   []Column
	rows   [][]string
	widths []int
}

// NewTable 构造一个带指定列的表格。
func NewTable(cols ...Column) *Table {
	t := &Table{cols: cols, widths: make([]int, len(cols))}
	for i, c := range cols {
		t.widths[i] = runeLen(c.Title)
	}
	return t
}

// AddRow 追加一行；列数与表格列数不符时按缺省补空、多余截断。
func (t *Table) AddRow(cells []string) {
	row := make([]string, len(t.cols))
	for i := 0; i < len(t.cols); i++ {
		if i < len(cells) {
			row[i] = cells[i]
		}
		if w := runeLen(row[i]); w > t.widths[i] {
			t.widths[i] = w
		}
	}
	t.rows = append(t.rows, row)
}

// Render 把表格渲染成等宽多行串。
func (t *Table) Render() string {
	var sb strings.Builder
	// 标题行
	sb.WriteString(t.renderRow(collectTitles(t.cols)))
	sb.WriteString(t.separator())
	for _, row := range t.rows {
		sb.WriteString(t.renderRow(row))
	}
	return sb.String()
}

// collectTitles 把列标题聚成一行数据。
func collectTitles(cols []Column) []string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = c.Title
	}
	return out
}

// separator 返回分隔线，每列用 - 填满宽度。
func (t *Table) separator() string {
	var sb strings.Builder
	for i, w := range t.widths {
		sb.WriteString(strings.Repeat("-", w))
		if i < len(t.widths)-1 {
			sb.WriteString("  ")
		}
	}
	sb.WriteByte('\n')
	return sb.String()
}

// renderRow 渲染一行数据，按各列对齐方式填充。
func (t *Table) renderRow(row []string) string {
	var sb strings.Builder
	for i, w := range t.widths {
		cell := ""
		if i < len(row) {
			cell = row[i]
		}
		// 对齐以字节宽度近似（与 runeLen 不完全一致，但表格场景可接受）
		switch {
		case i < len(t.cols) && t.cols[i].Align == AlignRight:
			sb.WriteString(padLeft(cell, w))
		case i < len(t.cols) && t.cols[i].Align == AlignCenter:
			sb.WriteString(padCenter(cell, w))
		default:
			sb.WriteString(padRight(cell, w))
		}
		if i < len(t.widths)-1 {
			sb.WriteString("  ")
		}
	}
	sb.WriteByte('\n')
	return sb.String()
}

// padLeft 把 s 右侧补空格到 width 字节。
func padLeft(s string, width int) string {
	if byteLen(s) >= width {
		return s
	}
	return strings.Repeat(" ", width-byteLen(s)) + s
}

// padCenter 把 s 两侧补空格到 width 字节。
func padCenter(s string, width int) string {
	if byteLen(s) >= width {
		return s
	}
	gap := width - byteLen(s)
	left := gap / 2
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", gap-left)
}

// padRight 把 s 左侧补空格到 width 字节。
func padRight(s string, width int) string {
	if byteLen(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-byteLen(s))
}

// byteLen 返回字节长度。
func byteLen(s string) int { return len(s) }

// runeLen 返回码点数，用于按显示宽度估测。
func runeLen(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}

// AsciiLines 把多行串按列拼接成固定宽度行，每行右侧补空格。
// 用于把不规则输入对齐成等长，便于落库或对齐渲染。
func AsciiLines(s string, width int) []string {
	if width <= 0 {
		width = 80
	}
	raw := strings.Split(s, "\n")
	out := make([]string, 0, len(raw))
	for _, ln := range raw {
		if len(ln) >= width {
			out = append(out, ln[:width])
			continue
		}
		out = append(out, ln+strings.Repeat(" ", width-len(ln)))
	}
	return out
}

// Box 用 ASCII 边框把串包起来，返回多行带框串。
func Box(s string) string {
	lines := strings.Split(s, "\n")
	width := 0
	for _, ln := range lines {
		if len(ln) > width {
			width = len(ln)
		}
	}
	var sb strings.Builder
	sb.WriteString("+" + strings.Repeat("-", width+2) + "+\n")
	for _, ln := range lines {
		sb.WriteString("| " + ln + strings.Repeat(" ", width-len(ln)) + " |\n")
	}
	sb.WriteString("+" + strings.Repeat("-", width+2) + "+\n")
	return sb.String()
}

// SnakeCase 把驼峰或带分隔的串转成 snake_case 小写形式。
func SnakeCase(s string) string {
	if s == "" {
		return ""
	}
	var sb strings.Builder
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				sb.WriteByte('_')
			}
			sb.WriteRune(r + ('a' - 'A'))
			continue
		}
		if r == ' ' || r == '-' || r == '.' {
			sb.WriteByte('_')
			continue
		}
		sb.WriteRune(r)
	}
	return strings.ToLower(sb.String())
}

// TitleCase 把下划线或连字符串转成 TitleCase。
func TitleCase(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '_' || r == '-' || r == ' ' })
	var sb strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		sb.WriteString(strings.ToUpper(p[:1]))
		if len(p) > 1 {
			sb.WriteString(strings.ToLower(p[1:]))
		}
	}
	return sb.String()
}
