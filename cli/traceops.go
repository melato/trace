// package cli provides optional tools for generating trace variables
package cli

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"sort"
	"text/template"

	"gopkg.in/yaml.v2"
)

//go:embed tpl/trace.go.tpl
var templateContent string

type TraceOps struct {
	Prefix string
}

func (t *TraceOps) Init() error {
	t.Prefix = "trace"
	return nil
}

func (t *TraceOps) Update(names ...string) error {
	packageName, err := DetectPackage()
	if err != nil {
		return err
	}
	descriptions := make(map[string]string)
	for _, name := range names {
		descriptions[name] = name
	}
	descFile := "trace.yaml"
	data, err := os.ReadFile(descFile)
	if err == nil {
		err = yaml.Unmarshal(data, descriptions)
		if err != nil {
			return fmt.Errorf("%s: %w", descFile, err)
		}
	}
	if len(names) > 0 {
		data, err = yaml.Marshal(descriptions)
		if err != nil {
			return err
		}
		fmt.Printf("%s\n", descFile)
		err = os.WriteFile(descFile, data, os.FileMode(0664))
		if err != nil {
			return err
		}
	}
	type Model struct {
		Package string
		Prefix  string
		Names   []string
	}
	model := &Model{
		Names:   make([]string, 0, len(descriptions)),
		Package: packageName,
		Prefix:  t.Prefix,
	}
	for key, _ := range descriptions {
		model.Names = append(model.Names, key)
	}
	sort.Strings(model.Names)
	tpl := template.New("trace.go.tpl")
	funcs := make(template.FuncMap)
	funcs["identifier"] = Identifier
	tpl.Funcs(funcs)
	_, err = tpl.Parse(templateContent)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	err = tpl.Execute(&buf, model)
	if err != nil {
		return err
	}
	file := "trace.go"
	if traceFile {
		fmt.Printf("generating %s\n", file)
	}
	return os.WriteFile(file, buf.Bytes(), os.FileMode(0664))
}
