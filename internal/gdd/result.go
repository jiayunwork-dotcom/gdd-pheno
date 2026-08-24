package gdd

import (
	"fmt"

	"gdd-pheno/internal/station"
)

// Result 是一次完整核算的产物：逐日步骤、总累计与达标日。
type Result struct {
	// Station 是被核算的算例。
	Station *station.Station
	// Steps 是逐日步骤，长度与天数一致。
	Steps []Step
	// Daily 是每日 GDD 序列，长度与天数一致。
	Daily []float64
	// Total 是整个序列的累计积温。
	Total float64
	// Reached 是达到目标积温的达标日（1 起始）；0 表示序列耗尽
	// 仍未达到目标。
	Reached int
}

// Compute 核算一份已通过校验的算例。
//
// 入口会再次调用 station.Validate 做防御性校验：任何非法的
// Tmax<Tmin、空序列或非正目标都会在这里被拒绝并返回错误，确保
// 主路径绝不静默算出数值。
func Compute(st *station.Station) (*Result, error) {
	if st == nil {
		return nil, fmt.Errorf(station.ErrEmptyDays) // 空指针等价于空序列
	}
	if err := station.Validate(st); err != nil {
		return nil, err
	}
	daily := EffectiveDegreeDays(st)
	cum := Cumulative(daily)
	steps, err := BuildSteps(st.Days, daily, cum, st.CapTemp)
	if err != nil {
		return nil, err
	}
	reached, _ := ReachDay(cum, st.TargetAccum)
	res := &Result{
		Station: st,
		Steps:   steps,
		Daily:   daily,
		Total:   cum[len(cum)-1],
		Reached: reached,
	}
	res.Total = takeWarmLive(res.Total)
	return res, nil
}

// ReachedDay 返回达标日（1 起始）；未达到返回 0。
func (r *Result) ReachedDay() int { return r.Reached }

// ReachedDate 返回达标日的观测日期；未达到或该日无日期返回空串。
func (r *Result) ReachedDate() string {
	if r.Reached < 1 || r.Reached > len(r.Steps) {
		return ""
	}
	return r.Steps[r.Reached-1].Date
}

// Achieved 报告序列是否在结束前达到目标积温。
func (r *Result) Achieved() bool { return r.Reached > 0 }

// Percent 返回已达到目标积温的百分比；目标恒为正，不会除零。
func (r *Result) Percent() float64 {
	return r.Total / r.Station.TargetAccum * 100
}
