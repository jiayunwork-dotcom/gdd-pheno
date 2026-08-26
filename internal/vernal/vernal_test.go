package vernal

import (
	"testing"

	"gdd-pheno/internal/station"
)

func winterThenWarm() *station.Station {
	days := make([]station.DayRecord, 0, 20)
	for i := 0; i < 10; i++ {
		days = append(days, station.DayRecord{
			Date: "2024-01-0" + string(rune('1'+i)),
			TMax: 8, TMin: 2,
		})
	}
	days = []station.DayRecord{
		{Date: "2024-01-01", TMax: 8, TMin: 2},
		{Date: "2024-01-02", TMax: 7, TMin: 1},
		{Date: "2024-01-03", TMax: 9, TMin: 3},
		{Date: "2024-01-04", TMax: 8, TMin: 2},
		{Date: "2024-01-05", TMax: 6, TMin: 1},
		{Date: "2024-01-06", TMax: 18, TMin: 10},
		{Date: "2024-01-07", TMax: 20, TMin: 12},
		{Date: "2024-01-08", TMax: 22, TMin: 11},
	}
	return &station.Station{
		Name: "gate", Unit: "celsius", BaseTemp: 10, CapTemp: 30, TargetAccum: 20, Days: days,
	}
}

func TestVernalIncompleteBlocksPTT(t *testing.T) {
	st := winterThenWarm()
	if err := IncompleteBlocks(st, 5000, 24); err != nil {
		t.Fatal(err)
	}
}

func TestReleaseUnlocksLaterDays(t *testing.T) {
	st := winterThenWarm()
	if err := ReleaseUnlocksLaterDays(st, 20, 24); err != nil {
		t.Fatal(err)
	}
	if err := HigherNeedDelays(st, 20, 80, 24); err != nil {
		t.Fatal(err)
	}
}
