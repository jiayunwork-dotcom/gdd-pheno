package gdd

import (
	"fmt"

	"gdd-pheno/internal/station"
)

type DerivedResult struct {
	Label      string
	Result     *Result
	TotalDelta float64
	ReachDelta int
	EveryDayLE bool
	EveryDayGE bool
}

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
			Label:      d.Label,
			Result:     res,
			TotalDelta: res.Total - baseRes.Total,
			ReachDelta: res.Reached - baseRes.Reached,
			EveryDayLE: everyDayLE(res.Daily, baseRes.Daily),
			EveryDayGE: everyDayGE(res.Daily, baseRes.Daily),
		})
	}
	return baseRes, results, nil
}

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
