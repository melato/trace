package trace

// Funcs provides a set of trace flags, via a map
// that maps the name of trace variable to a function that sets it.
type Funcs interface {
	Funcs() map[string]func(bool)
}

// Descriptions is an optional interface that provides descriptions
// to trace variables, via YAML content of the form:
// NAME: DESCRIPTION
type Descriptions interface {
	Descriptions() []byte
}
