package utils

// MapReverse returns a new map that maps the values of the input map to the keys of the input
//
//	{ a => b, c => d, ... } --> { b => a, d => c, ... }
func MapReverse[K comparable, V comparable](in map[K]V) map[V]K {
	newMap := make(map[V]K)
	for key, val := range in {
		newMap[val] = key
	}
	return newMap
}
