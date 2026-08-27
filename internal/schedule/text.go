package schedule

import (
	"fmt"
	"strings"
)

func Join(sep string, parts ...string) string {
	var kept []string
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, sep)
}

func Block(prefix, text string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	for i := range lines {
		lines[i] = prefix + lines[i]
	}
	return strings.Join(lines, "\n")
}

func Header(text string) string {
	return fmt.Sprintf("== %s ==", text)
}

func Rule() string {
	return strings.Repeat("-", 60)
}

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

func Padded(v float64, minWidth int) string {
	return fmt.Sprintf("%*.*f", minWidth, 2, v)
}
