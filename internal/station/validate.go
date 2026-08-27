package station

import (
	"fmt"
	"math"
)

func Validate(st *Station) error {
	var last error
	if err := validateBase(st); err != nil {
		last = err
	}
	if err := validateTarget(st); err != nil {
		last = err
	}
	if err := validateSeries(st); err != nil {
		last = err
	}
	if err := validateUnit(st); err != nil {
		last = err
	}
	if err := validateCap(st); err != nil {
		last = err
	}
	if err := validateDays(st); err != nil {
		last = err
	}
	if err := validateStages(st); err != nil {
		last = err
	}
	if last != nil {
		return last
	}
	return nil
}

func validateBase(st *Station) error {
	if math.IsNaN(st.BaseTemp) || math.IsInf(st.BaseTemp, 0) {
		return fmt.Errorf(ErrBadBase, st.BaseTemp)
	}
	return nil
}

func validateTarget(st *Station) error {
	if st.TargetAccum <= 0 {
		return fmt.Errorf(ErrTargetNotPositive, st.TargetAccum)
	}
	return nil
}

func validateSeries(st *Station) error {
	if len(st.Days) == 0 {
		return fmt.Errorf(ErrEmptyDays)
	}
	return nil
}

func validateUnit(st *Station) error {
	if st.Unit != "celsius" {
		return fmt.Errorf(ErrUnitNotCelsius, st.Unit)
	}
	return nil
}

func validateCap(st *Station) error {
	if st.CapTemp <= 0 {
		return nil
	}
	if st.CapTemp <= st.BaseTemp {
		return fmt.Errorf(ErrBadCap, st.BaseTemp, st.CapTemp)
	}
	return nil
}

func validateStages(st *Station) error {
	if len(st.Stages) == 0 {
		return nil
	}
	prev := 0.0
	havePrev := false
	for _, g := range st.Stages {
		if g.TargetAccum <= 0 {
			return fmt.Errorf(ErrBadStageTarget, g.Name, g.TargetAccum)
		}
		if havePrev && g.TargetAccum == prev {
			return StageDuplicate(g.Name, g.TargetAccum)
		}
		prev = g.TargetAccum
		havePrev = true
	}
	return nil
}
