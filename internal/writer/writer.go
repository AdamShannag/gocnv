package writer

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
)

type DiskFileWriter struct{}

func NewDiskFileWriter() *DiskFileWriter {
	return &DiskFileWriter{}
}

func (d *DiskFileWriter) WriteFile(path string, content []byte) error {
	formatted, err := format.Source(content)
	if err != nil {
		return fmt.Errorf("gofmt failed: %w", err)
	}

	if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("mkdir failed: %w", err)
	}

	if err = os.WriteFile(path, formatted, 0644); err != nil {
		return fmt.Errorf("write failed: %w", err)
	}
	return nil
}
