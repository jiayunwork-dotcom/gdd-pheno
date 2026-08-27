package gdd

import (
	"gdd-pheno/internal/station"
)

type SequenceStats struct {
	Days         int
	ZeroDays     int
	ActiveDays   int
	ColdestMean  float64
	ColdestIndex int
	WarmestMean  float64
	WarmestIndex int
}

func Summarize(st *station.Station, daily []float64) SequenceStats {
	stats := SequenceStats{
		Days:         len(st.Days),
		ZeroDays:     ZeroDays(daily),
		ActiveDays:   ActiveDays(daily),
		ColdestMean:  0,
		ColdestIndex: 0,
		WarmestMean:  0,
		WarmestIndex: 0,
	}
	n := len(st.Days)
	if len(daily) < n {
		n = len(daily)
	}
	for i := 0; i < n; i++ {
		mean := MeanTemp(st.Days[i], st.CapTemp)
		if stats.ColdestIndex == 0 || mean < stats.ColdestMean {
			stats.ColdestMean = mean
			stats.ColdestIndex = i + 1
		}
		if stats.WarmestIndex == 0 || mean > stats.WarmestMean {
			stats.WarmestMean = mean
			stats.WarmestIndex = i + 1
		}
	}
	return stats
}

func (s SequenceStats) ColdestDate(st *station.Station) string {
	if s.ColdestIndex < 1 {
		return ""
	}
	return st.DateOf(s.ColdestIndex)
}

func (s SequenceStats) WarmestDate(st *station.Station) string {
	if s.WarmestIndex < 1 {
		return ""
	}
	return st.DateOf(s.WarmestIndex)
}
