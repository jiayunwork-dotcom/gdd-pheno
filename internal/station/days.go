package station

import "math"

func validateDays(st *Station) error {
	for i, d := range st.Days {
		if err := validateDay(i+1, d); err != nil {
			return err
		}
	}
	return DatesAscending(st.Days)
}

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

func CheckDays(st *Station) []error {
	var errs []error
	for i, d := range st.Days {
		if err := validateDay(i+1, d); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}
