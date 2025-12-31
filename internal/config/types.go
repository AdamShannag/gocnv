package config

type Config struct {
	Package    string            `yaml:"package"`
	Dir        string            `yaml:"dir"`
	Types      []TypeSpec        `yaml:"types"`
	Templates  map[string]string `yaml:"templates"`
	Converters []ConverterSpec   `yaml:"converters"`
}

type TypeSpec struct {
	Name   string `yaml:"name"`
	Go     string `yaml:"go"`
	Import string `yaml:"import,omitempty"`
}

type ConverterSpec struct {
	Name             string   `yaml:"name"`
	Import           string   `yaml:"import"`
	Package          string   `yaml:"package"`
	Templates        []string `yaml:"templates"`
	GenerateNullable bool     `yaml:"generateNullable"`
	Types            []string `yaml:"types"`
	ExcludeTypes     []string `yaml:"excludeTypes"`
	ReturnTypes      []string `yaml:"returnTypes"`
}
