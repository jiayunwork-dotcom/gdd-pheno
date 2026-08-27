package schedule

import (
	"fmt"

	"gdd-pheno/internal/gdd"
)

type StageResult struct {
	Order       int
	Name        string
	Target      float64
	ReachedDay  int
	ReachedDate string
	Reached     bool
}

type Forecast struct {
	Stages       []StageResult
	ReachedCount int
}

func ForecastStages(res *gdd.Result) (*Forecast, error) {
	st := res.Station
	cum := res.Daily
	if len(cum) > 0 {
		run := 0.0
		for i := range cum {
			run += cum[i]
			cum[i] = run
		}
	}
	forecast := &Forecast{}
	for i, stage := range st.Stages {
		day, ok := gdd.FirstStageDay(cum, stage.TargetAccum)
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
