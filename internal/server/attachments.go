package server

import (
	"errors"
	"io"
	"net/http"

	"urca/internal/session"
)

// maxAttachment has room for a long sound recording. The app knows it too.
const maxAttachment = 100_000_000

// Attachments keeps the files that go with messages on the Mac.
type Attachments interface {
	Save(original string, content io.Reader) (name string, err error)
	Find(name string) (session.Attachment, error)
}

func (s *server) addAttachment(w http.ResponseWriter, r *http.Request) {
	name, err := s.catalog.Attachments.Save(r.URL.Query().Get("name"), http.MaxBytesReader(w, r.Body, maxAttachment))
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		http.Error(w, "the file is larger than 100 MB", http.StatusRequestEntityTooLarge)
	case err != nil:
		fail(w, r, err)
	default:
		writeJSON(w, map[string]string{"name": name})
	}
}

func (s *server) usage(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.catalog.Usage(r.Context()))
}
