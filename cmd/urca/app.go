package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/mdp/qrterminal/v3"

	"urca/internal/commands"
	"urca/internal/config"
	"urca/internal/folders"
	"urca/internal/harness"
	"urca/internal/pictures"
	"urca/internal/server"
	"urca/internal/session"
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
	browser, err := folders.NewBrowser(home)
	if err != nil {
		return err
	}
	projects := a.projects()
	manager := session.NewManager(host, a.harnesses, projects.All, worktree.NewStore(filepath.Join(home, worktreeFolder)))
	access := server.NewAccess(token, a.config.Owner, a.config.PublicOrigin, *port)
	handler := server.New(access, manager,
		server.Catalog{Harnesses: a.harnesses.Installed, Projects: projects, Folders: browser, IsRepository: worktree.IsRepository,
			Commands: commands.NewCatalog(a.harnesses, home).List,
			Usage:    usage.NewMeter(a.harnesses, home).Read,
			Pictures: pictures.NewStore(filepath.Join(a.paths.State, "pictures"))}, page)

	// Loopback only: other devices have to come through Tailscale Serve.
	address := net.JoinHostPort("127.0.0.1", *port)
	return listen(&http.Server{Addr: address, Handler: handler, ReadHeaderTimeout: 10 * time.Second})
}

func listen(srv *http.Server) error {
	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	fmt.Printf("Urca is running on http://%s. Sessions keep running when it stops.\n", srv.Addr)
	select {
	case err := <-failed:
		return err
	case <-stop.Done():
	}
	ending, done := context.WithTimeout(context.Background(), 3*time.Second)
	defer done()
	_ = srv.Shutdown(ending) // Open terminals are cut off after the timeout.
	return nil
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
