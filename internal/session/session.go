// Package session builds configured tmux sessions and attaches to them.
package session

import (
	"fmt"
	"io"

	"github.com/typedcode/muxer/internal/config"
)

// Tmux is the set of tmux operations muxer needs. tmux.CLI implements it.
type Tmux interface {
	// Run runs a tmux command and returns its trimmed stdout.
	Run(args ...string) (string, error)
	HasSession(name string) bool
	ServerRunning() bool
	// Attach hands the terminal over to the session. On success it
	// replaces the current process and does not return.
	Attach(name string) error
}

// Runner builds sessions from a config and attaches to them.
type Runner struct {
	Tmux Tmux
	// Out receives progress messages ("creating session …").
	Out io.Writer
}

// Run attaches to the session if it's already running, building it from
// the config first if it isn't. If an `always` session is configured, it is
// built (detached) first, unless it is the requested session itself. If the
// `always` session is marked `selected`, muxer attaches to it instead of the
// requested session once both are running. `always` only applies when tmux
// isn't running yet; otherwise it is ignored.
func (r *Runner) Run(cfg *config.Config, identifier string) error {
	sess, err := cfg.Lookup(identifier)
	if err != nil {
		return err
	}
	name := sess.TmuxName()

	var alwaysName string
	if !r.Tmux.ServerRunning() {
		alwaysName, err = r.ensureAlways(cfg, name)
		if err != nil {
			return err
		}
	}

	target := name
	if cfg.Always.Selected && alwaysName != "" {
		target = alwaysName
	}

	if r.Tmux.HasSession(name) {
		fmt.Fprintf(r.Out, "attaching to session %s\n", target)
		return r.Tmux.Attach(target)
	}

	if err := r.create(sess); err != nil {
		return err
	}
	if target != name {
		fmt.Fprintf(r.Out, "attaching to session %s\n", target)
	}
	return r.Tmux.Attach(target)
}

// ensureAlways builds the configured `always` session in the background if
// it isn't running yet, and returns its tmux session name ("" if none is
// configured). It's not built when it resolves to the same tmux session as
// target, so it's never built twice.
func (r *Runner) ensureAlways(cfg *config.Config, target string) (string, error) {
	if cfg.Always.Name == "" {
		return "", nil
	}
	sess, err := cfg.Lookup(cfg.Always.Name)
	if err != nil {
		return "", err
	}

	name := sess.TmuxName()
	if name == target || r.Tmux.HasSession(name) {
		return name, nil
	}
	return name, r.create(sess)
}

func (r *Runner) create(sess config.Session) error {
	fmt.Fprintf(r.Out, "creating session %s\n", sess.TmuxName())
	return build(r.Tmux, sess)
}
