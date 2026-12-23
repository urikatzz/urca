package job

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"syscall"
)

var validID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// Files is a Store with one private folder per job.
type Files struct {
	root string
}

// NewFiles returns a store below root.
func NewFiles(root string) *Files { return &Files{root: root} }

func (f *Files) path(id, name string) string { return filepath.Join(f.root, id, name) }

// Create writes a new job.
func (f *Files) Create(j Job, prompt string) error {
	if !validID.MatchString(j.ID) {
		return errors.New("harness ids may only contain letters, digits, - and _")
	}
	if err := os.MkdirAll(filepath.Join(f.root, j.ID), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(f.path(j.ID, "prompt.txt"), []byte(prompt), 0o600); err != nil {
		return err
	}
	return f.writeJSON(j.ID, "job.json", j)
}

func (f *Files) load(id string) (Job, error) {
	var j Job
	if !validID.MatchString(id) {
		return j, ErrNotFound
	}
	err := f.readJSON(id, "job.json", &j)
	if errors.Is(err, fs.ErrNotExist) {
		return j, ErrNotFound
	}
	return j, err
}

// Result reads the job with whatever output there is so far.
func (f *Files) Result(id string) (Result, error) {
	j, err := f.load(id)
	if err != nil {
		return Result{}, err
	}
	// Check for life first: a worker that ends in between has then saved its outcome.
	alive := f.isLocked(id)
	r := Result{Job: j, State: Running, Output: f.text(id, "output.txt"), Errors: f.text(id, "errors.txt")}
	var o Outcome
	switch err := f.readJSON(id, "outcome.json", &o); {
	case err == nil:
	case !errors.Is(err, fs.ErrNotExist):
		return Result{}, err
	case alive:
		return r, nil
	default:
		o = Outcome{ExitCode: -1, Error: "the worker ended without saving a result, for example because the Mac restarted"}
	}
	r.Outcome, r.State = &o, Completed
	if o.ExitCode != 0 || o.Error != "" {
		r.State = Failed
	}
	return r, nil
}

func (f *Files) text(id, name string) string {
	data, _ := os.ReadFile(f.path(id, name)) // The file does not exist until the worker starts.
	return string(data)
}

// lock marks the job as alive for as long as the returned file stays open in
// any process, so a crashed worker is never reported as running.
func (f *Files) lock(id string) (*os.File, error) {
	file, err := os.OpenFile(f.path(id, "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = file.Close()
		return nil, err
	}
	return file, nil
}

func (f *Files) isLocked(id string) bool {
	file, err := os.Open(f.path(id, "lock"))
	if err != nil {
		return false
	}
	defer file.Close()
	return syscall.Flock(int(file.Fd()), syscall.LOCK_SH|syscall.LOCK_NB) != nil
}

func (f *Files) writeJSON(id, name string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	// Rename so that a reader never sees half a file.
	tmp := f.path(id, name+".tmp")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, f.path(id, name))
}

func (f *Files) readJSON(id, name string, v any) error {
	data, err := os.ReadFile(f.path(id, name))
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
