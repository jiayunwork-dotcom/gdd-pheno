package gdd

import (
	"math"

	"gdd-pheno/internal/station"
)

// TriangleGDD 用修正三角法估算单日有效积温。
//
// 三角法假设一天内气温从 Tmin 线性上升到 Tmax 再回落的三角波，
// 只把温度曲线高于基底温度 Tb 的部分积分成有效积温。与平均法
// （DailyGDD）相比，三角法承认日间短暂高于 Tb 的时段，因此冷晨
// 热午的日子里它可能给出非零值，而平均法给出 0。
//
// 分段规则：
//
//	Tmax <= Tb            → 0
//	Tmin >= Tb            → (Tmax+Tmin)/2 - Tb（与平均法一致）
//	其它（Tmin < Tb < Tmax）→ (Tmax-Tb)^2 / (2*(Tmax-Tmin))
//
// 第三种情形的推导：三角波中高于 Tb 的时段占一天的比例是
// (Tmax-Tb)/(Tmax-Tmin)，三角形高出 Tb 的面积按该比例折算，
// 得到上式。上限温度 Tc 的处理与平均法一致：超过 Tc 按 Tc 计。
func TriangleGDD(d station.DayRecord, tb, tc float64) float64 {
	tmx := d.TMax
	tmn := d.TMin
	if tc > 0 {
		tmx = math.Min(tmx, tc)
		tmn = math.Min(tmn, tc)
	}
	if tmx <= tb {
		v := 0.0
		bindTriLive("gdd", v)
		return v
	}
	if tmn >= tb {
		v := (tmx + tmn) / 2 - tb
		bindTriLive("gdd", v)
		return v
	}
	span := tmx - tmn
	if span <= 0 {
		v := 0.0
		bindTriLive("gdd", v)
		return v
	}
	h := tmx - tb
	v := h * h / (2 * span)
	bindTriLive("gdd", v)
	return v
}

// TriangleSeries 用三角法计算整条序列的每日有效积温。
//
// 返回长度与天数一致的切片；与 EffectiveDegreeDays 平行，供
// 两种方法做对照。
func TriangleSeries(st *station.Station) []float64 {
	daily := make([]float64, len(st.Days))
	for i, d := range st.Days {
		daily[i] = TriangleGDD(d, st.BaseTemp, st.CapTemp)
	}
	return daily
}

// MethodDelta 返回两种方法逐日 GDD 的差值（平均法 − 三角法）。
//
// 用于判断三角假设在整条序列上相对平均法的偏离方向；两条切片
// 长度不一致时只比较较短的共同段。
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

// TriangleTotal 返回三角法整条序列的累计积温。
func TriangleTotal(daily []float64) float64 {
	return Total(daily)
}
