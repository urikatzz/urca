package main

import (
	"cmp"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"urca/internal/config"
	"urca/skills"
)

type list []string

func (l *list) String() string     { return strings.Join(*l, ", ") }
func (l *list) Set(v string) error { *l = append(*l, v); return nil }

func (a app) init(args []string) error {
	flags := flag.NewFlagSet("init", flag.ExitOnError)
	owner := flags.String("owner", a.config.Owner, "Tailscale login of the only person who may connect (default: from Tailscale)")
	origin := flags.String("origin", a.config.PublicOrigin, "https address of this Mac (default: from Tailscale)")
	var projects list
	flags.Var(&projects, "project", `project folder, or "parent/*" for each folder inside it; may be repeated`)
	_ = flags.Parse(args) // ExitOnError handles mistakes.

	c := a.config
	c.Owner, c.PublicOrigin = *owner, *origin
	if len(projects) > 0 {
		c.Projects = projects
	}
	login, address := tailscaleIdentity()
	c.Owner = cmp.Or(c.Owner, login)
	c.PublicOrigin = cmp.Or(c.PublicOrigin, address)
	if err := config.Save(a.paths.Config, c); err != nil {
		return err
	}
	fmt.Println("Saved", a.paths.Config)
	if c.Owner == "" || c.PublicOrigin == "" {
		fmt.Println("Phone access stays off. Start Tailscale, then run: urca init --owner <the Tailscale login on your phone>")
		return nil
	}
	fmt.Printf("Only the Tailscale login %s can connect. Use --owner if your phone has another one.\n", c.Owner)
	return nil
}

// tailscaleIdentity returns this Mac's login and https address. Both are empty
// when Tailscale is not set up.
func tailscaleIdentity() (login, origin string) {
	out, err := exec.Command("tailscale", "status", "--json").Output()
	if err != nil {
		return "", ""
	}
	return parseIdentity(out)
}

func parseIdentity(tailscaleStatus []byte) (login, origin string) {
	var status struct {
		Self struct {
			DNSName string
			UserID  int64
		}
		User map[string]struct{ LoginName string }
	}
	if json.Unmarshal(tailscaleStatus, &status) != nil || status.Self.DNSName == "" {
		return "", ""
	}
	login = status.User[strconv.FormatInt(status.Self.UserID, 10)].LoginName
	if !strings.Contains(login, "@") {
		login = "" // A tagged Mac belongs to no person.
	}
	return login, "https://" + strings.TrimSuffix(status.Self.DNSName, ".")
}

// Codex, Pi, OMP and OpenCode read ~/.agents/skills. Claude and Hermes have
// folders of their own.
var skillFolders = []string{".agents/skills", ".claude/skills", ".hermes/skills"}

func (a app) installSkill([]string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	for _, folder := range skillFolders {
		tool := filepath.Join(home, filepath.Dir(folder))
		if _, err := os.Stat(tool); err != nil && folder != skillFolders[0] {
			continue // That agent is not used on this Mac.
		}
		target := filepath.Join(home, folder, "urca-orchestration")
		if err := os.MkdirAll(target, 0o755); err != nil {
			return err
		}
		file := filepath.Join(target, "SKILL.md")
		if err := os.WriteFile(file, skills.Orchestration, 0o644); err != nil {
			return err
		}
		fmt.Println("Installed", file)
	}
	return nil
}
