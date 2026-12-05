package unions

type Number interface{ ~int | ~float64 | ~string }

type Mixed struct {
	N Number
}

type Methods interface {
	Run()
}
