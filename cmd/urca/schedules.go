package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"urca/internal/env"
	"urca/internal/harness"
	"urca/internal/schedule"
	"urca/internal/session"
)

const (
	scheduleHelp = `Usage:
  urca schedule                      List the schedules and their last runs
  urca schedule add --agent <agent> --when <when> [options] "<message>"
  urca schedule edit <id> [the same options] ["<message>"]
  urca schedule run|pause|resume|remove <id>

Options:
  --project <folder>   One of Urca's projects; the default is this folder
  --worktree           Give each run a new worktree
  --model <model>      As the agent itself names it; the default is the agent's own setting
  --effort <level>     How hard it thinks, such as low or high; the default is the same

Each run opens a session that starts on the message. With edit, --model "" goes back to
the agent's own setting, and so does choosing another agent.

<when> is in the Mac's own time:
  hourly   "daily 09:00"   "weekdays 09:00" (Monday to Friday)   "mon,thu 18:30"
  or five cron fields: "*/15 9-17 * * mon-fri"
`
	timeFormat = "Mon 2 Jan 15:04"
	shownText  = 70
)

func (a app) schedules() *schedule.Book {
	return schedule.NewBook(schedule.NewFile(a.paths.Schedules), session.NewRules(a.harnesses, a.projects().All))
}

func (a app) schedule(args []string) error {
	if len(args) == 0 {
		return a.listSchedules()
	}
	step, args := args[0], args[1:]
	if step == "help" || step == "--help" || step == "-h" {
		fmt.Print(scheduleHelp)
		return nil
	}
	if os.Getenv(env.WorkerMarker) != "" {
		return errors.New("this agent is a worker, and workers must not change schedules")
	}
	book := a.schedules()
	switch step {
	case "add":
		return addSchedule(book, args)
	case "edit":
		return editSchedule(book, args)
	}
	act, known := map[string]func(id string) error{
		"run":    book.Request,
		"pause":  func(id string) error { return book.Pause(id, true) },
		"resume": func(id string) error { return book.Pause(id, false) },
		"remove": book.Remove,
	}[step]
	if !known || len(args) != 1 {
		return errors.New("see: urca schedule help")
	}
	if err := act(args[0]); err != nil {
		return err
	}
	fmt.Println(map[string]string{
		"run":    "It starts within a few seconds if Urca is running. See: urca schedule",
		"pause":  "Paused.",
		"resume": "Resumed.",
		"remove": "Removed. Sessions that it started stay open.",
	}[step])
	return nil
}

func addSchedule(book *schedule.Book, args []string) error {
	project, err := os.Getwd()
	if err != nil {
		return err
	}
	plan, err := readPlan("add", schedule.Plan{Project: project}, args)
	if err != nil {
		return err
	}
	added, err := book.Add(plan)
	if err != nil {
		return err
	}
	fmt.Printf("Added %s. First run: %s\n", added.ID, added.Due.Format(timeFormat))
	return nil
}

func editSchedule(book *schedule.Book, args []string) error {
	if len(args) == 0 {
		return errors.New("see: urca schedule help")
	}
	all, err := book.List()
	if err != nil {
		return err
	}
	i := slices.IndexFunc(all, func(s schedule.Schedule) bool { return s.ID == args[0] })
	if i < 0 {
		return fmt.Errorf("there is no schedule %s", args[0])
	}
	plan, err := readPlan("edit", all[i].Plan, args[1:])
	if err != nil {
		return err
	}
	if err := book.Edit(args[0], plan); err != nil {
		return err
	}
	fmt.Println("Saved.")
	return nil
}

// readPlan changes the parts of a plan that the arguments name.
func readPlan(step string, p schedule.Plan, args []string) (schedule.Plan, error) {
	before := p
	flags := flag.NewFlagSet("schedule "+step, flag.ExitOnError)
	flags.Usage = func() { fmt.Fprint(os.Stderr, scheduleHelp) }
	flags.StringVar(&p.HarnessID, "agent", p.HarnessID, "")
	flags.StringVar(&p.Model, "model", p.Model, "")
	flags.StringVar(&p.Effort, "effort", p.Effort, "")
	flags.StringVar(&p.When, "when", p.When, "")
	flags.StringVar(&p.Project, "project", p.Project, "")
	flags.BoolVar(&p.NewWorktree, "worktree", p.NewWorktree, "")
	_ = flags.Parse(args) // ExitOnError handles mistakes.
	if p.HarnessID != before.HarnessID {
		// What was chosen for one agent means nothing to another.
		named := map[string]bool{}
		flags.Visit(func(f *flag.Flag) { named[f.Name] = true })
		if !named["model"] {
			p.Model = ""
		}
		if !named["effort"] {
			p.Effort = ""
		}
	}
	switch flags.NArg() {
	case 0:
	case 1:
		p.Message = flags.Arg(0)
	default:
		return p, errors.New("put the options first, and quotes around the message")
	}
	if p.HarnessID == "" || p.When == "" {
		return p, errors.New("--agent and --when are needed; see: urca schedule help")
	}
	project, err := filepath.Abs(p.Project)
	p.Project = project
	return p, err
}

func (a app) listSchedules() error {
	all, err := a.schedules().List()
	if err != nil {
		return err
	}
	if len(all) == 0 {
		fmt.Println("No schedules yet. To add one, see: urca schedule help")
		return nil
	}
	for _, s := range all {
		next := "next " + s.Due.Local().Format(timeFormat)
		if s.Paused {
			next = "paused"
		}
		place := s.Project
		if s.NewWorktree {
			place += " (new worktree)"
		}
		fmt.Printf("%s  %s  %s  %s\n    %s\n    %s\n", s.ID, describeAgent(s.HarnessID, s.Choices), s.When, next, place, firstLine(s.Message))
		if len(s.Runs) > 0 {
			fmt.Printf("    last run: %s\n", describeRun(s.Runs[0]))
		}
	}
	return nil
}

func describeAgent(id string, c harness.Choices) string {
	chosen := slices.DeleteFunc([]string{c.Model, c.Effort}, func(s string) bool { return s == "" })
	if len(chosen) == 0 {
		return id
	}
	return id + " (" + strings.Join(chosen, ", ") + ")"
}

func describeRun(r schedule.Run) string {
	return strings.TrimSpace(fmt.Sprintf("%s %s %s%s", r.At.Local().Format(timeFormat), r.State, r.Session, r.Note))
}

func firstLine(text string) string {
	line, rest, _ := strings.Cut(text, "\n")
	if r := []rune(line); len(r) > shownText {
		return string(r[:shownText]) + "…"
	}
	if rest != "" {
		return line + " …"
	}
	return line
}
