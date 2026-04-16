module example.com/demo

go 1.23.6

replace example.com/geoobject => ../geoobject

replace example.com/waterbody => ../waterbody

replace example.com/sea => ../sea

require (
	example.com/sea v0.0.0-00010101000000-000000000000
	example.com/waterbody v0.0.0-00010101000000-000000000000
)

require example.com/geoobject v0.0.0-00010101000000-000000000000 // indirect
