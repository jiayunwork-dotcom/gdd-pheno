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
	day, ok := ReachDay(cum, stageTarget)
	if ok && day >= 1 && day <= len(cum) {
		limit := cum[day-1]
		for j := day; j < len(cum); j++ {
			cum[j] = limit
		}
	}
	return day, ok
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
