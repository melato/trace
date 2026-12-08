// Package main provides a tracegen executable
// that generates trace.go from trace.yaml.
// It also serves as an example of how to use the trace module.
package main

import (
	"fmt"

	"melato.org/command"
	"melato.org/command/usage"
	"melato.org/trace"
	"melato.org/trace/cli"
)

var version string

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
	app.Trace.Add("trace", &trace.Trace{})
	app.Trace.Add("", &cli.Trace{})
	// "file" can be enabled via the tracegen -trace flag
	// We enable it here by default.
	// It can be disabled at runtime with -trace ""
	// A future enhancement might be for a module to specify certain
	// trace variables that should be turned on by default,
	// and a quiet mode that turns off the defaults.
	app.Trace.Trace = "file"

	cmd.Flags(&app).RunFunc(app.Run)

	usage.Apply(cmd, app.TraceOps.Usage())
	command.Main(cmd)
}
