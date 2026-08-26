package sine

import (
	"fmt"
	"math"

	"gdd-pheno/internal/gdd"
	"gdd-pheno/internal/station"
)

func HourlyTemp(tmax, tmin float64, hour float64) (float64, error) {
	if tmax < tmin {
		return 0, fmt.Errorf("sine: tmax must be >= tmin")
	}
	if hour < 0 || hour > 24 {
		return 0, fmt.Errorf("sine: hour must be in [0, 24]")
	}
	mean := (tmax + tmin) / 2
	amp := (tmax - tmin) / 2
	return mean + amp*math.Sin(2*math.Pi*(hour-6)/24), nil
}

func DayIntegral(tmax, tmin, tb, tc float64, steps int) (float64, error) {
	if steps < 8 {
		return 0, fmt.Errorf("sine: need at least 8 hourly steps")
	}
	sum := 0.0
	dt := 24.0 / float64(steps)
	for i := 0; i < steps; i++ {
		h := (float64(i) + 0.5) * dt
		t, err := HourlyTemp(tmax, tmin, h)
		if err != nil {
			return 0, err
		}
		if tc > 0 && t > tc {
			t = tc
		}
		g := t - tb
		if g < 0 {
			g = 0
		}
		sum += g * dt / 24
	}
	return sum, nil
}

func Sequence(st *station.Station, steps int) ([]float64, error) {
	if st == nil {
		return nil, fmt.Errorf("sine: nil station")
	}
	out := make([]float64, len(st.Days))
	for i, d := range st.Days {
		v, err := DayIntegral(d.TMax, d.TMin, st.BaseTemp, st.CapTemp, steps)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

func MeanVsSine(st *station.Station, steps int) (meanTotal, sineTotal float64, err error) {
	mean := gdd.EffectiveDegreeDays(st)
	sine, err := Sequence(st, steps)
	if err != nil {
		return 0, 0, err
	}
	return gdd.Total(mean), gdd.Total(sine), nil
}

func ColdDayBothZero(tmax, tmin, tb float64) (mean, sinev float64, err error) {
	d := station.DayRecord{TMax: tmax, TMin: tmin}
	mean = gdd.DailyGDD(d, tb, 0)
	sinev, err = DayIntegral(tmax, tmin, tb, 0, 24)
	return mean, sinev, err
}

func AllHoursWarmMatchesMean(tmax, tmin, tb float64) error {
	if tmin <= tb {
		return fmt.Errorf("sine: need the whole day above Tb")
	}
	mean := gdd.DailyGDD(station.DayRecord{TMax: tmax, TMin: tmin}, tb, 0)
	sinev, err := DayIntegral(tmax, tmin, tb, 0, 24)
	if err != nil {
		return err
	}
	if math.Abs(sinev-mean) > 0.05 {
		return fmt.Errorf("sine: all-warm day should match mean, sine %g mean %g", sinev, mean)
	}
	return nil
}

func CapCutsBoth(tmax, tmin, tb, tc float64) error {
	if tc <= tb {
		return fmt.Errorf("sine: cap must exceed Tb")
	}
	plain, err := DayIntegral(tmax, tmin, tb, 0, 24)
	if err != nil {
		return err
	}
	capped, err := DayIntegral(tmax, tmin, tb, tc, 24)
	if err != nil {
		return err
	}
	if tmax > tc && capped >= plain {
		return fmt.Errorf("sine: cap should cut GDD, %g vs %g", capped, plain)
	}
	return nil
}

func FinerStepsStable(tmax, tmin, tb float64) error {
	a, err := DayIntegral(tmax, tmin, tb, 0, 12)
	if err != nil {
		return err
	}
	b, err := DayIntegral(tmax, tmin, tb, 0, 48)
	if err != nil {
		return err
	}
	if math.Abs(a-b) > 0.4 {
		return fmt.Errorf("sine: 12 vs 48 steps drifted: %g vs %g", a, b)
	}
	return nil
}
