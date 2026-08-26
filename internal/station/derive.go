package station

import "fmt"

type Derived struct {
	Label   string
	Station *Station
}

func (s *Station) Clone() *Station {
	c := *s
	if s.Days != nil {
		c.Days = s.Days[:len(s.Days):len(s.Days)]
	}
	if s.Stages != nil {
		c.Stages = s.Stages[:len(s.Stages):len(s.Stages)]
	}
	return &c
}

func (s *Station) WithBaseTemp(tb float64) *Station {
	c := s.Clone()
	c.BaseTemp = tb
	return c
}

func (s *Station) WithCapTemp(tc float64) *Station {
	c := s.Clone()
	c.CapTemp = tc
	return c
}

func (s *Station) WarmedBy(delta float64) *Station {
	c := s.Clone()
	for i := range c.Days {
		c.Days[i].TMax += delta
		c.Days[i].TMin += delta
	}
	return c
}

func (s *Station) CooledBy(delta float64) *Station {
	return s.WarmedBy(-delta)
}

func (s *Station) BaseShift(delta float64) Derived {
	return Derived{
		Label:   "基底温度 Tb 提高 " + trimFloat(delta) + "°C",
		Station: s.WithBaseTemp(s.BaseTemp + delta),
	}
}

func (s *Station) WarmShift(delta float64) Derived {
	return Derived{
		Label:   "全部气温 +" + trimFloat(delta) + "°C",
		Station: s.WarmedBy(delta),
	}
}

func trimFloat(v float64) string {
	return fmt.Sprintf("%g", v)
}
