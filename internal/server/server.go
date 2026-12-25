// Package server exposes sessions to the owner's browser.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"

	"urca/internal/commands"
	"urca/internal/config"
	"urca/internal/harness"
	"urca/internal/models"
	"urca/internal/session"
	"urca/internal/usage"
)

// Sessions is what the server needs from session.Manager.
type Sessions interface {
	Launch(ctx context.Context, order session.Order) (session.Session, error)
	List(ctx context.Context) ([]session.Session, error)
	Find(ctx context.Context, name string) (session.Session, error)
	Stop(ctx context.Context, name string) error
	Worktrees() ([]session.Worktree, error)
	RemoveWorktree(ctx context.Context, path string) (keptBranch string, err error)
	Attach(ctx context.Context, name string, cols, rows int) (session.Terminal, error)
	Tell(ctx context.Context, name, message string) error
}

// Catalog lists what can be started.
type Catalog struct {
	Harnesses func() []harness.Harness
	Projects  Projects
	Folders   FolderPicker
	// LastRuns tells when a session was last started, by project folder.
	LastRuns func() (map[string]time.Time, error)
	// IsRepository reports whether a project can have worktrees.
	IsRepository func(project string) bool
	// Commands lists the slash commands of a harness in a folder.
	Commands func(ctx context.Context, harnessID, folder string) []commands.Command
	// Models lists the models that a harness can use.
	Models func(ctx context.Context, harnessID string) ([]models.Model, error)
	// Usage reports how much of each plan is used.
	Usage       func(ctx context.Context) []usage.Account
	Attachments Attachments
	Explorer    Explorer
	Source      Source
	Checks      Checks
	Schedules   Schedules
	Backgrounds Backgrounds
}

type server struct {
	access   *Access
	sessions Sessions
	catalog  Catalog
}

// New returns the complete HTTP handler. page holds the built web app.
func New(access *Access, sessions Sessions, catalog Catalog, page fs.FS) http.Handler {
	s := &server{access: access, sessions: sessions, catalog: catalog}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", s.login)
	mux.HandleFunc("GET /api/state", access.SignedIn(s.state))
	mux.HandleFunc("POST /api/sessions", access.SignedIn(s.launch))
	mux.HandleFunc("DELETE /api/sessions/{name}", access.SignedIn(s.stop))
	mux.HandleFunc("GET /api/sessions/{name}/commands", access.SignedIn(s.commands))
	mux.HandleFunc("GET /api/sessions/{name}/terminal", access.SignedIn(s.terminal))
	mux.HandleFunc("GET /api/sessions/{name}/files", s.inFolder(s.listFiles))
	mux.HandleFunc("GET /api/sessions/{name}/file", s.inFolder(s.readFile))
	mux.HandleFunc("GET /api/sessions/{name}/search", s.inFolder(s.searchFiles))
	mux.HandleFunc("GET /api/sessions/{name}/changes", s.inFolder(s.changes))
	mux.HandleFunc("GET /api/sessions/{name}/diff", s.inFolder(s.diff))
	mux.HandleFunc("GET /api/sessions/{name}/checks", s.inFolder(s.checks))
	mux.HandleFunc("POST /api/sessions/{name}/changes/{step}", access.SignedIn(s.change))
	mux.HandleFunc("POST /api/sessions/{name}/messages", access.SignedIn(s.tell))
	mux.HandleFunc("POST /api/attachments", access.SignedIn(s.addAttachment))
	mux.HandleFunc("GET /api/usage", access.SignedIn(s.usage))
	mux.HandleFunc("GET /api/harnesses/{id}/models", access.SignedIn(s.models))
	mux.HandleFunc("GET /api/schedules", access.SignedIn(s.listSchedules))
	mux.HandleFunc("POST /api/schedules", access.SignedIn(s.addSchedule))
	mux.HandleFunc("PUT /api/schedules/{id}", access.SignedIn(s.editSchedule))
	mux.HandleFunc("DELETE /api/schedules/{id}", access.SignedIn(s.removeSchedule))
	mux.HandleFunc("POST /api/schedules/{id}/{step}", access.SignedIn(s.changeSchedule))
	mux.HandleFunc("GET /api/context", s.ofProject(s.readBackground))
	mux.HandleFunc("PUT /api/context", s.ofProject(s.writeBackground))
	mux.HandleFunc("PUT /api/context/file", s.ofProject(s.addReference))
	mux.HandleFunc("DELETE /api/context/file", s.ofProject(s.removeReference))
	mux.HandleFunc("DELETE /api/worktrees", access.SignedIn(s.removeWorktree))
	mux.HandleFunc("POST /api/projects", access.SignedIn(access.AtMac(s.addProject)))
	mux.HandleFunc("DELETE /api/projects", access.SignedIn(s.removeProject))
	mux.Handle("GET /", cachePolicy(http.FileServerFS(page)))
	return securityHeaders(access.Network(mux))
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		// xterm.js sets inline styles, so those have to be allowed.
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; "+
			"object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

// Built assets have a hash in their name, so the phone downloads each once.
func cachePolicy(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		policy := "no-cache"
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			policy = "public, max-age=31536000, immutable"
		}
		w.Header().Set("Cache-Control", policy)
		next.ServeHTTP(w, r)
	})
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Key string `json:"key"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	if !s.access.validKey(strings.TrimSpace(body.Key)) {
		http.Error(w, "that key is not right", http.StatusUnauthorized)
		return
	}
	http.SetCookie(w, s.access.newCookie(s.access.isRemote(r)))
	w.WriteHeader(http.StatusNoContent)
}

type harnessView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	CanDelegate bool   `json:"canDelegate"`
	CanSchedule bool   `json:"canSchedule"`
	// CanChooseModel and Efforts say what a schedule can choose.
	CanChooseModel bool     `json:"canChooseModel"`
	Efforts        []string `json:"efforts"`
}

type projectView struct {
	config.Project
	Git bool `json:"git"`
	// LastRun is left out for a project that was never used.
	LastRun time.Time `json:"lastRun,omitzero"`
}

func (s *server) state(w http.ResponseWriter, r *http.Request) {
	sessions, err := s.sessions.List(r.Context())
	if err != nil {
		fail(w, r, err)
		return
	}
	worktrees, err := s.sessions.Worktrees()
	if err != nil {
		fail(w, r, err)
		return
	}
	if worktrees == nil {
		worktrees = []session.Worktree{}
	}
	lastRuns, err := s.catalog.LastRuns()
	if err != nil {
		log.Printf("order the projects without their last runs: %v", err)
	}
	projects := []projectView{}
	for _, p := range s.catalog.Projects.All() {
		projects = append(projects, projectView{p, s.catalog.IsRepository(p.Path), lastRuns[p.Path]})
	}
	harnesses := []harnessView{}
	for _, h := range s.catalog.Harnesses() {
		harnesses = append(harnesses, harnessView{h.ID, h.Name, h.Worker != nil, h.CanStartOn(), len(h.Model) > 0, h.Efforts()})
	}
	if sessions == nil {
		sessions = []session.Session{}
	}
	writeJSON(w, map[string]any{"sessions": sessions, "harnesses": harnesses, "projects": projects, "worktrees": worktrees,
		"atMac": s.access.isAtMac(r)})
}

func (s *server) launch(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Harness     string `json:"harness"`
		Project     string `json:"project"`
		Worktree    string `json:"worktree"`
		NewWorktree bool   `json:"newWorktree"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	created, err := s.sessions.Launch(r.Context(), session.Order{
		HarnessID: body.Harness, Project: body.Project, Worktree: body.Worktree, NewWorktree: body.NewWorktree,
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, created)
}

// models lists what a schedule can choose. Asking the agent can take seconds, so it
// is not part of the state.
func (s *server) models(w http.ResponseWriter, r *http.Request) {
	found, err := s.catalog.Models(r.Context(), r.PathValue("id"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, found)
}

func (s *server) commands(w http.ResponseWriter, r *http.Request) {
	found, err := s.sessions.Find(r.Context(), r.PathValue("name"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, s.catalog.Commands(r.Context(), found.HarnessID, found.Folder()))
}

// tell gives the agent of a session a whole message.
func (s *server) tell(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Text string `json:"text"`
	}
	if !readJSONUpTo(w, r, &body, maxMessage) {
		return
	}
	if strings.TrimSpace(body.Text) == "" {
		http.Error(w, "the message is empty", http.StatusBadRequest)
		return
	}
	if err := s.sessions.Tell(r.Context(), r.PathValue("name"), body.Text); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) stop(w http.ResponseWriter, r *http.Request) {
	if err := s.sessions.Stop(r.Context(), r.PathValue("name")); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) removeWorktree(w http.ResponseWriter, r *http.Request) {
	kept, err := s.sessions.RemoveWorktree(r.Context(), r.URL.Query().Get("path"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, map[string]string{"keptBranch": kept})
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	return readJSONUpTo(w, r, v, 4<<10)
}

func readJSONUpTo(w http.ResponseWriter, r *http.Request, v any, limit int64) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit)).Decode(v); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	status := http.StatusInternalServerError
	var refusal session.Refusal
	switch {
	case errors.As(err, &refusal):
		status = http.StatusConflict
	case errors.Is(err, session.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, session.ErrUnknownProject):
		status = http.StatusBadRequest
	case r.Context().Err() != nil: // The browser went away, so nobody reads the answer.
	default:
		log.Printf("request failed: %v", err)
	}
	http.Error(w, err.Error(), status)
}
