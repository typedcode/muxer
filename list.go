package main

import (
	"strings"

	"github.com/typedcode/muxer/internal/config"
)

// ListOutput renders the current defaultSession and the available session
// identifiers, in the format documented under "--list output" in the
// README. It's used for both `--list` and the no-argument fallback when
// defaultSession is unset.
func ListOutput(cfg *config.Config) string {
	var sb strings.Builder

	if cfg.DefaultSession != "" {
		sb.WriteString("defaultSession: " + cfg.DefaultSession + "\n")
	} else {
		sb.WriteString("defaultSession: not set\n")
	}
	if cfg.Always.Name != "" {
		sb.WriteString("always: " + cfg.Always.Name)
		if cfg.Always.Selected {
			sb.WriteString(" (selected)")
		}
		sb.WriteString("\n")
	}

	sb.WriteString("\nAvailable sessions:\n\n")
	for _, id := range cfg.Identifiers() {
		sb.WriteString(id + "\n")
	}

	return sb.String()
}
