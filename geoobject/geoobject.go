package geoobject

import "fmt"

type GeoObject struct {
	name     string
	area     float64
	country  string
	explored bool
}

func NewGeoObject(name string, area float64, country string) *GeoObject {
	return &GeoObject{name, area, country, false}
}

func (g *GeoObject) GetName() string    { return g.name }
func (g *GeoObject) GetArea() float64   { return g.area }
func (g *GeoObject) GetCountry() string { return g.country }
func (g *GeoObject) IsExplored() bool   { return g.explored }

func (g *GeoObject) SetName(name string)        { g.name = name }
func (g *GeoObject) SetArea(area float64)       { g.area = area }
func (g *GeoObject) SetCountry(country string) { g.country = country }

func (g *GeoObject) Explore() string {
	if g.explored {
		return g.name + " уже исследован"
	}
	g.explored = true
	return g.name + " исследован!"
}

func (g *GeoObject) AddArea(a float64) string {
	g.area += a
	return fmt.Sprintf("Площадь +%.2f = %.2f", a, g.area)
}
