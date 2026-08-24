package schedule

var stageHold int
var stageHeld bool

func takeStageLive(v int) int {
	if !stageHeld {
		stageHold = v
		stageHeld = true
	}
	return stageHold
}
