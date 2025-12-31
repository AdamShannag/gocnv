package template

type Engine interface {
	Compile(name, body string) error
	Execute(name string, context any) (string, error)
}
