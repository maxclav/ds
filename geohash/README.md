# Geohash

Name latitude-longitude cells with short strings and find the points near a
location on the Earth, such as drivers within 2 km of a rider.

- `Encode`, `Decode`, `Bounds`: a point to its cell's geohash and back, as a
  center with error margins or as a `Box`.
- `Neighbors`: the 8 cells around a cell; longitude wraps at the antimeridian,
  and a cell next to a pole has 5.
- `Distance`: great-circle distance in meters (haversine).
- `Cover`: every cell a circle can touch, for any radius, across the
  antimeridian and around the poles.
- `Index`: points bucketed by geohash; `Nearby` reads the cover, then keeps
  the points within the radius, nearest first.

```go
import (
	"fmt"

	"github.com/maxclav/ds/geohash"
)

fmt.Println(geohash.Encode(42.6, -5.6, 5)) // ezs42

drivers := geohash.NewIndex[string](5)
drivers.Add(48.8683, 2.3522, "B")
for _, hit := range drivers.Nearby(48.8566, 2.3522, 2000) {
	fmt.Printf("%s %.0f m\n", hit.Value, hit.Meters) // B 1301 m
}
```

A shared prefix is not a radius query: two points 22 m apart across the
equator, `s0p058` and `kpzpgx`, share none. Pick an `Index` precision whose
cells are about as large as a typical radius (precision 5: about 4.9 km tall,
6: 610 m, 7: 150 m). Coordinates are in degrees, latitude first.
[More examples](example_test.go).

The standard library has no geo package. For tighter coverings of any region,
see S2 ([github.com/golang/geo/s2](https://pkg.go.dev/github.com/golang/geo/s2)).
