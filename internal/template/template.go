package template

import (
	"bytes"
	"fmt"
	"text/template"
)

type TextEngine struct {
	templates map[string]*template.Template
}

func NewTextEngine() *TextEngine {
	return &TextEngine{templates: make(map[string]*template.Template)}
}

func (t *TextEngine) Compile(name, body string) error {
	tpl, err := template.New(name).Parse(body)
	if err != nil {
		return err
	}
	t.templates[name] = tpl
	return nil
}

func (t *TextEngine) Execute(name string, context any) (string, error) {
	tpl, ok := t.templates[name]
	if !ok {
		return "", fmt.Errorf("template not found: %s", name)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, context); err != nil {
		return "", err
	}
	return buf.String(), nil
}
