package collector

import (
	"path/filepath"

	"github.com/AdamShannag/gocnv/internal/config"
)

type DefaultImportCollector struct{}

func NewDefaultImportCollector() *DefaultImportCollector {
	return &DefaultImportCollector{}
}

func (d *DefaultImportCollector) Collect(convs []config.ConverterSpec, types []config.TypeSpec) map[string]string {
	imps := make(map[string]string)

	for _, c := range convs {
		if c.Package != "" && c.Import != "" {
			imps[c.Package] = c.Import
		}
	}

	for _, t := range types {
		if t.Import != "" {
			alias := filepath.Base(t.Import)
			if _, ok := imps[alias]; !ok {
				imps[alias] = t.Import
			}
		}
	}

	return imps
}
