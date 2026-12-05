// Package geohash implements geohash cells (Niemeyer 2008) and Index, a small
// nearby-search index built on them.
//
// A geohash names a latitude-longitude rectangle. It splits the longitude
// range [-180, 180] and the latitude range [-90, 90] in halves again and
// again, alternating longitude and latitude, and writes the bits 5 at a time
// in base32: Encode(42.6, -5.6, 5) is "ezs42". The bits interleave a column
// index and a row index, a Z-order (Morton 1966) curve, so a hash is a prefix
// of the hash of every point inside its cell, but two close points on either
// side of a cell edge can share no prefix at all. A prefix match is therefore
// never a radius query: Cover lists every cell a circle can touch, and
// Distance decides.
//
// All coordinates are in degrees, latitude first.
package geohash
