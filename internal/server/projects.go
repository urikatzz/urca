package server

import (
	"context"
	"errors"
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

// FolderPicker asks the owner for a folder, in a window on the Mac.
type FolderPicker interface {
	Choose(ctx context.Context) (string, error)
}

// addProject adds the folder that the owner chooses. The answer is empty when
// the owner cancels.
func (s *server) addProject(w http.ResponseWriter, r *http.Request) {
	path, err := s.catalog.Folders.Choose(r.Context())
	if errors.Is(err, folders.ErrCancelled) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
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
