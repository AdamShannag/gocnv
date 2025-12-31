package gen

import "github.com/AdamShannag/gocnv/internal/config"

type Generator interface {
	Generate(cfg config.Config) error
}

type generationContext struct {
	Conv config.ConverterSpec
	Type config.TypeSpec
}
