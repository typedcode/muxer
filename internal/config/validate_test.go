package config

import (
	"slices"
	"testing"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name string
		json string
		want []string
	}{
		{
			name: "valid",
			json: `{
				"defaultSession": "s",
				"always": { "name": "s", "selected": false },
				"s": {
					"paneInit": ["a"],
					"selectedWindow": "w",
					"basePath": "~/x",
					"sessionName": "S",
					"windows": [
						{ "name": "w", "split": "horizontal", "size": 50, "panes": [
							{ "path": ".", "cmd": "c" },
							{ "split": "v", "panes": [{}] }
						]}
					]
				}
			}`,
			want: nil,
		},
		{
			name: "top level",
			json: `{ "defaultSession": 3, "always": { "name": "nope", "x": 1, "selected": "y" }, "b": 7 }`,
			want: []string{
				"always.name: no session named \"nope\"",
				"always.selected: must be a boolean",
				"always: unknown field \"x\"",
				"b: must be an object",
				"defaultSession: must be a string",
			},
		},
		{
			name: "unknown references",
			json: `{ "defaultSession": "nope", "always": {}, "s": {} }`,
			want: []string{
				`always: missing "name"`,
				`defaultSession: no session named "nope"`,
			},
		},
		{
			name: "session fields",
			json: `{ "s": { "windows": {}, "paneInit": [1], "selectedWindow": "zz", "basePath": 3, "sessionName": false } }`,
			want: []string{
				"s.basePath: must be a string",
				"s.paneInit: must be a string or an array of strings",
				`s.selectedWindow: no window named "zz" (defined windows: )`,
				"s.sessionName: must be a string",
				"s.windows: must be an array",
			},
		},
		{
			name: "pane nodes",
			json: `{ "s": { "windows": [
				{ "split": "diagonal", "panes": [], "cmd": 1 },
				{ "name": 2, "size": "x", "path": 1, "cmd": [1] },
				{ "panes": [5] },
				{ "split": "h" },
				5
			] } }`,
			want: []string{
				`s.windows[0].panes: must not be empty`,
				`s.windows[0].split: must be "horizontal", "vertical", "h", or "v" (got diagonal)`,
				`s.windows[0]: leaf fields ("path"/"cmd") cannot be combined with split fields ("split"/"panes")`,
				`s.windows[1].cmd: must be a string or an array of strings`,
				`s.windows[1].name: must be a string`,
				`s.windows[1].path: must be a string`,
				`s.windows[1].size: must be a number`,
				`s.windows[2].panes[0]: must be an object`,
				`s.windows[2]: split node is missing "split"`,
				`s.windows[3].panes: must be an array`,
				`s.windows[4]: must be an object`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validate([]byte(tt.json))
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestValidateInvalidJSON(t *testing.T) {
	if _, err := validate([]byte(`{ "x": `)); err == nil {
		t.Error("expected an error for malformed JSON")
	}
}
