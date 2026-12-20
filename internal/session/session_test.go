package session

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/typedcode/muxer/internal/config"
)

// fakeTmux records every command instead of running tmux. Pane-creating
// commands (those asking for #{pane_id}) get sequential IDs %1, %2, ….
type fakeTmux struct {
	serverRunning bool
	sessions      map[string]bool
	commands      []string
	attached      string
	panes         int
}

func (f *fakeTmux) Run(args ...string) (string, error) {
	f.commands = append(f.commands, strings.Join(args, " "))
	if slices.Contains(args, "#{pane_id}") {
		f.panes++
		return fmt.Sprintf("%%%d", f.panes), nil
	}
	return "", nil
}

func (f *fakeTmux) HasSession(name string) bool { return f.sessions[name] }
func (f *fakeTmux) ServerRunning() bool         { return f.serverRunning }

func (f *fakeTmux) Attach(name string) error {
	f.attached = name
	return nil
}

// created returns the names of the sessions created via new-session.
func (f *fakeTmux) created() []string {
	var names []string
	for _, c := range f.commands {
		if fields := strings.Fields(c); fields[0] == "new-session" {
			names = append(names, fields[slices.Index(fields, "-s")+1])
		}
	}
	return names
}

func size(v float64) *float64 { return &v }

func TestBuild(t *testing.T) {
	t.Setenv("HOME", "/home/u")

	sess := config.Session{
		ID:             "shop",
		SessionName:    "Shop",
		BasePath:       "~/shop",
		PaneInit:       []string{"init"},
		SelectedWindow: "dev",
		Windows: []config.PaneNode{
			{Name: "editor", Cmd: []string{"nvim"}}, // no path: basePath applies
			{Name: "dev", Split: config.Horizontal, Panes: []config.PaneNode{
				{Path: ".", Cmd: []string{"a", "b"}, Size: size(60)},
				{Split: config.Vertical, Panes: []config.PaneNode{
					{Path: "./docker"},
					{Name: "git", Path: "/tmp", Cmd: []string{"lazygit"}},
				}},
			}},
		},
	}

	f := &fakeTmux{}
	if err := build(f, sess); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"new-session -d -s Shop -n editor -c /home/u/shop -P -F #{pane_id}",
		"select-pane -t %1 -T editor",
		"send-keys -t %1 init C-m",
		"send-keys -t %1 nvim C-m",
		"new-window -t Shop: -n dev -c /home/u/shop -P -F #{pane_id}",
		"split-window -h -t %2 -c /home/u/shop/docker -l 40% -P -F #{pane_id}",
		"send-keys -t %2 init C-m",
		"send-keys -t %2 a C-m",
		"send-keys -t %2 b C-m",
		"split-window -v -t %3 -c /tmp -l 50% -P -F #{pane_id}",
		"send-keys -t %3 init C-m",
		"select-pane -t %4 -T git",
		"send-keys -t %4 init C-m",
		"send-keys -t %4 lazygit C-m",
		"select-window -t Shop:dev",
	}
	if !slices.Equal(f.commands, want) {
		t.Errorf("commands:\n%s\nwant:\n%s", strings.Join(f.commands, "\n"), strings.Join(want, "\n"))
	}
}

func TestBuildWithoutWindows(t *testing.T) {
	t.Setenv("HOME", "/home/u")

	tests := []struct {
		sess config.Session
		want string
	}{
		{config.Session{ID: "bare"}, "new-session -s bare -n bare -d"},
		{config.Session{ID: "bare", BasePath: "~/p"}, "new-session -s bare -n bare -d -c /home/u/p"},
	}
	for _, tt := range tests {
		f := &fakeTmux{}
		if err := build(f, tt.sess); err != nil {
			t.Fatal(err)
		}
		if want := []string{tt.want}; !slices.Equal(f.commands, want) {
			t.Errorf("commands = %q, want %q", f.commands, want)
		}
	}
}

func TestRun(t *testing.T) {
	cfg := &config.Config{
		Sessions: map[string]config.Session{
			"shop":  {ID: "shop"},
			"notes": {ID: "notes", SessionName: "Notes"},
		},
	}
	withAlways := func(selected bool) *config.Config {
		c := *cfg
		c.Always = config.AlwaysSession{Name: "notes", Selected: selected}
		return &c
	}

	tests := []struct {
		name         string
		cfg          *config.Config
		identifier   string
		tmux         fakeTmux
		wantCreated  []string
		wantAttached string
	}{
		{
			name:         "builds and attaches",
			cfg:          cfg,
			identifier:   "shop",
			wantCreated:  []string{"shop"},
			wantAttached: "shop",
		},
		{
			name:         "attaches to a running session",
			cfg:          cfg,
			identifier:   "shop",
			tmux:         fakeTmux{serverRunning: true, sessions: map[string]bool{"shop": true}},
			wantAttached: "shop",
		},
		{
			name:         "starts always first",
			cfg:          withAlways(false),
			identifier:   "shop",
			wantCreated:  []string{"Notes", "shop"},
			wantAttached: "shop",
		},
		{
			name:         "attaches to a selected always",
			cfg:          withAlways(true),
			identifier:   "shop",
			wantCreated:  []string{"Notes", "shop"},
			wantAttached: "Notes",
		},
		{
			name:         "builds always only once when requested",
			cfg:          withAlways(true),
			identifier:   "notes",
			wantCreated:  []string{"Notes"},
			wantAttached: "Notes",
		},
		{
			name:         "ignores always when tmux is running",
			cfg:          withAlways(true),
			identifier:   "shop",
			tmux:         fakeTmux{serverRunning: true},
			wantCreated:  []string{"shop"},
			wantAttached: "shop",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := Runner{Tmux: &tt.tmux, Out: io.Discard}
			if err := r.Run(tt.cfg, tt.identifier); err != nil {
				t.Fatal(err)
			}
			if got := tt.tmux.created(); !slices.Equal(got, tt.wantCreated) {
				t.Errorf("created %q, want %q", got, tt.wantCreated)
			}
			if tt.tmux.attached != tt.wantAttached {
				t.Errorf("attached %q, want %q", tt.tmux.attached, tt.wantAttached)
			}
		})
	}
}

func TestRunUnknownSession(t *testing.T) {
	f := &fakeTmux{}
	r := Runner{Tmux: f, Out: io.Discard}
	err := r.Run(&config.Config{}, "nope")

	var nf *config.NotFoundError
	if !errors.As(err, &nf) {
		t.Fatalf("err = %v, want *config.NotFoundError", err)
	}
	if len(f.commands) > 0 || f.attached != "" {
		t.Errorf("tmux was touched: commands %q, attached %q", f.commands, f.attached)
	}
}
