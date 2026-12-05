package unsupported

type Bad struct {
	Channel   chan int
	Callback  func()
	FuncField func(int) string
	Ptr       *Bad
}
