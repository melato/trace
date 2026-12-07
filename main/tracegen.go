// Package main provides a tracegen executable
// that generates trace.go from trace.yaml.
// It also serves as an example of how to use the trace module.
package main

import (
	_ "embed"
	"fmt"

	"melato.org/command"
	"melato.org/command/usage"
	"melato.org/trace"
	"melato.org/trace/cli"
)

var version string

//go:embed usage.yaml
var usageData []byte

type App struct {
	cli.TraceOps
	Trace   trace.Flags
	Version bool `name:"v" usage:"print version and exit"`
}

func (t *App) Configured() error {
	return t.Trace.Configured()
}

func (t *App) Run(names ...string) error {
	if t.Version {
		fmt.Printf("%s\n", version)
		return nil
	}
	return t.TraceOps.Update(names...)
}

func main() {
	cmd := &command.SimpleCommand{}
	var app App
	app.Trace.Add("", &cli.Trace{})
	cmd.Flags(&app).RunFunc(app.Run)

	usage.Apply(cmd, usageData)
	command.Main(cmd)
}
