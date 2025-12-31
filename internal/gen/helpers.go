package gen

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/AdamShannag/gocnv/internal/config"
)

func typesForConverter(all []config.TypeSpec, conv config.ConverterSpec) []config.TypeSpec {
	if len(conv.Types) > 0 {
		return filterTypes(all, conv.Types, true)
	}
	if len(conv.ExcludeTypes) > 0 {
		return filterTypes(all, conv.ExcludeTypes, false)
	}
	return all
}

func filterTypes(all []config.TypeSpec, names []string, include bool) []config.TypeSpec {
	set := make(map[string]bool)
	for _, n := range names {
		set[n] = true
	}

	var out []config.TypeSpec
	for _, t := range all {
		if (include && set[t.Name]) || (!include && !set[t.Name]) {
			out = append(out, t)
		}
	}
	return out
}

func writeImports(buf *bytes.Buffer, imps map[string]string) {
	if len(imps) == 0 {
		return
	}
	buf.WriteString("import (\n")
	for alias, path := range imps {
		_, err := fmt.Fprintf(buf, "\t%s \"%s\"\n", alias, path)
		if err != nil {
			return
		}
	}
	buf.WriteString(")\n\n")
}

func SanitizeTypeName(goType string) string {
	s := goType
	s = strings.ReplaceAll(s, ".", "_")
	s = strings.ReplaceAll(s, "*", "Ptr")
	s = strings.ReplaceAll(s, "[]", "Slice")
	return s
}
