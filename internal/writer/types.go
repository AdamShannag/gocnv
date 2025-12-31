package writer

type FileWriter interface {
	WriteFile(path string, content []byte) error
}
