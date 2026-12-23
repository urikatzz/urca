package server

import (
	"net/http"

	"urca/internal/config"
	"urca/internal/folders"
)

// Projects is the owner's project list.
type Projects interface {
	All() []config.Project
	Add(folder string) (bool, error)
	Remove(folder string) error
}

// Folders finds folders that can become projects.
type Folders interface {
	Resolve(path string) (string, error)
	List(path string) (folders.Listing, error)
	Create(parent, name string) (string, error)
}

func (s *server) listFolders(w http.ResponseWriter, r *http.Request) {
	listing, err := s.catalog.Folders.List(r.URL.Query().Get("path"))
	if err != nil {
		refuse(w, err)
		return
	}
	writeJSON(w, listing)
}

// addProject adds a folder, creating it first when the request gives a name.
func (s *server) addProject(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path    string `json:"path"`
		NewName string `json:"newName"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	find := func() (string, error) { return s.catalog.Folders.Resolve(body.Path) }
	if body.NewName != "" {
		find = func() (string, error) { return s.catalog.Folders.Create(body.Path, body.NewName) }
	}
	path, err := find()
	if err == nil {
		_, err = s.catalog.Projects.Add(path)
	}
	if err != nil {
		refuse(w, err)
		return
	}
	writeJSON(w, map[string]string{"path": path})
}

func (s *server) removeProject(w http.ResponseWriter, r *http.Request) {
	if err := s.catalog.Projects.Remove(r.URL.Query().Get("path")); err != nil {
		refuse(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// refuse answers with a reason the owner can act on, such as a missing folder.
func refuse(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusBadRequest)
}
