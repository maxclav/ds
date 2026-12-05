package geohash

import (
	"fmt"
	"slices"
)

func ExampleEncode() {
	fmt.Println(Encode(42.6, -5.6, 5)) // Wikipedia's example
	fmt.Println(Encode(42.6, -5.6, 3)) // a prefix names a larger cell around it
	// Output:
	// ezs42
	// ezs
}

func ExampleDecode() {
	lat, lon, latErr, lonErr := Decode("ezs42")
	fmt.Printf("%.3f +- %.3f, %.3f +- %.3f\n", lat, latErr, lon, lonErr)
	// Output: 42.605 +- 0.022, -5.603 +- 0.022
}

func ExampleBounds() {
	fmt.Printf("%+v\n", Bounds("u09tv"))
	// Output: {MinLat:48.8232421875 MinLon:2.3291015625 MaxLat:48.8671875 MaxLon:2.373046875}
}

func ExampleNeighbors() {
	n := Neighbors("u09tv")
	fmt.Println(n[0:3])
	fmt.Println(n[3], "u09tv", n[4])
	fmt.Println(n[5:8])
	// The top row of cells meets the north pole: no row beyond it.
	fmt.Println(Neighbors("z")) // wraps from longitude 180 to -180
	// Output:
	// [u09wh u09wj u09wn]
	// u09tu u09tv u09ty
	// [u09ts u09tt u09tw]
	// [y b w x 8]
}

func ExampleDistance() {
	km := Distance(48.8566, 2.3522, 51.5074, -0.1278) / 1000 // Paris to London
	fmt.Printf("%.1f km\n", km)
	// Output: 343.6 km
}

func ExampleCover() {
	// A 2 km circle in Paris touches 6 cells of precision 5, where the 3 by
	// 3 block around its cell reads 9. At precision 6, whose cells are
	// smaller than the radius, that block would miss points; Cover would not.
	fmt.Println(slices.Collect(Cover(48.8566, 2.3522, 2000, 5)))
	// Across the antimeridian, the cover continues on the other side: each
	// row goes west to east, from longitude 180 on to -180.
	fmt.Println(slices.Collect(Cover(0, 179.99, 5000, 4)))
	// Output:
	// [u09tu u09tv u09ty u09wh u09wj u09wn]
	// [rzzz 2pbp xbpb 8000]
}

func ExampleIndex_Nearby() {
	// Drivers around a rider in Paris.
	drivers := NewIndex[string](5)
	drivers.Add(48.8395, 2.3522, "A") // 1.9 km south, in the rider's cell
	drivers.Add(48.8683, 2.3522, "B") // 1.3 km north, in the next cell
	drivers.Add(48.8566, 2.3864, "C") // 2.5 km east
	drivers.Add(48.8566, 2.2429, "D") // 8 km west
	for _, hit := range drivers.Nearby(48.8566, 2.3522, 2000) {
		fmt.Printf("%s %.2f km\n", hit.Value, hit.Meters/1000)
	}
	fmt.Println(drivers)
	// Output:
	// B 1.30 km
	// A 1.90 km
	// Index{precision: 5, points: 4, cells: 4}
}

func ExampleIndex_Remove() {
	drivers := NewIndex[string](6)
	drivers.Add(48.8683, 2.3522, "B")
	// A driver moves: remove it at its old position, add it at the new one.
	fmt.Println(drivers.Remove(48.8683, 2.3522, "B"))
	drivers.Add(48.8600, 2.3522, "B")
	fmt.Println(drivers.Remove(48.8683, 2.3522, "B"), drivers.Len())
	// Output:
	// true
	// false 1
}
