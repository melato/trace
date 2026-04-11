package example

import (
	_ "embed"
)

var Trace bool

type TraceFlags struct{}

//go:embed trace.yaml
var traceDescriptions []byte

func (t *TraceFlags) Funcs() map[string]func(bool) {
	return map[string]func(bool){
		"trace": func(b bool) { Trace = b },
	}
}

func (t *TraceFlags) Descriptions() []byte {
	return traceDescriptions
}
