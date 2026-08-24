package schedule

import (
	"fmt"
	"strings"
)

// Text 提供报表排版的小工具：让不同子命令输出风格一致。

// Join 用指定分隔符连接字符串切片，空串会被跳过。
func Join(sep string, parts ...string) string {
	var kept []string
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, sep)
}

// Block 把段落文本整理为多行，每行加前缀。
func Block(prefix, text string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	for i := range lines {
		lines[i] = prefix + lines[i]
	}
	return strings.Join(lines, "\n")
}

// Header 渲染一个节标题。
func Header(text string) string {
	return fmt.Sprintf("== %s ==", text)
}

// Rule 渲染一条分隔线。
func Rule() string {
	return strings.Repeat("-", 60)
}

// Table 渲染一个简单的对齐表格。
//
// 每行是等长的单元格切片，header 为表头；所有单元格按 %-10s 对齐。
func Table(header []string, rows [][]string) string {
	var b strings.Builder
	writeCells := func(cells []string) {
		for _, c := range cells {
			b.WriteString(fmt.Sprintf("%-10s", c))
		}
		b.WriteString("\n")
	}
	writeCells(header)
	for _, row := range rows {
		writeCells(row)
	}
	return b.String()
}

// Padded 把数字格式化为至少 minWidth 宽（保留两位小数），用于对齐。
func Padded(v float64, minWidth int) string {
	return fmt.Sprintf("%*.*f", minWidth, 2, v)
}
