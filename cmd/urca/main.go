// Command urca controls the coding agents on this Mac from a phone, and lets
// those agents ask each other for help.
package main

import (
	"fmt"
	"os"
)

const helpText = `Usage: urca <command>

Set up:
  init           Create the config (--owner, --project, --origin)
  install-skill  Teach the installed agents to work together
  serve          Run the server on 127.0.0.1
  autostart on|off  Run the server now and at every login, or stop doing so
  link           Show the sign-in link and QR code for the phone
  add [folder]      Add a project (default: this folder)
  remove [folder]   Take a project off the list; the folder stays

For agents:
  delegate                     List the agents that can be workers
  delegate <agent> "<task>"    Start a worker and print its job id
  result [--wait 90s] <job>    Show a worker's state and output
  schedule                     List the schedules; urca schedule help shows more
`

var subcommands = map[string]func(app, []string) error{
	"init":          app.init,
	"install-skill": app.installSkill,
	"serve":         app.serve,
	"autostart":     app.autostart,
	"link":          app.link,
	"add":           app.add,
	"remove":        app.remove,
	"delegate":      app.delegate,
	"result":        app.result,
	"schedule":      app.schedule,
	"run-job":       app.runJob,
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, helpText)
		os.Exit(2)
	}
	run, known := subcommands[os.Args[1]]
	if !known {
		fmt.Fprint(os.Stderr, helpText)
		os.Exit(2)
	}
	a, err := newApp()
	if err == nil {
		err = run(a, os.Args[2:])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "urca:", err)
		os.Exit(1)
	}
}
