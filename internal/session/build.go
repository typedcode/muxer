package session

import (
	"fmt"

	"github.com/typedcode/muxer/internal/config"
)

// builder renders a session's windows and panes into tmux.
type builder struct {
	tmux     Tmux
	basePath string
	paneInit []string
}

// build creates every window/pane of the session, detached, but does not
// attach to it.
func build(t Tmux, sess config.Session) error {
	name := sess.TmuxName()
	basePath := config.ExpandHome(sess.BasePath)

	if len(sess.Windows) == 0 {
		args := []string{"new-session", "-s", name, "-n", name, "-d"}
		if basePath != "" {
			args = append(args, "-c", basePath)
		}
		_, err := t.Run(args...)
		return err
	}

	b := builder{
		tmux:     t,
		basePath: basePath,
		paneInit: sess.PaneInit,
	}

	for i, window := range sess.Windows {
		var args []string
		if i == 0 {
			args = []string{"new-session", "-d", "-s", name, "-n", window.Name}
		} else {
			args = []string{"new-window", "-t", name + ":", "-n", window.Name}
		}
		pane, err := b.newPane(args, window)
		if err != nil {
			return err
		}
		if err := b.render(pane, window); err != nil {
			return err
		}
	}

	if sess.SelectedWindow != "" {
		// Best-effort: mirrors the original script, which suppresses errors
		// here so an invalid selectedWindow doesn't abort an otherwise
		// successfully built session.
		_, _ = t.Run("select-window", "-t", name+":"+sess.SelectedWindow)
	}

	return nil
}

// newPane runs a pane-creating tmux command (new-session, new-window,
// split-window) with the working directory of node's left-most leaf and
// returns the new pane's ID.
func (b *builder) newPane(args []string, node config.PaneNode, extra ...string) (string, error) {
	if path := node.LeftmostPath(b.basePath); path != "" {
		args = append(args, "-c", path)
	}
	args = append(args, extra...)
	args = append(args, "-P", "-F", "#{pane_id}")
	return b.tmux.Run(args...)
}

// render renders a pane node into an already-created tmux pane (identified
// by paneID, already created with the correct cwd).
func (b *builder) render(paneID string, node config.PaneNode) error {
	if !node.IsSplit() {
		return b.renderLeaf(paneID, node)
	}

	// The first child keeps the originating pane; every further child is
	// split off the previously created one.
	panes := []string{paneID}
	for i, pct := range splitPercents(node.Panes) {
		child := node.Panes[i+1]
		args := []string{"split-window", splitFlag(node.Split), "-t", panes[i]}
		pane, err := b.newPane(args, child, "-l", fmt.Sprintf("%d%%", pct))
		if err != nil {
			return err
		}
		panes = append(panes, pane)
	}

	for i, child := range node.Panes {
		if err := b.render(panes[i], child); err != nil {
			return err
		}
	}
	return nil
}

func (b *builder) renderLeaf(paneID string, node config.PaneNode) error {
	if node.Name != "" {
		_, _ = b.tmux.Run("select-pane", "-t", paneID, "-T", node.Name)
	}

	for _, lines := range [][]string{b.paneInit, node.Cmd} {
		for _, line := range lines {
			if line == "" {
				continue
			}
			if _, err := b.tmux.Run("send-keys", "-t", paneID, line, "C-m"); err != nil {
				return err
			}
		}
	}
	return nil
}

func splitFlag(d config.Direction) string {
	if d == config.Vertical {
		return "-v"
	}
	return "-h"
}
