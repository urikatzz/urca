package main

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/mdp/qrterminal/v3"

	"urca/internal/attachments"
	"urca/internal/autostart"
	"urca/internal/background"
	"urca/internal/checks"
	"urca/internal/commands"
	"urca/internal/config"
	"urca/internal/files"
	"urca/internal/folders"
	"urca/internal/harness"
	"urca/internal/models"
	"urca/internal/recent"
	"urca/internal/schedule"
	"urca/internal/server"
	"urca/internal/session"
	"urca/internal/source"
	"urca/internal/tmux"
	"urca/internal/usage"
	"urca/internal/worktree"
	"urca/web"
)

const (
	defaultPort = "8080"
	// worktreeFolder is in the home folder, where the owner can find it.
	worktreeFolder = "urca/worktrees"
)

// app holds what every command needs.
type app struct {
	paths     config.Paths
	config    config.Config
	harnesses *harness.Registry
}

func newApp() (app, error) {
	paths, err := config.DefaultPaths()
	if err != nil {
		return app{}, err
	}
	conf, err := config.Load(paths.Config)
	if err != nil {
		return app{}, err
	}
	registry, err := harness.NewRegistry(conf.Harnesses)
	if err != nil {
		return app{}, fmt.Errorf("%s: %w", paths.Config, err)
	}
	return app{paths: paths, config: conf, harnesses: registry}, nil
}

func (a app) serve(args []string) error {
	flags := flag.NewFlagSet("serve", flag.ExitOnError)
	port := flags.String("port", defaultPort, "local port")
	socket := flags.String("tmux-socket", "urca", "name of the private tmux server")
	_ = flags.Parse(args) // ExitOnError handles mistakes.

	token, err := config.LoadOrCreateToken(a.paths.Token)
	if err != nil {
		return err
	}
	host, err := tmux.NewHost(a.paths.State, *socket)
	if err != nil {
		return err
	}
	page, err := web.Files()
	if err != nil {
		return err
	}
	if _, err := page.Open("index.html"); err != nil {
		return errors.New("the web app is not built; run: make build")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if autostart.IsService() {
		go refreshPath(home) // In the background, because a login shell can be slow.
	}
	projects := a.projects()
	backgrounds := background.NewStore(a.paths.Context)
	runs := recent.NewFile(a.paths.Runs)
	manager := session.NewManager(host, a.harnesses, projects.All, worktree.NewStore(filepath.Join(home, worktreeFolder)), backgrounds, runs)
	access := server.NewAccess(token, a.config.Owner, a.config.PublicOrigin, *port)
	handler := server.New(access, manager,
		server.Catalog{Harnesses: a.harnesses.Installed, Projects: projects, LastRuns: runs.LastRuns, Folders: folders.NewPicker(), IsRepository: worktree.IsRepository,
			Commands: commands.NewCatalog(a.harnesses, home).List,
			Models:   models.NewCatalog(a.harnesses, home).List,
			Usage:    usage.NewMeter(a.harnesses, home).Read,
			// The folder is older than the other kinds of files.
			Attachments: attachments.NewStore(filepath.Join(a.paths.State, "pictures")),
			Explorer:    files.Reader{}, Source: source.Repository{}, Checks: checks.GitHub{},
			Schedules: a.schedules(), Backgrounds: backgrounds}, page)

	// Loopback only: other devices have to come through Tailscale Serve.
	address := net.JoinHostPort("127.0.0.1", *port)
	return listen(&http.Server{Addr: address, Handler: handler, ReadHeaderTimeout: 10 * time.Second},
		schedule.NewRunner(schedule.NewFile(a.paths.Schedules), manager).Run)
}

func (a app) link(args []string) error {
	flags := flag.NewFlagSet("link", flag.ExitOnError)
	local := flags.Bool("local", false, "link for a browser on this Mac")
	_ = flags.Parse(args) // ExitOnError handles mistakes.

	token, err := config.LoadOrCreateToken(a.paths.Token)
	if err != nil {
		return err
	}
	origin := a.config.PublicOrigin
	if *local {
		origin = "http://127.0.0.1:" + defaultPort
	}
	if origin == "" {
		return errors.New("no phone address is set; run urca init, or use urca link --local")
	}
	link := origin + "/#key=" + url.QueryEscape(token)
	qrterminal.GenerateHalfBlock(link, qrterminal.L, os.Stdout)
	fmt.Printf("\n%s\n\nThis link holds your access key. Do not share it.\n", link)
	return nil
}
