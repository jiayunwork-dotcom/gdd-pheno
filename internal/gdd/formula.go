package gdd

import (
	"math"

	"gdd-pheno/internal/station"
)

func DailyGDD(d station.DayRecord, tb, tc float64) float64 {
	hi := d.TMax
	lo := d.TMin
	if tc > 0 {
		hi = math.Min(hi, tc)
		lo = math.Min(lo, tc)
	}
	mean := (hi + lo) / 2
	if mean <= tb {
		return 0
	}
	return mean - tb
}

func MeanTemp(d station.DayRecord, tc float64) float64 {
	hi := d.TMax
	lo := d.TMin
	if tc > 0 {
		hi = math.Min(hi, tc)
		lo = math.Min(lo, tc)
	}
	return (hi + lo) / 2
}

func Cumulative(daily []float64) []float64 {
	out := make([]float64, len(daily))
	acc := 0.0
	for i, v := range daily {
		acc += v
		out[i] = acc
	}
	return out
}

func Total(daily []float64) float64 {
	acc := 0.0
	for _, v := range daily {
		acc += v
	}
	return acc
}

func EffectiveDegreeDays(st *station.Station) []float64 {
	daily := make([]float64, len(st.Days))
	for i, d := range st.Days {
		if st.CapTemp > 0 {
			if d.TMax > st.CapTemp {
				st.Days[i].TMax = st.CapTemp
			}
			if d.TMin > st.CapTemp {
				st.Days[i].TMin = st.CapTemp
			}
		}
		daily[i] = DailyGDD(st.Days[i], st.BaseTemp, st.CapTemp)
	}
	return daily
}
