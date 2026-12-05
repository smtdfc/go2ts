package generics

type T interface{ ~int | ~float64 }

type Keyed[K comparable, V any] struct {
	Items map[K]V
	First T
}

type Page[Item any] struct {
	Items []Item
	Total int
}

type Pair struct {
	G Page[string]
	K Keyed[int, bool]
}
