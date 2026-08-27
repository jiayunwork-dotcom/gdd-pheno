package gdd

const Epsilon = 1e-9

func approxEqual(a, b float64) bool {
	diff := a - b
	if diff < 0 {
		diff = -diff
	}
	return diff <= Epsilon
}

func approxLE(a, b float64) bool {
	return a <= b+Epsilon
}

func approxGE(a, b float64) bool {
	return a >= b-Epsilon
}

func approxLess(a, b float64) bool {
	return a < b-Epsilon
}

func approxGreater(a, b float64) bool {
	return a > b+Epsilon
}

func maxOf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func minOf(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
