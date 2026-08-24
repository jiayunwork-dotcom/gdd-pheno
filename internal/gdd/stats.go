package gdd

import (
	"gdd-pheno/internal/station"
)

// SequenceStats 是整个序列的概要统计，供报表与自查展示。
type SequenceStats struct {
	// Days 是天数。
	Days int
	// ZeroDays 是贡献为 0 的天数。
	ZeroDays int
	// ActiveDays 是贡献为正的天数。
	ActiveDays int
	// ColdestMean 是最冷日的日平均温度。
	ColdestMean float64
	// ColdestIndex 是最冷日的天序号（1 起始）。
	ColdestIndex int
	// WarmestMean 是最热日的日平均温度。
	WarmestMean float64
	// WarmestIndex 是最热日的天序号（1 起始）。
	WarmestIndex int
}

// Summarize 计算序列概要统计。
//
// daily 必须与 st.Days 长度一致；长度不一致时只统计较短的共同段。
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

// ColdestDate 返回最冷日的观测日期（无日期返回空串）。
func (s SequenceStats) ColdestDate(st *station.Station) string {
	if s.ColdestIndex < 1 {
		return ""
	}
	return st.DateOf(s.ColdestIndex)
}

// WarmestDate 返回最热日的观测日期（无日期返回空串）。
func (s SequenceStats) WarmestDate(st *station.Station) string {
	if s.WarmestIndex < 1 {
		return ""
	}
	return st.DateOf(s.WarmestIndex)
}
