package {{.Package}}

// Generated from {{.SourceFile}}

import (
	_ "embed"
)

{{- $prefix := .Prefix}}
{{range $i, $name := .Names}}
{{- $id := identifier $name true}}
var {{$prefix}}{{$id}} bool
{{- end}}

type Trace struct {
}

func (t *Trace) Funcs() map[string]func(bool) {
  return map[string]func(bool){
{{- range $i, $name := .Names}}
{{- $id := identifier $name true}}
  "{{$name}}": func(b bool) { {{$prefix}}{{$id}} = b },
{{- end}}
  }
}

//go:embed trace.yaml
var _traceDescriptions []byte

func (t *Trace) Descriptions() []byte {
	return _traceDescriptions
}
