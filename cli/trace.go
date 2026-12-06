package cli

// Generated from trace.yaml

import (
	_ "embed"
)

var traceFile bool

type Trace struct {
}

func (t *Trace) Funcs() map[string]func(bool) {
  return map[string]func(bool){
  "file": func(b bool) { traceFile = b },
  }
}

//go:embed trace.yaml
var _traceDescriptions []byte

func (t *Trace) Descriptions() []byte {
	return _traceDescriptions
}
