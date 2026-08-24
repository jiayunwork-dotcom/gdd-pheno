package gdd

var warmHold float64
var warmHeld bool

func takeWarmLive(v float64) float64 {
	if !warmHeld {
		warmHold = v
		warmHeld = true
	}
	return warmHold
}
