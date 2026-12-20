package config

import (
	"os"
	"path/filepath"
	"strings"
)

// ExpandHome expands a leading "~" (alone or followed by "/") to $HOME.
// Other "~" forms such as "~user" are returned unchanged.
func ExpandHome(p string) string {
	if p != "~" && !strings.HasPrefix(p, "~/") {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	return home + p[1:]
}

// ResolvePath resolves a leaf's `path` against the session's `basePath`,
// per the README's "Path resolution" table:
//   - "."           -> basePath itself
//   - "./sub/dir"   -> basePath/sub/dir
//   - "/abs/path"   -> used as-is
//   - "~/from/home" -> expanded to $HOME/from/home, independent of basePath
//   - ""            -> basePath; "" if that's unset too (pane inherits tmux's
//     default working directory)
//
// Anything else is passed through unchanged.
func ResolvePath(raw, basePath string) string {
	switch {
	case raw == "", raw == ".":
		return ExpandHome(basePath)
	case strings.HasPrefix(raw, "./"):
		return filepath.Join(ExpandHome(basePath), strings.TrimPrefix(raw, "./"))
	default:
		return ExpandHome(raw)
	}
}

// LeftmostPath returns the resolved path of the left-most leaf of the
// node's subtree — used as the working directory when a pane is first
// created.
func (n PaneNode) LeftmostPath(basePath string) string {
	if n.IsSplit() {
		return n.Panes[0].LeftmostPath(basePath)
	}
	return ResolvePath(n.Path, basePath)
}
