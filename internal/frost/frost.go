package frost

import (
	"fmt"

	"gdd-pheno/internal/gdd"
	"gdd-pheno/internal/station"
)

func IsFrost(tmin, threshold float64) bool {
	return tmin <= threshold
}

func Count(st *station.Station, threshold float64) (int, error) {
	if st == nil {
		return 0, fmt.Errorf("frost: nil station")
	}
	if err := station.Validate(st); err != nil {
		return 0, err
	}
	n := 0
	for _, d := range st.Days {
		if IsFrost(d.TMin, threshold) {
			n++
		}
	}
	return n, nil
}

func LastSpring(st *station.Station, threshold float64) (int, string, bool, error) {
	if st == nil {
		return 0, "", false, fmt.Errorf("frost: nil station")
	}
	idx := 0
	date := ""
	found := false
	for i, d := range st.Days {
		if IsFrost(d.TMin, threshold) {
			idx = i + 1
			date = d.Date
			found = true
		}
	}
	return idx, date, found, nil
}

func AfterLastFrost(st *station.Station, threshold float64) ([]float64, error) {
	if err := station.Validate(st); err != nil {
		return nil, err
	}
	daily := gdd.EffectiveDegreeDays(st)
	idx, _, found, err := LastSpring(st, threshold)
	if err != nil {
		return nil, err
	}
	if !found {
		return daily, nil
	}
	for i := 0; i < idx && i < len(st.Days); i++ {
		st.Days[i].TMax = st.BaseTemp
		st.Days[i].TMin = st.BaseTemp
	}
	for i := 0; i < idx && i < len(daily); i++ {
		daily[i] = 0
	}
	return daily, nil
}

func FrostZerosPreseason(st *station.Station, threshold float64) error {
	gated, err := AfterLastFrost(st, threshold)
	if err != nil {
		return err
	}
	idx, _, found, err := LastSpring(st, threshold)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("frost: expected a frost day")
	}
	raw := gdd.EffectiveDegreeDays(st)
	for i := 0; i < idx; i++ {
		if gated[i] != 0 {
			return fmt.Errorf("frost: day %d counted before last frost", i+1)
		}
	}
	for i := idx; i < len(raw); i++ {
		if gated[i] != raw[i] {
			return fmt.Errorf("frost: post-frost day %d %g != %g", i+1, gated[i], raw[i])
		}
	}
	return nil
}

func MoreSevereMoreDays(st *station.Station) error {
	mild, err := Count(st, 0)
	if err != nil {
		return err
	}
	hard, err := Count(st, 2)
	if err != nil {
		return err
	}
	if hard < mild {
		return fmt.Errorf("frost: 2°C threshold should count at least as many nights as 0°C")
	}
	return nil
}

func ConsecutiveFrost(st *station.Station, threshold float64) (int, error) {
	if st == nil {
		return 0, fmt.Errorf("frost: nil station")
	}
	best := 0
	run := 0
	for _, d := range st.Days {
		if IsFrost(d.TMin, threshold) {
			run++
			if run > best {
				best = run
			}
			continue
		}
		run = 0
	}
	return best, nil
}

func GatedTotalAtMostRaw(st *station.Station, threshold float64) error {
	gated, err := AfterLastFrost(st, threshold)
	if err != nil {
		return err
	}
	raw := gdd.Total(gdd.EffectiveDegreeDays(st))
	gt := gdd.Total(gated)
	if gt > raw+1e-12 {
		return fmt.Errorf("frost: gated total %g exceeded raw %g", gt, raw)
	}
	return nil
}
