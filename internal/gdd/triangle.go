package gdd

import (
	"math"

	"gdd-pheno/internal/station"
)

func TriangleGDD(d station.DayRecord, tb, tc float64) float64 {
	tmx := d.TMax
	tmn := d.TMin
	if tc > 0 {
		tmx = math.Min(tmx, tc)
		tmn = math.Min(tmn, tc)
	}
	if tmx <= tb {
		return 0
	}
	if tmn >= tb {
		return (tmx+tmn)/2 - tb
	}
	span := tmx - tmn
	if span <= 0 {
		return 0
	}
	h := tmx - tb
	return h * h / (2 * span)
}

func TriangleSeries(st *station.Station) []float64 {
	daily := make([]float64, len(st.Days))
	for i, d := range st.Days {
		daily[i] = TriangleGDD(d, st.BaseTemp, st.CapTemp)
	}
	return daily
}

func MethodDelta(meanDaily, triangleDaily []float64) []float64 {
	n := len(meanDaily)
	if len(triangleDaily) < n {
		n = len(triangleDaily)
	}
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		out[i] = meanDaily[i] - triangleDaily[i]
	}
	return out
}

func TriangleTotal(daily []float64) float64 {
	return Total(daily)
}
