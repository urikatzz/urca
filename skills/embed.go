// Package skills holds the instructions given to every harness.
package skills

import _ "embed"

// Orchestration is the shared SKILL.md.
//
//go:embed orchestration/SKILL.md
var Orchestration []byte
