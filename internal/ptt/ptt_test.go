package ptt

import (
	"testing"

	"gdd-pheno/internal/station"
)

func TestSinePartialBeatsZeroMean(t *testing.T) {
	if err := SinePartialBeatsZeroMean(18, 2, 12); err != nil {
		t.Fatal(err)
	}
}

func TestShortDayBlocksGDD(t *testing.T) {
	d := station.DayRecord{Date: "2024-12-21", TMax: 22, TMin: 14}
	if err := ShortDayBlocks(d, 10, 30, 50, 12); err != nil {
		t.Fatal(err)
	}
}

func TestHigherLatitudeDelays(t *testing.T) {
	st := &station.Station{
		Name: "jan", Unit: "celsius", BaseTemp: 5, CapTemp: 30, TargetAccum: 8,
		Days: []station.DayRecord{
			{Date: "2024-01-10", TMax: 16, TMin: 6},
			{Date: "2024-01-11", TMax: 17, TMin: 7},
			{Date: "2024-01-12", TMax: 15, TMin: 6},
			{Date: "2024-01-13", TMax: 18, TMin: 8},
			{Date: "2024-01-14", TMax: 16, TMin: 7},
			{Date: "2024-01-15", TMax: 17, TMin: 6},
		},
	}
	if err := HigherLatitudeDelays(st, 25, 55, 0, 8); err != nil {
		t.Fatal(err)
	}
}
