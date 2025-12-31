package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/AdamShannag/gocnv/internal/collector"
	"github.com/AdamShannag/gocnv/internal/config"
	"github.com/AdamShannag/gocnv/internal/gen"
	"github.com/AdamShannag/gocnv/internal/template"
	"github.com/AdamShannag/gocnv/internal/writer"
)

func main() {
	configPath := flag.String("c", "", "path to converter YAML config")
	flag.Parse()

	if *configPath == "" {
		fail("error: -c is required")
	}

	cfg := config.LoadConfig(*configPath)

	if err := os.MkdirAll(cfg.Dir, 0755); err != nil {
		fail("failed to create output dir: %v", err)
	}

	templateEngine := template.NewTextEngine()
	importCollector := collector.NewDefaultImportCollector()
	fileWriter := writer.NewDiskFileWriter()
	generator := gen.NewDefaultGenerator(templateEngine, importCollector, fileWriter)

	for name, body := range cfg.Templates {
		if err := templateEngine.Compile(name, body); err != nil {
			fail("failed to compile template %q: %v", name, err)
		}
	}

	if err := generator.Generate(cfg); err != nil {
		fail("generation failed: %v", err)
	}
}

func fail(format string, args ...any) {
	fmt.Printf("gocnv: "+format+"\n", args...)
	os.Exit(1)
}
