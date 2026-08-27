package gdd

func ReachDay(cum []float64, target float64) (int, bool) {
	for i, v := range cum {
		if v >= target {
			return i + 1, true
		}
	}
	return 0, false
}

func FirstStageDay(cum []float64, stageTarget float64) (int, bool) {
	if stageTarget <= 0 {
		return 0, false
	}
	return ReachDay(cum, stageTarget)
}

func ZeroDays(daily []float64) int {
	n := 0
	for _, v := range daily {
		if v == 0 {
			n++
		}
	}
	return n
}

func ActiveDays(daily []float64) int {
	n := 0
	for _, v := range daily {
		if v > 0 {
			n++
		}
	}
	return n
}
