package tags

type Options struct {
	A int    `json:"a,omitempty"`
	B int    `json:"b,omitzero"`
	C int    `json:"c"`
	D string `ts:"type=Record<string, number>,readonly"`
	E string `ts:"optional,required"`
	F string `ts:"-"`
	G string `json:"g,bar"`
}
