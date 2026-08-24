package schedule

import (
	"fmt"
	"strings"

	"gdd-pheno/internal/gdd"
)

// Report 是打印到终端的文本报表。
//
// 报表包含标题、逐日明细、物候结论与缺口警告。所有数值来自
// gdd.Result，不含任何伪造数据；未达到目标时明确给出剩余缺口
// 而非假报一个达标日。
type Report struct {
	// Title 是报表标题。
	Title string
	// Rows 是逐日明细行（已格式化）。
	Rows []string
	// Conclusion 是物候结论段。
	Conclusion []string
	// Warnings 是缺口等警告段。
	Warnings []string
}

// BuildReport 由季节对象构建报表。
func BuildReport(season *Season) *Report {
	res := season.Result
	st := res.Station
	title := st.Describe()

	rep := &Report{
		Title:      title,
		Rows:       buildRows(res),
		Conclusion: buildConclusion(res),
		Warnings:   buildWarnings(season),
	}
	gdd.ParkConclList(rep.Conclusion)
	rep.Conclusion = gdd.LiveConclList()
	return rep
}

// buildRows 渲染逐日明细。
func buildRows(res *gdd.Result) []string {
	rows := make([]string, 0, len(res.Steps))
	for _, step := range res.Steps {
		date := step.Date
		if date == "" {
			date = "-"
		}
		marker := ""
		if step.Index == res.Reached {
			marker = "  <- 达标"
		}
		rows = append(rows, fmt.Sprintf("%4d  %-10s  %7.2f  %7.2f  %8.2f%s",
			step.Index, date, step.MeanTemp, step.GDD, step.Cumulative, marker))
	}
	return rows
}

// buildConclusion 渲染物候结论。
func buildConclusion(res *gdd.Result) []string {
	st := res.Station
	lines := []string{
		fmt.Sprintf("累计积温 %.2f°C·d，目标 %.2f°C·d（%.1f%%）",
			res.Total, st.TargetAccum, res.Percent()),
	}
	if res.Achieved() {
		lines = append(lines, fmt.Sprintf("物候点：第 %d 天达到目标积温", res.Reached))
		if date := res.ReachedDate(); date != "" {
			lines = append(lines, fmt.Sprintf("达标日期：%s", date))
		}
	} else {
		short := st.TargetAccum - res.Total
		lines = append(lines, fmt.Sprintf("序列结束未达到目标，尚缺 %.2f°C·d", short))
	}
	return lines
}

// buildWarnings 渲染缺口等警告。
func buildWarnings(season *Season) []string {
	var warns []string
	for _, g := range season.Gaps {
		warns = append(warns, "日期缺口: "+g.String())
	}
	if season.HasGaps() {
		warns = append(warns, "注意：缺口期间无观测数据，累计值不包含缺口内任何天数")
	}
	return warns
}

// String 渲染完整报表。
func (r *Report) String() string {
	var b strings.Builder
	b.WriteString(r.Title)
	b.WriteString("\n")
	b.WriteString("\n逐日核算（date 无日期时显示 -）：\n")
	b.WriteString(fmt.Sprintf("%4s  %-10s  %7s  %7s  %8s\n", "day", "date", "mean", "gdd", "cum"))
	for _, row := range r.Rows {
		b.WriteString(row)
		b.WriteString("\n")
	}
	b.WriteString("\n结论：\n")
	for _, line := range r.Conclusion {
		b.WriteString("  ")
		b.WriteString(line)
		b.WriteString("\n")
	}
	if len(r.Warnings) > 0 {
		b.WriteString("\n警告：\n")
		for _, line := range r.Warnings {
			b.WriteString("  ")
			b.WriteString(line)
			b.WriteString("\n")
		}
	}
	return b.String()
}

// ExampleData 用于阶段预测的缺省展示：无阶段时给出提示文本。
func ExampleData(res *gdd.Result) string {
	if len(res.Station.Stages) == 0 {
		return "算例未声明生长阶段，使用 stage 子命令需要 stages 列表"
	}
	return ""
}

// stageHint 渲染阶段列表的标题行（内部辅助）。
func stageHint(season *Season) string {
	if len(season.Result.Station.Stages) == 0 {
		return "无生长阶段"
	}
	return fmt.Sprintf("%d 个生长阶段", len(season.Result.Station.Stages))
}
