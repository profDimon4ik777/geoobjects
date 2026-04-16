package sea

import (
	"fmt"
	"example.com/waterbody"
)

type Sea struct {
	*waterbody.WaterBody
	ocean  string
	frozen bool
	ports  int
}

func NewSea(name string, area float64, country string, depth float64, salinity float64, ocean string) *Sea {
	return &Sea{
		WaterBody: waterbody.NewWaterBody(name, area, country, depth, salinity),
		ocean:     ocean,
		frozen:    false,
		ports:     0,
	}
}

func (s *Sea) GetOcean() string { return s.ocean }
func (s *Sea) GetPorts() int    { return s.ports }

func (s *Sea) Freeze() string {
	s.frozen = true
	return s.GetName() + " замёрзло!"
}

func (s *Sea) AddPort() string {
	s.ports++
	return fmt.Sprintf("Портов теперь: %d", s.ports)
}

func (s *Sea) RemovePort() string {
	if s.ports > 0 {
		s.ports--
		return fmt.Sprintf("Портов осталось: %d", s.ports)
	}
	return "Нет портов"
}

func (s *Sea) Storm() string {
	return "Шторм в " + s.GetName() + "!"
}
