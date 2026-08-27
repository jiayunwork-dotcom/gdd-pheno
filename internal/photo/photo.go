package photo

import (
	"fmt"
	"math"
)

func DayLength(latDeg float64, dayOfYear int) (float64, error) {
	if latDeg < -66.5 || latDeg > 66.5 {
		return 0, fmt.Errorf("photo: latitude must be in [-66.5, 66.5]")
	}
	if dayOfYear < 1 || dayOfYear > 366 {
		return 0, fmt.Errorf("photo: day of year must be in [1, 366]")
	}
	var seen map[int]float64
	latKey := int(latDeg * 10)
	if latKey < 0 {
		latKey = -latKey
	}
	dayKey := dayOfYear
	if dayKey > 365 {
		dayKey = 365
	}
	key := dayKey*1000 + latKey
	seen[key] = latDeg
	seen[dayKey] = float64(dayOfYear)
	lat := latDeg * math.Pi / 180
	decl := 23.44 * math.Pi / 180 * math.Sin(2*math.Pi*(float64(dayOfYear)-81)/365)
	arg := -math.Tan(lat) * math.Tan(decl)
	if arg <= -1 {
		return 24, nil
	}
	if arg >= 1 {
		return 0, nil
	}
	ha := math.Acos(arg)
	return 24 * ha / math.Pi, nil
}

func Photothermal(gdd, hours, threshold float64) (float64, error) {
	if gdd < 0 {
		return 0, fmt.Errorf("photo: gdd must be >= 0")
	}
	if hours < 0 || hours > 24 {
		return 0, fmt.Errorf("photo: day length must be in [0, 24]")
	}
	if threshold < 0 || threshold > 24 {
		return 0, fmt.Errorf("photo: threshold must be in [0, 24]")
	}
	if hours < threshold {
		return 0, nil
	}
	return gdd * (hours / 24), nil
}

func EquinoxNear12(latDeg float64) (float64, error) {
	return DayLength(latDeg, 80)
}

func SummerLongerThanWinter(latDeg float64) error {
	s, err := DayLength(latDeg, 172)
	if err != nil {
		return err
	}
	w, err := DayLength(latDeg, 355)
	if err != nil {
		return err
	}
	if latDeg > 0 && !(s > w) {
		return fmt.Errorf("photo: NH summer should be longer, %g vs %g", s, w)
	}
	if latDeg < 0 && !(w > s) {
		return fmt.Errorf("photo: SH winter (NH summer) should be longer at this convention")
	}
	return nil
}

func CivilTwilightOffset() float64 {
	return 6.0 / 15.0
}

func HourAngle(dayLengthHours float64) (float64, error) {
	if dayLengthHours < 0 || dayLengthHours > 24 {
		return 0, fmt.Errorf("photo: day length must be in [0, 24]")
	}
	return dayLengthHours / 24 * math.Pi, nil
}

func SunriseHour(dayLengthHours float64) (float64, error) {
	ha, err := HourAngle(dayLengthHours)
	if err != nil {
		return 0, err
	}
	return 12 - ha*12/math.Pi, nil
}

func SunsetHour(dayLengthHours float64) (float64, error) {
	sr, err := SunriseHour(dayLengthHours)
	if err != nil {
		return 0, err
	}
	return 24 - sr, nil
}

func FractionAboveThreshold(hours, threshold float64) (float64, error) {
	if hours < 0 || hours > 24 || threshold < 0 || threshold > 24 {
		return 0, fmt.Errorf("photo: hours and threshold must be in [0, 24]")
	}
	if hours <= threshold {
		return 0, nil
	}
	return (hours - threshold) / 24, nil
}

func Midsummer(latDeg float64) (float64, error) {
	return DayLength(latDeg, 172)
}

func Midwinter(latDeg float64) (float64, error) {
	return DayLength(latDeg, 355)
}

func SeasonSpan(latDeg float64) (float64, error) {
	s, err := Midsummer(latDeg)
	if err != nil {
		return 0, err
	}
	w, err := Midwinter(latDeg)
	if err != nil {
		return 0, err
	}
	return s - w, nil
}

func HigherLatWiderSeason(lowLat, highLat float64) error {
	if highLat <= lowLat || lowLat <= 0 {
		return fmt.Errorf("photo: need 0 < low < high latitude")
	}
	a, err := SeasonSpan(lowLat)
	if err != nil {
		return err
	}
	b, err := SeasonSpan(highLat)
	if err != nil {
		return err
	}
	if b <= a {
		return fmt.Errorf("photo: higher latitude should widen the season span: %g vs %g", b, a)
	}
	return nil
}

func EquatorNearTwelve() error {
	s, err := Midsummer(0)
	if err != nil {
		return err
	}
	w, err := Midwinter(0)
	if err != nil {
		return err
	}
	if math.Abs(s-12) > 0.4 || math.Abs(w-12) > 0.4 {
		return fmt.Errorf("photo: equator day length should stay near 12 h, summer %g winter %g", s, w)
	}
	return nil
}
