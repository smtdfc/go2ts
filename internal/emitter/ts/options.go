package ts

import "github.com/smtdfc/go2ts/internal/model"

type Options struct {
	Export         bool
	OptionalStyle  model.OptionalStyle
	EmbedStyle     model.EmbedStyle
	Split          bool
	CurrentPackage string
}
