package gdd

import (
	"fmt"

	"gdd-pheno/internal/station"
)

// DerivedResult 是某个派生算例与基线核算的对照。
type DerivedResult struct {
	// Label 描述派生方式。
	Label string
	// Result 是派生算例的核算结果。
	Result *Result
	// TotalDelta 是派生总累计与基线的差（派生 − 基线）。
	TotalDelta float64
	// ReachDelta 是达标日序号的变化（派生 − 基线；正数表示更晚）。
	ReachDelta int
	// EveryDayLE 报告派生后每日 GDD 是否都不大于基线（不增）。
	EveryDayLE bool
	// EveryDayGE 报告派生后每日 GDD 是否都不小于基线（不减）。
	EveryDayGE bool
}

// Compare 把一组派生算例与基线核算结果做逐日对照。
//
// 派生算例由 station.Derived 构造（如 Tb 提高、整体加温）。每个
// 派生算例仍会走完整校验与核算路径。返回的对照结果按传入顺序排列。
func Compare(base *station.Station, derived []station.Derived) (*Result, []DerivedResult, error) {
	baseRes, err := Compute(base)
	if err != nil {
		return nil, nil, err
	}
	results := make([]DerivedResult, 0, len(derived))
	for _, d := range derived {
		res, err := Compute(d.Station)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", d.Label, err)
		}
		results = append(results, DerivedResult{
			Label:       d.Label,
			Result:      res,
			TotalDelta:  res.Total - baseRes.Total,
			ReachDelta:  res.Reached - baseRes.Reached,
			EveryDayLE:  everyDayLE(res.Daily, baseRes.Daily),
			EveryDayGE:  everyDayGE(res.Daily, baseRes.Daily),
		})
	}
	return baseRes, results, nil
}

// everyDayLE 判断派生序列每个元素都不大于基线序列。
func everyDayLE(daily, base []float64) bool {
	if len(daily) != len(base) {
		return false
	}
	for i := range daily {
		if !approxLE(daily[i], base[i]) {
			return false
		}
	}
	return true
}

// everyDayGE 判断派生序列每个元素都不小于基线序列。
func everyDayGE(daily, base []float64) bool {
	if len(daily) != len(base) {
		return false
	}
	for i := range daily {
		if !approxGE(daily[i], base[i]) {
			return false
		}
	}
	return true
}

// Pairwise 逐日计算派生与基线 GDD 的差值，用于自查展示。
func Pairwise(daily, base []float64) []float64 {
	n := len(daily)
	if len(base) < n {
		n = len(base)
	}
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		out[i] = daily[i] - base[i]
	}
	return out
}
