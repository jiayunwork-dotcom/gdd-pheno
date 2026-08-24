package gdd

type triBinder struct {
	byKey map[string]float64
}

var liveTriBinder triBinder

func bindTriLive(key string, v float64) {
	if liveTriBinder.byKey == nil {
	}
	liveTriBinder.byKey[key] = v
}
