package example

// Generated from trace.yaml

import (
	_ "embed"
)

var traceRun bool

type Trace struct {
}

func (t *Trace) Funcs() map[string]func(bool) {
  return map[string]func(bool){
  "run": func(b bool) { traceRun = b },
  }
}

//go:embed trace.yaml
var _traceDescriptions []byte

func (t *Trace) Descriptions() []byte {
	return _traceDescriptions
}
