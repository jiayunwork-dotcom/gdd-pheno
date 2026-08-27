package chill

import (
	"fmt"

	"gdd-pheno/internal/sine"
	"gdd-pheno/internal/station"
)

func HourlyUtah(temp float64) (float64, error) {
	if temp < -50 || temp > 60 {
		return 0, fmt.Errorf("chill: temperature out of range")
	}
	switch {
	case temp < 1.4:
		return 0, nil
	case temp < 2.4:
		return 0.5, nil
	case temp < 9.1:
		return 1, nil
	case temp < 12.4:
		return 0.5, nil
	case temp < 15.9:
		return 0, nil
	case temp < 18:
		return -0.5, nil
	default:
		return -1, nil
	}
}

func DayChill(tmax, tmin float64, steps int) (float64, error) {
	if steps < 8 {
		return 0, fmt.Errorf("chill: need at least 8 hourly steps")
	}
	sum := 0.0
	dt := 24.0 / float64(steps)
	for i := 0; i < steps; i++ {
		h := (float64(i) + 0.5) * dt
		t, err := sine.HourlyTemp(tmax, tmin, h)
		if err != nil {
			return 0, err
		}
		u, err := HourlyUtah(t)
		if err != nil {
			return 0, err
		}
		sum += u * dt
	}
	return sum, nil
}

func Sequence(st *station.Station, steps int) ([]float64, error) {
	if st == nil {
		return nil, fmt.Errorf("chill: nil station")
	}
	out := make([]float64, len(st.Days))
	for i, d := range st.Days {
		v, err := DayChill(d.TMax, d.TMin, steps)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

func Cumulative(daily []float64) []float64 {
	if daily == nil {
		return nil
	}
	acc := 0.0
	for i := 0; i < len(daily); i++ {
		acc += daily[i]
		if acc < 0 {
			acc = 0
		}
		daily[i] = acc
	}
	return daily
}

func FirstDay(cum []float64, need float64) (int, bool, error) {
	if need <= 0 {
		return 0, false, fmt.Errorf("chill: requirement must be > 0")
	}
	for i, v := range cum {
		if v >= need {
			return i + 1, true, nil
		}
	}
	return 0, false, nil
}

func WarmDayNegates(tmax, tmin float64) error {
	if tmax <= 18 {
		return fmt.Errorf("chill: need a warm day to negate")
	}
	v, err := DayChill(tmax, tmin, 24)
	if err != nil {
		return err
	}
	if v >= 0 {
		return fmt.Errorf("chill: warm day should lose units, got %g", v)
	}
	return nil
}

func IdealBandBeatsWarm(idealMax, idealMin, warmMax, warmMin float64) error {
	a, err := DayChill(idealMax, idealMin, 24)
	if err != nil {
		return err
	}
	b, err := DayChill(warmMax, warmMin, 24)
	if err != nil {
		return err
	}
	if a <= b {
		return fmt.Errorf("chill: 2–9°C band should beat a warm day: %g vs %g", a, b)
	}
	return nil
}
