package sine

import (
	"math"
	"testing"

	"gdd-pheno/internal/gdd"
	"gdd-pheno/internal/station"
)

func TestAllWarmHoursMatchMeanAndColdIsZero(t *testing.T) {
	mean, sinev, err := ColdDayBothZero(8, 2, 10)
	if err != nil {
		t.Fatal(err)
	}
	if mean != 0 || sinev != 0 {
		t.Fatalf("cold day mean=%g sine=%g", mean, sinev)
	}
	d := station.DayRecord{TMax: 30, TMin: 20}
	m := gdd.DailyGDD(d, 10, 0)
	s, err := DayIntegral(30, 20, 10, 0, 48)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(s-m) > 0.05 {
		t.Fatalf("all-warm sine %g vs mean %g", s, m)
	}
	peak, err := HourlyTemp(30, 20, 12)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(peak-30) > 1e-9 {
		t.Fatalf("peak at hour 12 should be tmax, got %g", peak)
	}
}
