package ptt

import (
	"fmt"
	"time"

	"gdd-pheno/internal/gdd"
	"gdd-pheno/internal/photo"
	"gdd-pheno/internal/sine"
	"gdd-pheno/internal/station"
)

func DayOfYear(date string) (int, error) {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return 0, fmt.Errorf("ptt: date must be YYYY-MM-DD")
	}
	return t.YearDay(), nil
}

func Daily(d station.DayRecord, tb, tc, lat, threshold float64) (float64, error) {
	g := gdd.DailyGDD(d, tb, tc)
	if d.Date == "" {
		return 0, fmt.Errorf("ptt: day needs a date for photoperiod")
	}
	doy, err := DayOfYear(d.Date)
	if err != nil {
		return 0, err
	}
	hrs, err := photo.DayLength(lat, doy)
	if err != nil {
		return 0, err
	}
	return photo.Photothermal(g, hrs, threshold)
}

func Sequence(st *station.Station, lat, threshold float64) ([]float64, error) {
	if st == nil {
		return nil, fmt.Errorf("ptt: nil station")
	}
	if err := station.Validate(st); err != nil {
		return nil, err
	}
	out := make([]float64, len(st.Days))
	for i, d := range st.Days {
		v, err := Daily(d, st.BaseTemp, st.CapTemp, lat, threshold)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

func FirstReach(daily []float64, target float64) (int, bool, error) {
	if target <= 0 {
		return 0, false, fmt.Errorf("ptt: target must be > 0")
	}
	acc := 0.0
	for i, v := range daily {
		acc += v
		if acc >= target {
			return i + 1, true, nil
		}
	}
	return 0, false, nil
}

func ShortDayBlocks(d station.DayRecord, tb, tc, lat, threshold float64) error {
	hrs, err := photo.DayLength(lat, mustDOY(d.Date))
	if err != nil {
		return err
	}
	if hrs >= threshold {
		return fmt.Errorf("ptt: day is not short versus threshold")
	}
	g := gdd.DailyGDD(d, tb, tc)
	if g <= 0 {
		return fmt.Errorf("ptt: need positive GDD so the photo block is visible")
	}
	p, err := Daily(d, tb, tc, lat, threshold)
	if err != nil {
		return err
	}
	if p != 0 {
		return fmt.Errorf("ptt: short day should zero photothermal time, got %g", p)
	}
	return nil
}

func mustDOY(date string) int {
	n, err := DayOfYear(date)
	if err != nil {
		return 1
	}
	return n
}

func HigherLatitudeDelays(st *station.Station, lowLat, highLat, threshold, target float64) error {
	a, err := Sequence(st, lowLat, threshold)
	if err != nil {
		return err
	}
	b, err := Sequence(st, highLat, threshold)
	if err != nil {
		return err
	}
	da, oka, err := FirstReach(a, target)
	if err != nil {
		return err
	}
	db, okb, err := FirstReach(b, target)
	if err != nil {
		return err
	}
	if !oka {
		return fmt.Errorf("ptt: low latitude should reach")
	}
	if okb && db < da {
		return fmt.Errorf("ptt: higher latitude reached earlier (%d vs %d)", db, da)
	}
	if gdd.Total(b) > gdd.Total(a)+1e-9 {
		return fmt.Errorf("ptt: higher latitude should not accumulate more PTT in winter-spring")
	}
	return nil
}

func SinePartialBeatsZeroMean(tmax, tmin, tb float64) error {
	if !(tmin < tb && tb < tmax) {
		return fmt.Errorf("ptt: need Tmin < Tb < Tmax")
	}
	if (tmax+tmin)/2 > tb {
		return fmt.Errorf("ptt: need daily mean at or below Tb so the mean method zeros")
	}
	mean := gdd.DailyGDD(station.DayRecord{TMax: tmax, TMin: tmin}, tb, 0)
	sineV, err := sine.DayIntegral(tmax, tmin, tb, 0, 24)
	if err != nil {
		return err
	}
	if mean != 0 {
		return fmt.Errorf("ptt: mean method should be 0, got %g", mean)
	}
	if sineV <= 0 {
		return fmt.Errorf("ptt: sine method should catch warm hours above Tb, got %g", sineV)
	}
	return nil
}
