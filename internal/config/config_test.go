package config

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "muxer.conf")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoad(t *testing.T) {
	path := writeConfig(t, `{
		"defaultSession": "shop",
		"always": { "name": "notes", "selected": true },
		"notes": {},
		"shop": {
			"sessionName": "Shop",
			"paneInit": "nvm use 20",
			"windows": [
				{ "name": "dev", "split": "v", "panes": [
					{ "cmd": ["a", "b"], "size": 60 },
					{ "path": "./docker" }
				]}
			]
		}
	}`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.DefaultSession != "shop" {
		t.Errorf("DefaultSession = %q", cfg.DefaultSession)
	}
	if cfg.Always != (AlwaysSession{Name: "notes", Selected: true}) {
		t.Errorf("Always = %+v", cfg.Always)
	}
	if got := cfg.Identifiers(); !slices.Equal(got, []string{"notes", "shop"}) {
		t.Errorf("Identifiers() = %v", got)
	}

	shop, err := cfg.Lookup("shop")
	if err != nil {
		t.Fatal(err)
	}
	if shop.ID != "shop" || shop.TmuxName() != "Shop" {
		t.Errorf("ID = %q, TmuxName() = %q", shop.ID, shop.TmuxName())
	}
	if !slices.Equal(shop.PaneInit, []string{"nvm use 20"}) {
		t.Errorf("PaneInit = %v", shop.PaneInit)
	}

	dev := shop.Windows[0]
	if !dev.IsSplit() || dev.Split != Vertical {
		t.Errorf("dev: IsSplit() = %v, Split = %v", dev.IsSplit(), dev.Split)
	}
	if first := dev.Panes[0]; !slices.Equal(first.Cmd, []string{"a", "b"}) || *first.Size != 60 {
		t.Errorf("first pane = %+v", first)
	}

	notes, _ := cfg.Lookup("notes")
	if notes.TmuxName() != "notes" {
		t.Errorf("TmuxName() without sessionName = %q", notes.TmuxName())
	}
}

func TestLoadRejectsInvalidConfig(t *testing.T) {
	path := writeConfig(t, `{ "s": { "windows": [ { "split": "diagonal", "panes": [{}] } ] } }`)

	_, err := Load(path)
	var invalid *InvalidError
	if !errors.As(err, &invalid) {
		t.Fatalf("err = %v, want *InvalidError", err)
	}
	want := []string{`s.windows[0].split: must be "horizontal", "vertical", "h", or "v" (got diagonal)`}
	if !slices.Equal(invalid.Problems, want) {
		t.Errorf("Problems = %q, want %q", invalid.Problems, want)
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "missing.conf"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("err = %v, want os.ErrNotExist", err)
	}
}

func TestLookupNotFound(t *testing.T) {
	cfg := &Config{Sessions: map[string]Session{}}
	_, err := cfg.Lookup("nope")
	var nf *NotFoundError
	if !errors.As(err, &nf) || nf.Identifier != "nope" {
		t.Errorf("err = %v, want *NotFoundError for %q", err, "nope")
	}
}

func TestStringOrSlice(t *testing.T) {
	tests := []struct {
		json string
		want []string
	}{
		{`"one"`, []string{"one"}},
		{`""`, nil},
		{`["a", "b"]`, []string{"a", "b"}},
	}
	for _, tt := range tests {
		var s StringOrSlice
		if err := s.UnmarshalJSON([]byte(tt.json)); err != nil {
			t.Errorf("%s: %v", tt.json, err)
			continue
		}
		if !slices.Equal(s, tt.want) {
			t.Errorf("%s: got %q, want %q", tt.json, s, tt.want)
		}
	}

	var s StringOrSlice
	if err := s.UnmarshalJSON([]byte(`42`)); err == nil {
		t.Error("42: expected an error")
	}
}
