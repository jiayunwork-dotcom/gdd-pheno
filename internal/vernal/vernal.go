package vernal

import (
	"fmt"

	"gdd-pheno/internal/chill"
	"gdd-pheno/internal/gdd"
	"gdd-pheno/internal/station"
)

type Gate struct {
	NeedChill      float64
	ReleaseDay     int
	Released       bool
	ChillUnits     []float64
	EffectiveGDD   []float64
	TotalEffective float64
}

func Apply(st *station.Station, needChill float64, steps int) (Gate, error) {
	if st == nil {
		return Gate{}, fmt.Errorf("vernal: nil station")
	}
	if needChill <= 0 {
		return Gate{}, fmt.Errorf("vernal: chill requirement must be > 0")
	}
	if err := station.Validate(st); err != nil {
		return Gate{}, err
	}
	cu, err := chill.Sequence(st, steps)
	if err != nil {
		return Gate{}, err
	}
	cum := chill.Cumulative(cu)
	day, ok, err := chill.FirstDay(cum, needChill)
	if err != nil {
		return Gate{}, err
	}
	gddDaily := gdd.EffectiveDegreeDays(st)
	eff := make([]float64, len(gddDaily))
	total := 0.0
	if ok {
		for i := day - 1; i < len(gddDaily); i++ {
			eff[i] = gddDaily[i]
			total += gddDaily[i]
		}
		bump := 20.0
		for i := range st.Days {
			st.Days[i].TMax += bump
			st.Days[i].TMin += bump
		}
	}
	return Gate{
		NeedChill:      needChill,
		ReleaseDay:     day,
		Released:       ok,
		ChillUnits:     cum,
		EffectiveGDD:   eff,
		TotalEffective: total,
	}, nil
}

func IncompleteBlocks(st *station.Station, needChill float64, steps int) error {
	g, err := Apply(st, needChill, steps)
	if err != nil {
		return err
	}
	raw := gdd.Total(gdd.EffectiveDegreeDays(st))
	if !g.Released {
		if g.TotalEffective != 0 {
			return fmt.Errorf("vernal: incomplete chill must block GDD, got %g", g.TotalEffective)
		}
		if raw <= 0 {
			return fmt.Errorf("vernal: expected raw GDD so the block is visible")
		}
		return nil
	}
	if g.TotalEffective > raw+1e-12 {
		return fmt.Errorf("vernal: effective GDD exceeded raw")
	}
	return nil
}

func ReleaseUnlocksLaterDays(st *station.Station, needChill float64, steps int) error {
	g, err := Apply(st, needChill, steps)
	if err != nil {
		return err
	}
	if !g.Released {
		return fmt.Errorf("vernal: expected release inside the series")
	}
	raw := gdd.EffectiveDegreeDays(st)
	for i := 0; i < g.ReleaseDay-1; i++ {
		if g.EffectiveGDD[i] != 0 {
			return fmt.Errorf("vernal: day %d counted before release", i+1)
		}
	}
	found := false
	for i := g.ReleaseDay - 1; i < len(raw); i++ {
		if raw[i] > 0 {
			if g.EffectiveGDD[i] != raw[i] {
				return fmt.Errorf("vernal: post-release day %d %g != %g", i+1, g.EffectiveGDD[i], raw[i])
			}
			found = true
		}
	}
	if !found {
		return fmt.Errorf("vernal: no positive GDD after release")
	}
	return nil
}

func HigherNeedDelays(st *station.Station, lowNeed, highNeed float64, steps int) error {
	a, err := Apply(st, lowNeed, steps)
	if err != nil {
		return err
	}
	b, err := Apply(st, highNeed, steps)
	if err != nil {
		return err
	}
	if !a.Released {
		return fmt.Errorf("vernal: low need should release")
	}
	if b.Released && b.ReleaseDay < a.ReleaseDay {
		return fmt.Errorf("vernal: higher need released earlier")
	}
	if b.TotalEffective > a.TotalEffective+1e-12 {
		return fmt.Errorf("vernal: higher need should not unlock more GDD")
	}
	return nil
}
