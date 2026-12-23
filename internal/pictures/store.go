// Package pictures keeps the pictures that the owner attaches to a message, so
// that an agent can open them as files.
package pictures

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
)

// keepFor leaves an agent time to look at a picture again.
const keepFor = 7 * 24 * time.Hour

var (
	// ErrUnsupported means that agents cannot read this kind of file.
	ErrUnsupported = errors.New("only PNG, JPEG, WebP and GIF pictures can be sent")
	// ErrNotFound means that the picture is no longer on the Mac.
	ErrNotFound = errors.New("the picture is no longer on the Mac; add it again")
)

var extensions = map[string]string{
	"image/png": ".png", "image/jpeg": ".jpg", "image/webp": ".webp", "image/gif": ".gif",
}

// Names come back from the browser, so only names made here are accepted.
var validName = regexp.MustCompile(`^picture-[A-Z0-9]+\.(png|jpg|webp|gif)$`)

// Store saves pictures in one folder.
type Store struct {
	folder string
}

// NewStore returns a Store. The folder is created when it is first needed.
func NewStore(folder string) Store {
	return Store{folder}
}

// Save stores a picture and returns its name.
func (s Store) Save(content io.Reader) (string, error) {
	// The type comes from the content, because a name can say anything.
	head := make([]byte, 512)
	n, err := io.ReadFull(content, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", err
	}
	extension, ok := extensions[http.DetectContentType(head[:n])]
	if !ok {
		return "", ErrUnsupported
	}
	if err := os.MkdirAll(s.folder, 0o700); err != nil {
		return "", err
	}
	s.removeOld()
	name := "picture-" + rand.Text() + extension
	path := filepath.Join(s.folder, name)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(file, io.MultiReader(bytes.NewReader(head[:n]), content))
	if err := errors.Join(err, file.Close()); err != nil {
		_ = os.Remove(path) // Half a picture is of no use.
		return "", fmt.Errorf("save the picture: %w", err)
	}
	return name, nil
}

// Path returns where a picture is.
func (s Store) Path(name string) (string, error) {
	if !validName.MatchString(name) {
		return "", ErrNotFound
	}
	path := filepath.Join(s.folder, name)
	if _, err := os.Stat(path); err != nil {
		return "", ErrNotFound
	}
	return path, nil
}

func (s Store) removeOld() {
	entries, err := os.ReadDir(s.folder)
	if err != nil {
		log.Printf("remove old pictures: %v", err)
		return
	}
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || !validName.MatchString(e.Name()) || time.Since(info.ModTime()) < keepFor {
			continue
		}
		if err := os.Remove(filepath.Join(s.folder, e.Name())); err != nil {
			log.Printf("remove old picture: %v", err)
		}
	}
}
