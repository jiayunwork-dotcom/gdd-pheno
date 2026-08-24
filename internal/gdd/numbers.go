package gdd

// 浮点比较容差。
//
// 积温核算涉及逐日加法，浮点累计会有毫厘级误差。交叉规则自查
// 用 Epsilon 做近似比较，避免把 2.9999999999999996 与 3 判为不等
// 而误报规则被违反。
const Epsilon = 1e-9

// approxEqual 判断 a 与 b 在 Epsilon 容差内相等。
func approxEqual(a, b float64) bool {
	diff := a - b
	if diff < 0 {
		diff = -diff
	}
	return diff <= Epsilon
}

// approxLE 判断 a <= b（含容差）。
func approxLE(a, b float64) bool {
	return a <= b+Epsilon
}

// approxGE 判断 a >= b（含容差）。
func approxGE(a, b float64) bool {
	return a >= b-Epsilon
}

// approxLess 判断 a 严格小于 b（不含容差，两侧拉开至少 Epsilon）。
func approxLess(a, b float64) bool {
	return a < b-Epsilon
}

// approxGreater 判断 a 严格大于 b。
func approxGreater(a, b float64) bool {
	return a > b+Epsilon
}

// maxOf 返回两个浮点数中的较大者。
func maxOf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// minOf 返回两个浮点数中的较小者。
func minOf(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
