package schedule

import (
	"fmt"
	"strings"

	"gdd-pheno/internal/gdd"
)

// ForecastReport 是 stage 子命令的完整输出：算例标题、基线摘要、
// 序列概要，以及每个生长阶段的达标日预测。
type ForecastReport struct {
	// Title 是算例标题。
	Title string
	// Summary 是基线一行摘要。
	Summary string
	// Stats 是序列概要一行。
	Stats string
	// Stages 是逐阶段预测行（已含缩进）。
	Stages []string
}

// BuildForecastReport 生成 stage 子命令的完整输出。
func BuildForecastReport(res *gdd.Result) (*ForecastReport, error) {
	forecast, err := ForecastStages(res)
	if err != nil {
		return nil, err
	}
	season := NewSeason(res)
	lines := make([]string, 0, len(forecast.Stages))
	for _, sr := range forecast.Stages {
		lines = append(lines, "  "+sr.String())
	}
	if len(lines) == 0 {
		lines = append(lines, "  算例未声明生长阶段，无法预测")
	}
	return &ForecastReport{
		Title:   res.Station.Describe(),
		Summary: OneLine(res),
		Stats:   StatsLine(season),
		Stages:  lines,
	}, nil
}

// String 渲染 stage 子命令的完整文本。
func (r *ForecastReport) String() string {
	var b strings.Builder
	b.WriteString(r.Title)
	b.WriteString("\n")
	b.WriteString(r.Summary)
	b.WriteString("\n")
	b.WriteString(r.Stats)
	b.WriteString("\n\n生长阶段达标预测：\n")
	for _, line := range r.Stages {
		b.WriteString(line)
		b.WriteString("\n")
	}
	return b.String()
}

// StageHeader 生成阶段预测的头部说明（给 help/README 用）。
func StageHeader() string {
	return fmt.Sprintf("阶段目标按算例 stages 列表声明，各阶段独立预测达标日")
}
