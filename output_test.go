package main

import (
	"testing"

	"github.com/typedcode/muxer/internal/config"
)

func TestDescribe(t *testing.T) {
	sess := config.Session{
		ID: "shop",
		Windows: []config.PaneNode{
			{Name: "editor", Path: "~/projects/acme-shop", Cmd: []string{"nvim"}},
			{Name: "dev", Split: config.Horizontal, Panes: []config.PaneNode{
				{Path: "~/projects/acme-shop", Cmd: []string{"npm run dev"}},
				{Split: config.Vertical, Panes: []config.PaneNode{
					{Path: "~/projects/acme-shop/docker"},
					{Path: "~/projects/acme-shop", Cmd: []string{"lazygit"}},
				}},
			}},
			{Name: "test", Path: "~/projects/acme-shop", Cmd: []string{"npm run test:watch"}},
		},
	}

	// The example from the README's "--describe output" section.
	want := `shop
├─ editor  (~/projects/acme-shop)  cmd: nvim
├─ dev  [horizontal]
│  ├─ (~/projects/acme-shop)  cmd: npm run dev
│  └─ [vertical]
│     ├─ (~/projects/acme-shop/docker)
│     └─ (~/projects/acme-shop)  cmd: lazygit
└─ test  (~/projects/acme-shop)  cmd: npm run test:watch
`
	if got := Describe(sess); got != want {
		t.Errorf("Describe():\n%s\nwant:\n%s", got, want)
	}
}

func TestListOutput(t *testing.T) {
	sessions := map[string]config.Session{"shop": {}, "blog": {}}

	tests := []struct {
		name string
		cfg  config.Config
		want string
	}{
		{
			name: "defaultSession set",
			cfg:  config.Config{DefaultSession: "shop", Sessions: sessions},
			want: "defaultSession: shop\n\nAvailable sessions:\n\nblog\nshop\n",
		},
		{
			name: "defaultSession unset, always selected",
			cfg: config.Config{
				Always:   config.AlwaysSession{Name: "blog", Selected: true},
				Sessions: sessions,
			},
			want: "defaultSession: not set\nalways: blog (selected)\n\nAvailable sessions:\n\nblog\nshop\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ListOutput(&tt.cfg); got != tt.want {
				t.Errorf("ListOutput():\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}
