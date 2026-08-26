package chill

import "testing"

func TestIdealBandBeatsWarm(t *testing.T) {
	if err := IdealBandBeatsWarm(8, 4, 28, 20); err != nil {
		t.Fatal(err)
	}
	if err := WarmDayNegates(30, 22); err != nil {
		t.Fatal(err)
	}
}
