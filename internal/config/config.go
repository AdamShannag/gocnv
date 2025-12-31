package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func LoadConfig(path string) Config {
	data, err := os.ReadFile(path)
	if err != nil {
		die("read config: %v", err)
	}

	var cfg Config
	if err = yaml.Unmarshal(data, &cfg); err != nil {
		die("yaml parse error: %v", err)
	}

	validate(cfg)
	return cfg
}

func validate(cfg Config) {
	if cfg.Package == "" {
		die("package is required")
	}
	if cfg.Dir == "" {
		die("dir is required")
	}
	if len(cfg.Types) == 0 {
		die("at least one type is required")
	}
	if len(cfg.Converters) == 0 {
		die("at least one converter is required")
	}

	for _, c := range cfg.Converters {
		if c.Name == "" {
			die("converter missing name: %+v", c)
		}
		if len(c.Templates) == 0 {
			die("converter %q must specify at least one template", c.Name)
		}
	}
}

func die(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "convertergen: "+format+"\n", args...)
	os.Exit(1)
}
