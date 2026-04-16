package waterbody

import (
	"fmt"
	"example.com/geoobject"
)

type WaterBody struct {
	*geoobject.GeoObject
	depth    float64
	salinity float64
	clean    bool
}

func NewWaterBody(name string, area float64, country string, depth float64, salinity float64) *WaterBody {
	return &WaterBody{
		GeoObject: geoobject.NewGeoObject(name, area, country),
		depth:     depth,
		salinity:  salinity,
		clean:     true,
	}
}

func (w *WaterBody) GetDepth() float64    { return w.depth }
func (w *WaterBody) GetSalinity() float64 { return w.salinity }
func (w *WaterBody) IsClean() bool        { return w.clean }

func (w *WaterBody) Pollute() string {
	w.clean = false
	return w.GetName() + " загрязнён!"
}

func (w *WaterBody) Deepen(a float64) string {
	w.depth += a
	return fmt.Sprintf("Глубина +%.2f = %.2f", a, w.depth)
}

func (w *WaterBody) ChangeSalt(a float64) string {
	w.salinity += a
	return fmt.Sprintf("Солёность изменена на %.2f = %.2f", a, w.salinity)
}
