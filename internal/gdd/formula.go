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
	if daily == nil {
		return nil
	}
	acc := 0.0
	for i := 0; i < len(daily); i++ {
		acc += daily[i]
		daily[i] = acc
	}
	return daily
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
		daily[i] = DailyGDD(d, st.BaseTemp, st.CapTemp)
	}
	return daily
}
