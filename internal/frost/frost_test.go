package frost

import (
	"testing"

	"gdd-pheno/internal/station"
)

func TestFrostZerosPreseason(t *testing.T) {
	st := &station.Station{
		Name: "spring", Unit: "celsius", BaseTemp: 8, CapTemp: 30, TargetAccum: 40,
		Days: []station.DayRecord{
			{Date: "2024-03-28", TMax: 14, TMin: -2},
			{Date: "2024-03-29", TMax: 16, TMin: 4},
			{Date: "2024-03-30", TMax: 12, TMin: -1},
			{Date: "2024-03-31", TMax: 18, TMin: 6},
			{Date: "2024-04-01", TMax: 20, TMin: 8},
		},
	}
	if err := FrostZerosPreseason(st, 0); err != nil {
		t.Fatal(err)
	}
	if err := MoreSevereMoreDays(st); err != nil {
		t.Fatal(err)
	}
	if err := GatedTotalAtMostRaw(st, 0); err != nil {
		t.Fatal(err)
	}
}
