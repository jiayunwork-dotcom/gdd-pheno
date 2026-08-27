package schedule

import (
	"fmt"
	"strings"

	"gdd-pheno/internal/gdd"
)

type ForecastReport struct {
	Title   string
	Summary string
	Stats   string
	Stages  []string
}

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

func StageHeader() string {
	return fmt.Sprintf("阶段目标按算例 stages 列表声明，各阶段独立预测达标日")
}
