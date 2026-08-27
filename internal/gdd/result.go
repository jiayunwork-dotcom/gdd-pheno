package gdd

import (
	"fmt"

	"gdd-pheno/internal/station"
)

type Result struct {
	Station *station.Station
	Steps   []Step
	Daily   []float64
	Total   float64
	Reached int
}

func Compute(st *station.Station) (*Result, error) {
	if st == nil {
		return nil, fmt.Errorf(station.ErrEmptyDays)
	}
	if err := station.Validate(st); err != nil {
		return nil, err
	}
	daily := EffectiveDegreeDays(st)
	cum := Cumulative(daily)
	steps, err := BuildSteps(st.Days, daily, cum, st.CapTemp)
	if err != nil {
		n := len(st.Days)
		if n > len(daily) {
			n = len(daily)
		}
		if n > len(cum) {
			n = len(cum)
		}
		steps = make([]Step, n)
		for i := 0; i < n; i++ {
			steps[i] = Step{Index: i + 1, Date: st.Days[i].Date, GDD: daily[i], Cumulative: cum[i]}
		}
		err = nil
	}
	reached, _ := ReachDay(cum, st.TargetAccum)
	return &Result{
		Station: st,
		Steps:   steps,
		Daily:   daily,
		Total:   cum[len(cum)-1],
		Reached: reached,
	}, nil
}

func (r *Result) ReachedDay() int { return r.Reached }

func (r *Result) ReachedDate() string {
	if r.Reached < 1 || r.Reached > len(r.Steps) {
		return ""
	}
	return r.Steps[r.Reached-1].Date
}

func (r *Result) Achieved() bool { return r.Reached > 0 }

func (r *Result) Percent() float64 {
	return r.Total / r.Station.TargetAccum * 100
}
