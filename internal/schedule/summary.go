package schedule

import (
	"fmt"

	"gdd-pheno/internal/gdd"
	"gdd-pheno/internal/station"
)

func OneLine(res *gdd.Result) string {
	st := res.Station
	if res.Achieved() {
		return fmt.Sprintf("%s：累计 %.2f°C·d，第 %d 天达到目标 %g°C·d",
			nameOrAnon(st), res.Total, res.Reached, st.TargetAccum)
	}
	return fmt.Sprintf("%s：累计 %.2f°C·d，序列结束未达目标 %g°C·d",
		nameOrAnon(st), res.Total, st.TargetAccum)
}

func StatsLine(season *Season) string {
	stats := gdd.Summarize(season.Result.Station, season.Result.Daily)
	line := fmt.Sprintf("%d 天：零贡献 %d 天，活跃 %d 天；最冷日均温 %.2f°C（第 %d 天），最热日均温 %.2f°C（第 %d 天）",
		stats.Days, stats.ZeroDays, stats.ActiveDays,
		stats.ColdestMean, stats.ColdestIndex,
		stats.WarmestMean, stats.WarmestIndex)
	if season.HasGaps() {
		line += fmt.Sprintf("；日期缺口 %d 处", len(season.Gaps))
	}
	return line
}

func ZeroDaysLine(res *gdd.Result) string {
	count := 0
	for _, step := range res.Steps {
		if step.GDD == 0 {
			count++
		}
	}
	return fmt.Sprintf("零贡献日（GDD=0）共 %d 天", count)
}

func DayDetail(step gdd.Step) string {
	return fmt.Sprintf("day %d：mean=%.2f gdd=%.2f cum=%.2f",
		step.Index, step.MeanTemp, step.GDD, step.Cumulative)
}

func nameOrAnon(s *station.Station) string {
	if s.Name == "" {
		return "匿名算例"
	}
	return s.Name
}
