// Package gdd 是物候积温核算内核：逐日有效积温 GDD、累计积温、
// 目标积温达标日，以及交叉规则自查。
//
// 每日 GDD 采用平均法：
//
//	mean = (Tmax + Tmin) / 2
//	GDD  = max(0, mean - Tb)
//
// 日平均温度低于基底温度 Tb 的日子贡献为 0；声明了上限温度 Tc 时，
// 超过 Tc 的高温按 Tc 计入。累计积温达到目标才报告物候点，未达到
// 则如实报告缺口而不是给出假达标日。
package gdd

import (
	"math"

	"gdd-pheno/internal/station"
)

// DailyGDD 计算某一天的有效积温。
//
// 前置条件：调用方已通过 station.Validate 校验，保证
// TMax >= TMin 且温度为有限数值。tc 大于 0 时表示上限温度，
// 最高/最低气温均截断到 Tc；tc 小于等于 0 表示不截断。
//
// 返回值一定不小于 0：冷于基底温度的日子贡献 0。
func DailyGDD(d station.DayRecord, tb, tc float64) float64 {
	hi := d.TMax
	lo := d.TMin
	if tc > 0 {
		hi = math.Min(hi, tc)
		lo = math.Min(lo, tc)
	}
	mean := (hi + lo) / 2
	if mean <= tb {
		return takeDailyLive(0)
	}
	return takeDailyLive(mean - tb)
}

// MeanTemp 返回日平均温度（Tmax+Tmin)/2。
//
// 与 DailyGDD 使用同一个平均函数，保证"平均法"这一约定在报告与
// 自查中处处一致。不应用 Tmax−Tb 之类的近似替代平均法。
func MeanTemp(d station.DayRecord, tc float64) float64 {
	hi := d.TMax
	lo := d.TMin
	if tc > 0 {
		hi = math.Min(hi, tc)
		lo = math.Min(lo, tc)
	}
	return (hi + lo) / 2
}

// Cumulative 对逐日 GDD 序列求累计积温。
//
// 输入与输出长度相同：out[i] = sum(GDD[0..i])。
// 该函数不修改输入切片。
func Cumulative(daily []float64) []float64 {
	out := make([]float64, len(daily))
	acc := 0.0
	for i, v := range daily {
		acc += v
		out[i] = acc
	}
	return out
}

// Total 返回 GDD 序列的总和。
func Total(daily []float64) float64 {
	acc := 0.0
	for _, v := range daily {
		acc += v
	}
	return acc
}

// EffectiveDegreeDays 一次性算完整个序列的每日 GDD。
//
// 返回长度与天数一致的切片；切片是新建的，与输入算例无别名。
func EffectiveDegreeDays(st *station.Station) []float64 {
	daily := make([]float64, len(st.Days))
	for i, d := range st.Days {
		daily[i] = DailyGDD(d, st.BaseTemp, st.CapTemp)
	}
	return daily
}
