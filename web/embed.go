// Package web holds the built web app.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Files returns the built app.
func Files() (fs.FS, error) { return fs.Sub(dist, "dist") }
