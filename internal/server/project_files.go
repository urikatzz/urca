package server

import (
	"context"
	"net/http"

	"urca/internal/checks"
	"urca/internal/files"
	"urca/internal/source"
)

// maxChangeRequest leaves room for a long commit message or many paths.
const maxChangeRequest = 256 << 10

// Explorer reads the files of a project.
type Explorer interface {
	List(ctx context.Context, project, folder string) ([]files.Entry, error)
	Read(project, file string) (files.Text, error)
	Search(ctx context.Context, project, query string) ([]files.Entry, error)
}

// Source shows and commits the changes of a project.
type Source interface {
	Status(ctx context.Context, folder string) (source.Status, error)
	Diff(ctx context.Context, folder string, c source.Change, staged bool) (patch string, cut bool, err error)
	Stage(ctx context.Context, folder string, paths []string) error
	Unstage(ctx context.Context, folder string, paths []string) error
	Commit(ctx context.Context, folder, message string) error
	Push(ctx context.Context, folder string) error
	Pull(ctx context.Context, folder string) error
}

// Checks reads what GitHub knows about the branch of a project.
type Checks interface {
	Read(ctx context.Context, folder string) (checks.Report, error)
}

// inFolder answers a request about the folder in which a session works. The
// browser names only the session, so it cannot reach any other folder.
func (s *server) inFolder(answer func(r *http.Request, folder string) (any, error)) http.HandlerFunc {
	return s.access.SignedIn(func(w http.ResponseWriter, r *http.Request) {
		found, err := s.sessions.Find(r.Context(), r.PathValue("name"))
		if err != nil {
			fail(w, r, err)
			return
		}
		result, err := answer(r, found.Folder())
		if err != nil {
			refuse(w, err)
			return
		}
		writeJSON(w, result)
	})
}

func (s *server) listFiles(r *http.Request, folder string) (any, error) {
	return s.catalog.Explorer.List(r.Context(), folder, r.URL.Query().Get("path"))
}

func (s *server) readFile(r *http.Request, folder string) (any, error) {
	return s.catalog.Explorer.Read(folder, r.URL.Query().Get("path"))
}

func (s *server) searchFiles(r *http.Request, folder string) (any, error) {
	return s.catalog.Explorer.Search(r.Context(), folder, r.URL.Query().Get("query"))
}

func (s *server) changes(r *http.Request, folder string) (any, error) {
	return s.catalog.Source.Status(r.Context(), folder)
}

func (s *server) diff(r *http.Request, folder string) (any, error) {
	q := r.URL.Query()
	change := source.Change{Path: q.Get("path"), From: q.Get("from"), Kind: q.Get("kind")}
	patch, cut, err := s.catalog.Source.Diff(r.Context(), folder, change, q.Get("staged") == "true")
	return files.Text{Content: patch, Cut: cut}, err
}

func (s *server) checks(r *http.Request, folder string) (any, error) {
	return s.catalog.Checks.Read(r.Context(), folder)
}

// change does one step of source control and returns the new state.
func (s *server) change(w http.ResponseWriter, r *http.Request) {
	var body struct {
		// Paths is empty for all files.
		Paths   []string `json:"paths"`
		Message string   `json:"message"`
	}
	if !readJSONUpTo(w, r, &body, maxChangeRequest) {
		return
	}
	repository := s.catalog.Source
	steps := map[string]func(ctx context.Context, folder string) error{
		"stage":   func(ctx context.Context, f string) error { return repository.Stage(ctx, f, body.Paths) },
		"unstage": func(ctx context.Context, f string) error { return repository.Unstage(ctx, f, body.Paths) },
		"commit":  func(ctx context.Context, f string) error { return repository.Commit(ctx, f, body.Message) },
		"push":    repository.Push,
		"pull":    repository.Pull,
	}
	step, ok := steps[r.PathValue("step")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	s.inFolder(func(r *http.Request, folder string) (any, error) {
		if err := step(r.Context(), folder); err != nil {
			return nil, err
		}
		return repository.Status(r.Context(), folder)
	})(w, r)
}
