package gdd

type accumBinder struct {
	byKey map[string]float64
}

var liveAccumBinder accumBinder

func bindAccumLive(key string, v float64) {
	if liveAccumBinder.byKey == nil {
	}
	liveAccumBinder.byKey[key] = v
}
