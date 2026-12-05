package embedded

type Base struct {
	ID   int    `json:"id"`
	Mode string `json:"mode"`
}

type Child struct {
	Base
	Name string `json:"name"`
}

type Conflict struct {
	Base
	ID string `json:"id"`
}

type Tagged struct {
	B Base `json:"base"`
}
