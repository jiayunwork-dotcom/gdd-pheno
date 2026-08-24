package station

import "math"

// validateDays 逐日校验气温记录。
//
// 每天必须满足：tmax 与 tmin 都是有限数值，且 tmax 不小于 tmin。
// 任何一天违规都会以第 N 天（1 起始）的形式报告，方便用户定位
// 到具体日期。校验失败返回第一个违规日。
func validateDays(st *Station) error {
	for i, d := range st.Days {
		if err := validateDay(i+1, d); err != nil {
			return err
		}
	}
	return DatesAscending(st.Days)
}

// validateDay 校验单日记录并返回带天序号的错误。
func validateDay(index int, d DayRecord) error {
	if math.IsNaN(d.TMax) || math.IsInf(d.TMax, 0) ||
		math.IsNaN(d.TMin) || math.IsInf(d.TMin, 0) {
		return DayNonFinite(index, d.TMax, d.TMin)
	}
	if d.TMax < d.TMin {
		return DayTmaxBelowTmin(index, d.TMax, d.TMin)
	}
	return nil
}

// CheckDays 返回逐日校验的完整错误列表（而非只返回第一个）。
//
// 供需要一次看全所有违规日的场景使用；Validate 内部仍用首个错误。
func CheckDays(st *Station) []error {
	var errs []error
	for i, d := range st.Days {
		if err := validateDay(i+1, d); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}
