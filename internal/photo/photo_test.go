package photo

import (
	"math"
	"testing"
)

func TestEquinoxAndNHSeason(t *testing.T) {
	eq, err := EquinoxNear12(40)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(eq-12) > 0.4 {
		t.Fatalf("equinox day length %g", eq)
	}
	if err := SummerLongerThanWinter(40); err != nil {
		t.Fatal(err)
	}
	pt, err := Photothermal(10, 10, 12)
	if err != nil {
		t.Fatal(err)
	}
	if pt != 0 {
		t.Fatalf("short day should zero photothermal, %g", pt)
	}
	pt, err = Photothermal(10, 16, 12)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(pt-10.0*16.0/24.0) > 1e-12 {
		t.Fatalf("photothermal %g", pt)
	}
	if err := HigherLatWiderSeason(20, 50); err != nil {
		t.Fatal(err)
	}
	if err := EquatorNearTwelve(); err != nil {
		t.Fatal(err)
	}
}
