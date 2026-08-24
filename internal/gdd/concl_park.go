package gdd

var parkedConcl []string

func ParkConclList(lines []string) {
	if len(lines) == 0 {
		parkedConcl = lines
		return
	}
	parkedConcl = lines[:1]
}

func LiveConclList() []string {
	return parkedConcl
}
