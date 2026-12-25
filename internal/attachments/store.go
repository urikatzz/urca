// Package attachments keeps the pictures and other files that the owner adds to a
// message, so that an agent can open them.
package attachments

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"urca/internal/session"
)

// keepFor leaves an agent time to look at a file again.
const keepFor = 7 * 24 * time.Hour

// longestName keeps a name within what the file system allows, in any alphabet.
const longestName = 50

// ErrNotFound means that the file is no longer on the Mac.
var ErrNotFound = errors.New("the file is no longer on the Mac; add it again")

// extensions are of the pictures that agents can see.
var extensions = map[string]string{
	"image/png": ".png", "image/jpeg": ".jpg", "image/webp": ".webp", "image/gif": ".gif",
}

// Names come back from the browser, so only names made here are accepted.
var (
	pictureName = regexp.MustCompile(`^picture-[A-Z0-9]+\.(png|jpg|webp|gif)$`)
	fileName    = regexp.MustCompile(`^file-[A-Z0-9]+-[\pL\pM\pN._-]+$`)
	// A space or quote in a path could end it early for an agent or its shell.
	unsafe = regexp.MustCompile(`[^\pL\pM\pN._-]+`)
)

// Store saves attachments in one folder.
type Store struct {
	folder string
}

// NewStore returns a Store. The folder is created when it is first needed.
func NewStore(folder string) Store {
	return Store{folder}
}

// Save stores a file and returns the name to find it by. That name contains the
// original one, because it tells the agent what the file is.
func (s Store) Save(original string, content io.Reader) (string, error) {
	// Only the content shows whether an agent can see it as a picture.
	head := make([]byte, 512)
	n, err := io.ReadFull(content, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", err
	}
	name := "file-" + rand.Text() + "-" + readable(original)
	if extension, ok := extensions[http.DetectContentType(head[:n])]; ok {
		name = "picture-" + rand.Text() + extension
	}
	if err := os.MkdirAll(s.folder, 0o700); err != nil {
		return "", err
	}
	s.removeOld()
	path := filepath.Join(s.folder, name)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(file, io.MultiReader(bytes.NewReader(head[:n]), content))
	if err := errors.Join(err, file.Close()); err != nil {
		_ = os.Remove(path) // Half a file is of no use.
		return "", fmt.Errorf("save the file: %w", err)
	}
	return name, nil
}

// readable is the end of a name, which has the extension, without special characters.
func readable(name string) string {
	r := []rune(unsafe.ReplaceAllString(name, "-"))
	if len(r) == 0 {
		return "unnamed"
	}
	return string(r[max(0, len(r)-longestName):])
}

// Find returns a saved file.
func (s Store) Find(name string) (session.Attachment, error) {
	if !isOurs(name) {
		return session.Attachment{}, ErrNotFound
	}
	path := filepath.Join(s.folder, name)
	if _, err := os.Stat(path); err != nil {
		return session.Attachment{}, ErrNotFound
	}
	return session.Attachment{Path: path, Picture: pictureName.MatchString(name)}, nil
}

func isOurs(name string) bool { return pictureName.MatchString(name) || fileName.MatchString(name) }

func (s Store) removeOld() {
	entries, err := os.ReadDir(s.folder)
	if err != nil {
		log.Printf("remove old attachments: %v", err)
		return
	}
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || !isOurs(e.Name()) || time.Since(info.ModTime()) < keepFor {
			continue
		}
		if err := os.Remove(filepath.Join(s.folder, e.Name())); err != nil {
			log.Printf("remove old attachment: %v", err)
		}
	}
}
