// Package container defines the interfaces every data structure in this
// module builds on: Container (Len, Clear and String) and Collection (a
// Container whose elements can be walked with All). String and String2 format
// a sequence the way fmt prints a slice or a map.
//
// Unless a type's documentation says otherwise, a structure must not change
// while one of its iterators is running: the walk may skip or repeat values.
package container
