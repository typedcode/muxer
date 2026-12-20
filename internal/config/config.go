// Package config loads, validates and models muxer's JSON configuration.
package config

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

// Top-level keys that hold settings rather than sessions.
const (
	keyDefaultSession = "defaultSession"
	keyAlways         = "always"
)

// isReserved reports whether a top-level key is a setting rather than a
// session identifier.
func isReserved(key string) bool {
	return key == keyDefaultSession || key == keyAlways
}

// StringOrSlice accepts either a JSON string or an array of strings and
// always normalizes to a slice.
type StringOrSlice []string

func (s *StringOrSlice) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		if str == "" {
			*s = nil
		} else {
			*s = []string{str}
		}
		return nil
	}

	var arr []string
	if err := json.Unmarshal(data, &arr); err != nil {
		return fmt.Errorf("must be a string or an array of strings")
	}
	*s = arr
	return nil
}

// Direction is the orientation in which a split divides its panes.
type Direction int

const (
	Horizontal Direction = iota
	Vertical
)

// directions maps every accepted spelling of `split` to its Direction.
var directions = map[string]Direction{
	"horizontal": Horizontal,
	"h":          Horizontal,
	"vertical":   Vertical,
	"v":          Vertical,
}

func (d Direction) String() string {
	if d == Vertical {
		return "vertical"
	}
	return "horizontal"
}

func (d *Direction) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	v, ok := directions[s]
	if !ok {
		return fmt.Errorf("unknown split direction %q", s)
	}
	*d = v
	return nil
}

// PaneNode is either a leaf (a concrete tmux pane) or a split (a container
// divided into several panes).
type PaneNode struct {
	Name  string        `json:"name"`
	Path  string        `json:"path"`
	Cmd   StringOrSlice `json:"cmd"`
	Split Direction     `json:"split"`
	Panes []PaneNode    `json:"panes"`
	Size  *float64      `json:"size"`
}

// IsSplit reports whether the node is a split. Validation guarantees that
// every split has at least one pane and that leaves have none.
func (n PaneNode) IsSplit() bool {
	return len(n.Panes) > 0
}

type Session struct {
	// ID is the session's identifier, i.e. its top-level key.
	ID             string        `json:"-"`
	Windows        []PaneNode    `json:"windows"`
	PaneInit       StringOrSlice `json:"paneInit"`
	SelectedWindow string        `json:"selectedWindow"`
	BasePath       string        `json:"basePath"`
	SessionName    string        `json:"sessionName"`
}

// TmuxName is the name of the actual tmux session: `sessionName` if set,
// otherwise the identifier.
func (s Session) TmuxName() string {
	if s.SessionName != "" {
		return s.SessionName
	}
	return s.ID
}

// AlwaysSession configures a session that is started (detached) before
// whichever session muxer is asked to run.
type AlwaysSession struct {
	// Name is the identifier of the always-started session.
	Name string `json:"name"`
	// Selected makes muxer attach to the always session instead of the
	// requested one, once both are running.
	Selected bool `json:"selected"`
}

type Config struct {
	DefaultSession string
	// Always is the session started before every other one; its Name is
	// empty when unset.
	Always   AlwaysSession
	Sessions map[string]Session
}

// NotFoundError is returned when an identifier names no configured session.
type NotFoundError struct {
	Identifier string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("no session %q found in config", e.Identifier)
}

// InvalidError is returned by Load when the config fails validation.
type InvalidError struct {
	Path     string
	Problems []string
}

func (e *InvalidError) Error() string {
	return fmt.Sprintf("%s is invalid:\n  %s", e.Path, strings.Join(e.Problems, "\n  "))
}

// Load reads, validates and decodes the config at path. A config that
// fails validation yields an *InvalidError listing every problem.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	problems, err := validate(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(problems) > 0 {
		return nil, &InvalidError{Path: path, Problems: problems}
	}

	return decode(data)
}

// Verify reads the config at path and returns its validation problems,
// without decoding it. An empty result means the config is valid.
func Verify(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return validate(data)
}

func decode(data []byte) (*Config, error) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(data, &top); err != nil {
		return nil, err
	}

	cfg := &Config{Sessions: map[string]Session{}}
	for key, val := range top {
		var err error
		switch key {
		case keyDefaultSession:
			err = json.Unmarshal(val, &cfg.DefaultSession)
		case keyAlways:
			err = json.Unmarshal(val, &cfg.Always)
		default:
			sess := Session{ID: key}
			err = json.Unmarshal(val, &sess)
			cfg.Sessions[key] = sess
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
	}
	return cfg, nil
}

// Lookup returns the session with the given identifier, or a
// *NotFoundError.
func (c *Config) Lookup(identifier string) (Session, error) {
	sess, ok := c.Sessions[identifier]
	if !ok {
		return Session{}, &NotFoundError{Identifier: identifier}
	}
	return sess, nil
}

// Identifiers returns the session identifiers, alphabetically sorted
// (mirroring jq's default `keys` behaviour that the original bash
// implementation relied on).
func (c *Config) Identifiers() []string {
	return slices.Sorted(maps.Keys(c.Sessions))
}
