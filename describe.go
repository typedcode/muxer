package main

import (
	"strings"

	"github.com/typedcode/muxer/internal/config"
)

// Describe renders a session as an indented tree, matching the format shown
// under "--describe output" in the README.
func Describe(sess config.Session) string {
	var sb strings.Builder
	sb.WriteString(sess.ID + "\n")

	n := len(sess.Windows)
	for i, w := range sess.Windows {
		writeNode(&sb, w, "", i == n-1)
	}
	return sb.String()
}

func writeNode(sb *strings.Builder, node config.PaneNode, prefix string, last bool) {
	branch := "├─ "
	childPrefix := prefix + "│  "
	if last {
		branch = "└─ "
		childPrefix = prefix + "   "
	}
	sb.WriteString(prefix + branch + nodeLabel(node) + "\n")

	if node.IsSplit() {
		n := len(node.Panes)
		for i, child := range node.Panes {
			writeNode(sb, child, childPrefix, i == n-1)
		}
	}
}

func nodeLabel(node config.PaneNode) string {
	var parts []string
	if node.Name != "" {
		parts = append(parts, node.Name)
	}
	if node.IsSplit() {
		parts = append(parts, "["+node.Split.String()+"]")
	} else {
		if node.Path != "" {
			parts = append(parts, "("+node.Path+")")
		}
		if len(node.Cmd) > 0 {
			parts = append(parts, "cmd: "+strings.Join(node.Cmd, "; "))
		}
	}
	if len(parts) == 0 {
		return "(pane)"
	}
	return strings.Join(parts, "  ")
}
