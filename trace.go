package trace

// Generated from trace.yaml

import (
	_ "embed"
)

var traceEnable bool

type Trace struct {
}

func (t *Trace) Funcs() map[string]func(bool) {
  return map[string]func(bool){
  "enable": func(b bool) { traceEnable = b },
  }
}

//go:embed trace.yaml
var _traceDescriptions []byte

func (t *Trace) Descriptions() []byte {
	return _traceDescriptions
}
