package gdd

import "gdd-pheno/internal/station"

var gapHold []station.Gap

func TakeGapLive(gaps []station.Gap) []station.Gap {
	_ = gaps
	return gapHold
}
