package server

import (
	"errors"
	"io"
	"net/http"
	"slices"

	"urca/internal/background"
	"urca/internal/config"
	"urca/internal/session"
)

const (
	maxReference = 30 << 20
	// maxInstructions leaves room for what JSON adds.
	maxInstructions = 128 << 10
)

// Backgrounds keeps what every agent of a project should know.
type Backgrounds interface {
	Read(project string) (background.Background, error)
	Write(project, instructions string) error
	AddFile(project, name string, content io.Reader) error
	RemoveFile(project, name string) error
}

// ofProject passes on the project in the address, if it is on the owner's list.
func (s *server) ofProject(next func(w http.ResponseWriter, r *http.Request, project string)) http.HandlerFunc {
	return s.access.SignedIn(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Query().Get("path")
		if !slices.ContainsFunc(s.catalog.Projects.All(), func(p config.Project) bool { return p.Path == path }) {
			fail(w, r, session.ErrUnknownProject)
			return
		}
		next(w, r, path)
	})
}

func (s *server) readBackground(w http.ResponseWriter, r *http.Request, project string) {
	found, err := s.catalog.Backgrounds.Read(project)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, found)
}

func (s *server) writeBackground(w http.ResponseWriter, r *http.Request, project string) {
	var body struct {
		Instructions string `json:"instructions"`
	}
	if !readJSONUpTo(w, r, &body, maxInstructions) {
		return
	}
	done(w, r, s.catalog.Backgrounds.Write(project, body.Instructions))
}

func (s *server) addReference(w http.ResponseWriter, r *http.Request, project string) {
	err := s.catalog.Backgrounds.AddFile(project, r.URL.Query().Get("name"), http.MaxBytesReader(w, r.Body, maxReference))
	if tooLarge := new(http.MaxBytesError); errors.As(err, &tooLarge) {
		http.Error(w, "the file is larger than 30 MB", http.StatusRequestEntityTooLarge)
		return
	}
	done(w, r, err)
}

func (s *server) removeReference(w http.ResponseWriter, r *http.Request, project string) {
	done(w, r, s.catalog.Backgrounds.RemoveFile(project, r.URL.Query().Get("name")))
}
