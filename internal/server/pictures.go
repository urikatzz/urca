package server

import (
	"errors"
	"io"
	"net/http"

	"urca/internal/pictures"
)

const maxPicture = 20 << 20

// Pictures keeps attached pictures on the Mac.
type Pictures interface {
	Save(content io.Reader) (name string, err error)
	Path(name string) (string, error)
}

func (s *server) addPicture(w http.ResponseWriter, r *http.Request) {
	name, err := s.catalog.Pictures.Save(http.MaxBytesReader(w, r.Body, maxPicture))
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		http.Error(w, "the picture is larger than 20 MB", http.StatusRequestEntityTooLarge)
	case errors.Is(err, pictures.ErrUnsupported):
		http.Error(w, err.Error(), http.StatusUnsupportedMediaType)
	case err != nil:
		fail(w, r, err)
	default:
		writeJSON(w, map[string]string{"name": name})
	}
}

func (s *server) usage(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.catalog.Usage(r.Context()))
}
