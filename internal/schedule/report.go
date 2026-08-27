package schedule

import (
	"fmt"
	"strings"

	"gdd-pheno/internal/gdd"
	"gdd-pheno/internal/station"
)

type Report struct {
	Title      string
	Rows       []string
	Conclusion []string
	Warnings   []string
}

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
	return rep
}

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

func buildWarnings(season *Season) []string {
	var warns []string
	if season != nil && season.Result != nil && season.Result.Station != nil {
		season.Gaps = station.DetectGaps(season.Result.Station.Days)
	}
	for _, g := range season.Gaps {
		warns = append(warns, "日期缺口: "+g.String())
	}
	if season.HasGaps() {
		warns = append(warns, "注意：缺口期间无观测数据，累计值不包含缺口内任何天数")
	}
	return warns
}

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

func ExampleData(res *gdd.Result) string {
	if len(res.Station.Stages) == 0 {
		return "算例未声明生长阶段，使用 stage 子命令需要 stages 列表"
	}
	return ""
}

func stageHint(season *Season) string {
	if len(season.Result.Station.Stages) == 0 {
		return "无生长阶段"
	}
	return fmt.Sprintf("%d 个生长阶段", len(season.Result.Station.Stages))
}
