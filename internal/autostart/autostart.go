// Package autostart runs the server as a macOS login service.
package autostart

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Label is the service's name in launchd.
const Label = "local.urca.server"

const (
	pathMarker   = "URCA_PATH="
	shellTimeout = 15 * time.Second
	stopTimeout  = 10 * time.Second
)

// Service describes what launchd runs.
type Service struct {
	Program string
	Args    []string
	LogFile string
	// Env is needed because launchd does not read the shell's settings.
	Env map[string]string
}

func plistPath(home string) string {
	return filepath.Join(home, "Library", "LaunchAgents", Label+".plist")
}

func domain() string { return fmt.Sprintf("gui/%d", os.Getuid()) }

// Enable installs the service and starts it, replacing one that is running.
func Enable(home string, s Service) error {
	path := plistPath(home)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, s.plist(), 0o600); err != nil {
		return err
	}
	if err := unload(); err != nil {
		return err
	}
	return launchctl("bootstrap", domain(), path)
}

// Disable stops the service and removes it.
func Disable(home string) error {
	if err := unload(); err != nil {
		return err
	}
	if err := os.Remove(plistPath(home)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// unload returns once the service is gone, because launchd stops it in the
// background and refuses to load it again before that.
func unload() error {
	target := domain() + "/" + Label
	for deadline := time.Now().Add(stopTimeout); launchctl("print", target) == nil; time.Sleep(100 * time.Millisecond) {
		_ = launchctl("bootout", target) // Fails while it is already stopping.
		if time.Now().After(deadline) {
			return errors.New("the running service did not stop")
		}
	}
	return nil
}

func launchctl(args ...string) error {
	out, err := exec.Command("launchctl", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("launchctl %s: %w: %s", args[0], err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (s Service) plist() []byte {
	var b bytes.Buffer
	b.WriteString(xml.Header)
	b.WriteString(`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key>` + text(Label) + `
<key>ProgramArguments</key><array>`)
	for _, arg := range append([]string{s.Program}, s.Args...) {
		b.WriteString(text(arg))
	}
	b.WriteString("</array>\n<key>EnvironmentVariables</key><dict>")
	for name, value := range s.Env {
		b.WriteString("<key>" + escape(name) + "</key>" + text(value))
	}
	b.WriteString(`</dict>
<key>RunAtLoad</key><true/>
<key>KeepAlive</key><true/>
<key>ProcessType</key><string>Interactive</string>
<key>AbandonProcessGroup</key><true/>
<key>StandardOutPath</key>` + text(s.LogFile) + `
<key>StandardErrorPath</key>` + text(s.LogFile) + `
</dict></plist>
`)
	return b.Bytes()
}

func text(s string) string { return "<string>" + escape(s) + "</string>" }

func escape(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s)) // A Buffer never fails to write.
	return b.String()
}

// LoginPath asks a fresh login shell for its PATH, so that the service finds the
// same commands as a new Terminal window.
func LoginPath(home, user, shell string) (string, error) {
	cmd := exec.Command(shell, "-lic", `printf '\n`+pathMarker+`%s\n' "$PATH"`)
	cmd.Env = []string{"HOME=" + home, "USER=" + user, "LOGNAME=" + user, "SHELL=" + shell,
		"TERM=dumb", "PATH=/usr/bin:/bin:/usr/sbin:/sbin"}
	timer := time.AfterFunc(shellTimeout, func() { _ = cmd.Process.Kill() })
	defer timer.Stop()
	out, err := cmd.Output()
	// Shell settings may print text or end with an error, so look for the marker.
	for line := range strings.Lines(string(out)) {
		if path, ok := strings.CutPrefix(strings.TrimSpace(line), pathMarker); ok && path != "" {
			return path, nil
		}
	}
	return "", fmt.Errorf("could not read PATH from %s: %v", shell, err)
}
