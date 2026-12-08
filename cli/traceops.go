// package cli provides optional tools for generating trace variables
package cli

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"sort"
	"strings"
	"text/template"

	"gopkg.in/yaml.v2"
)

//go:embed tpl/trace.go.tpl
var templateContent string

type TraceOps struct {
	Prefix       string `usage:"trace variable prefix"`
	GoFile       string `usage:"generated go file"`
	Descriptions string `usage:"descriptions YAML file"`
}

func (t *TraceOps) Init() error {
	t.Prefix = "trace"
	t.Descriptions = "trace.yaml"
	t.GoFile = "trace.go"
	return nil
}

func (t *TraceOps) checkValidNames(descriptions map[string]string) error {
	var invalidKeys []string
	forbiddenChars := ",;"
	for key, _ := range descriptions {
		var invalid bool
		if strings.HasPrefix(key, ".") {
			invalid = true
			fmt.Fprintf(os.Stderr, "key %q should not start with '.'", key)
		}
		if strings.ContainsAny(key, " \t") {
			invalid = true
			fmt.Fprintf(os.Stderr, "key %q should not contain spaces\n", key)
		}
		i := strings.IndexAny(key, forbiddenChars)
		if i >= 0 {
			invalid = true
			fmt.Fprintf(os.Stderr, "key %q should not contain '%c'\n", key, key[i])
		}
		if invalid {
			invalidKeys = append(invalidKeys, key)
		}
	}
	if len(invalidKeys) > 0 {
		return fmt.Errorf("invalid keys: %s", strings.Join(invalidKeys, " "))
	}
	return nil
}

func (t *TraceOps) Update(names ...string) error {
	packageName, err := DetectPackage()
	if err != nil {
		return err
	}
	descriptions := make(map[string]string)
	// put the keys from the command line first,
	// so they can be overwritten by trace.yaml.
	for _, name := range names {
		descriptions[name] = name
	}
	var descFileExists bool
	data, err := os.ReadFile(t.Descriptions)
	if err == nil {
		descFileExists = true
		err = yaml.Unmarshal(data, descriptions)
		if err != nil {
			return fmt.Errorf("%s: %w", t.Descriptions, err)
		}
	}

	err = t.checkValidNames(descriptions)
	if err != nil {
		return err
	}

	if len(names) > 0 || !descFileExists {
		data, err = yaml.Marshal(descriptions)
		if err != nil {
			return err
		}
		if traceFile {
			fmt.Printf("updating %s\n", t.Descriptions)
		}
		err = os.WriteFile(t.Descriptions, data, os.FileMode(0664))
		if err != nil {
			return err
		}
	}
	type Model struct {
		Package    string
		SourceFile string
		Prefix     string
		Names      []string
	}
	model := &Model{
		Names:      make([]string, 0, len(descriptions)),
		Package:    packageName,
		SourceFile: t.Descriptions,
		Prefix:     t.Prefix,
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
	if traceFile {
		fmt.Printf("generating %s\n", t.GoFile)
	}
	return os.WriteFile(t.GoFile, buf.Bytes(), os.FileMode(0664))
}

//go:embed usage.yaml
var usageData []byte

func (t *TraceOps) Usage() []byte {
	return usageData
}
