package trace

// Funcs provides a set of trace flags, via a map
// that maps the name of trace variable to a function that sets it.
type Funcs interface {
	Funcs() map[string]func(bool)
}

// Descriptions is an optional interface that provides descriptions
// of trace variables
type Descriptions interface {
	// return a map[string]string, encoded in YAML:
	// NAME: DESCRIPTION
	// YAML is chosen, so the descriptions can be provided
	// from an embedded file, without introducing dependencies to a YAML library
	// in every package that uses trace,
	// or running any unmarshalling code in this method.
	Descriptions() []byte
}
