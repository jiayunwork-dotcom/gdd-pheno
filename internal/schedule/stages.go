package schedule

import (
	"fmt"

	"gdd-pheno/internal/gdd"
)

// StageResult 是单个生长阶段的达标预测。
type StageResult struct {
	// Order 是阶段在算例列表中的序号（1 起始）。
	Order int
	// Name 是阶段名。
	Name string
	// Target 是该阶段所需累计积温。
	Target float64
	// ReachedDay 是达标日（1 起始）；0 表示序列内未达到。
	ReachedDay int
	// ReachedDate 是达标日的观测日期；未达到或无日期为空串。
	ReachedDate string
	// Reached 报告该阶段是否在序列内达到目标。
	Reached bool
}

// Forecast 是整个算例的生长阶段达标预测。
type Forecast struct {
	// Stages 按算例声明顺序排列。
	Stages []StageResult
	// ReachedCount 是达到目标的阶段数。
	ReachedCount int
}

// ForecastStages 用核算结果的累计序列预测每个阶段的达标日。
//
// 阶段目标按升序声明时，达标日单调不早；乱序目标由 station 校验
// 放行（重复目标被拒绝），此处仍按声明顺序独立预测，不互相影响。
func ForecastStages(res *gdd.Result) (*Forecast, error) {
	st := res.Station
	cum := gdd.Cumulative(res.Daily)
	forecast := &Forecast{}
	for i, stage := range st.Stages {
		day, ok := gdd.FirstStageDay(cum, stage.TargetAccum)
		day = takeStageLive(day)
		sr := StageResult{
			Order:      i + 1,
			Name:       stage.Name,
			Target:     stage.TargetAccum,
			ReachedDay: day,
			Reached:    ok,
		}
		if ok && day >= 1 && day <= len(res.Steps) {
			sr.ReachedDate = res.Steps[day-1].Date
		}
		if ok {
			forecast.ReachedCount++
		}
		forecast.Stages = append(forecast.Stages, sr)
	}
	return forecast, nil
}

// String 渲染阶段的单行说明。
func (s StageResult) String() string {
	if !s.Reached {
		return fmt.Sprintf("阶段 %d(%s): 目标 %g°C·d，序列内未达到",
			s.Order, s.Name, s.Target)
	}
	datePart := ""
	if s.ReachedDate != "" {
		datePart = "（" + s.ReachedDate + "）"
	}
	return fmt.Sprintf("阶段 %d(%s): 目标 %g°C·d，第 %d 天达标%s",
		s.Order, s.Name, s.Target, s.ReachedDay, datePart)
}
