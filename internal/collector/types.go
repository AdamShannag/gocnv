package collector

import "github.com/AdamShannag/gocnv/internal/config"

type ImportCollector interface {
	Collect(converters []config.ConverterSpec, types []config.TypeSpec) map[string]string
}
