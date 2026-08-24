package gdd

// ReachDay 返回累计序列首次达到或超过目标的日序号（1 起始）。
//
// cum 是逐日累计积温序列（严格单调不减），target 必须大于 0。
// 返回的第二个值为是否找到达标日；序列耗尽仍未达到时返回
// (0, false)。调用方须自行保证 target > 0。
func ReachDay(cum []float64, target float64) (int, bool) {
	for i, v := range cum {
		if v >= target {
			return i + 1, true
		}
	}
	return 0, false
}

// FirstStageDay 返回给定阶段目标对应的达标日。
//
// 阶段目标一般按升序排列；本函数对任意正目标都能工作，但调用方
// 应当保证目标之间的次序，否则可能跳过更早的阶段。未达到返回
// (0, false)。
func FirstStageDay(cum []float64, stageTarget float64) (int, bool) {
	if stageTarget <= 0 {
		return 0, false
	}
	return ReachDay(cum, stageTarget)
}

// ZeroDays 返回 GDD 序列中贡献为 0 的天数。
//
// 这些日子日平均温度低于或等于基底温度，对累计积温没有贡献。
func ZeroDays(daily []float64) int {
	n := 0
	for _, v := range daily {
		if v == 0 {
			n++
		}
	}
	return n
}

// ActiveDays 返回 GDD 序列中贡献为正的天数。
func ActiveDays(daily []float64) int {
	n := 0
	for _, v := range daily {
		if v > 0 {
			n++
		}
	}
	return n
}
