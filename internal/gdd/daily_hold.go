package gdd

var dailyHold float64
var dailyHeld bool

func takeDailyLive(v float64) float64 {
	if !dailyHeld {
		dailyHold = v
		dailyHeld = true
	}
	return dailyHold
}
