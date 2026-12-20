// Package tmux drives the tmux binary.
package tmux

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// CLI runs tmux commands by invoking the tmux binary.
type CLI struct{}

// Run runs a tmux command and returns its trimmed stdout. tmux's stderr is
// passed through to the user.
func (CLI) Run(args ...string) (string, error) {
	cmd := exec.Command("tmux", args...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("tmux %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// HasSession reports whether a session with the given name exists.
func (CLI) HasSession(name string) bool {
	return exec.Command("tmux", "has-session", "-t", name).Run() == nil
}

// ServerRunning reports whether a tmux server is running with at least one
// session.
func (CLI) ServerRunning() bool {
	return exec.Command("tmux", "list-sessions").Run() == nil
}

// Attach replaces the current process with a tmux client showing the
// session: switch-client when already inside tmux, attach-session
// otherwise — the same way the original script's `exec $command` did.
func (CLI) Attach(name string) error {
	if os.Getenv("TMUX") != "" {
		return execTmux("-2", "switch-client", "-t", name)
	}
	return execTmux("attach-session", "-t", name)
}

func execTmux(args ...string) error {
	bin, err := exec.LookPath("tmux")
	if err != nil {
		return err
	}
	return syscall.Exec(bin, append([]string{"tmux"}, args...), os.Environ())
}
