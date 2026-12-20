package config

import "testing"

func TestExpandHome(t *testing.T) {
	t.Setenv("HOME", "/home/u")

	tests := map[string]string{
		"~":         "/home/u",
		"~/notes":   "/home/u/notes",
		"~bob/x":    "~bob/x",
		"/abs/~":    "/abs/~",
		"relative":  "relative",
		"":          "",
		"./~/odd":   "./~/odd",
		"~/":        "/home/u/",
		"~/a/b/../": "/home/u/a/b/../",
	}
	for in, want := range tests {
		if got := ExpandHome(in); got != want {
			t.Errorf("ExpandHome(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestResolvePath(t *testing.T) {
	t.Setenv("HOME", "/home/u")

	tests := []struct {
		raw, base, want string
	}{
		{"", "~/p", "/home/u/p"},
		{"", "", ""},
		{".", "~/p", "/home/u/p"},
		{"./sub/dir", "~/p", "/home/u/p/sub/dir"},
		{"./sub", "/base", "/base/sub"},
		{"/abs/path", "~/p", "/abs/path"},
		{"~/from/home", "/base", "/home/u/from/home"},
		{"plain", "/base", "plain"},
	}
	for _, tt := range tests {
		if got := ResolvePath(tt.raw, tt.base); got != tt.want {
			t.Errorf("ResolvePath(%q, %q) = %q, want %q", tt.raw, tt.base, got, tt.want)
		}
	}
}

func TestLeftmostPath(t *testing.T) {
	node := PaneNode{Split: Horizontal, Panes: []PaneNode{
		{Split: Vertical, Panes: []PaneNode{{Path: "./deep"}, {Path: "/other"}}},
		{Path: "/right"},
	}}
	if got := node.LeftmostPath("/base"); got != "/base/deep" {
		t.Errorf("LeftmostPath() = %q, want %q", got, "/base/deep")
	}
}
