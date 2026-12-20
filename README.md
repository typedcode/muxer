<p align="center">
  <img src="logo.png" alt="muxer" width="282">
</p>

# muxer

`muxer` is a small command-line tool, written in Go, that builds ready-to-use
[tmux](https://github.com/tmux/tmux) sessions from a declarative JSON
configuration: windows, arbitrarily nested pane layouts, a working directory per
pane, and startup commands. If the session already exists, `muxer` simply
attaches to it.

## Requirements

- `tmux` (to run)
- `go` 1.26 or newer (to build)

## Installation

`muxer` is installed from source. There are two ways to do it.

### With `go install`

```bash
go install github.com/typedcode/muxer@latest
```

This downloads the sources, builds `muxer`, and puts the binary in
`$(go env GOPATH)/bin` (or `$GOBIN`, if set). Make sure that directory is on
your `PATH`.

### Clone and build

```bash
git clone https://github.com/typedcode/muxer.git
cd muxer
go build -o muxer .
```

Then move the resulting `muxer` binary to any directory on your `PATH`.

The configuration is expected at `~/.config/muxer/muxer.conf` by default.

### Shell completion

`muxer` is built with [Cobra](https://github.com/spf13/cobra), so it can
generate its own completion script for bash, zsh, fish, or PowerShell:

```bash
# bash, system-wide
muxer completion bash > /etc/bash_completion.d/muxer

# bash, per-user
muxer completion bash > ~/.local/share/bash-completion/completions/muxer
```

Completion covers the documented flags (`--config`, `--verify`, `--list`,
`--describe`) and the positional `<session-identifier>` argument, completed
from the identifiers in the active config (excluding `defaultSession` and `always`).

## Usage

```bash
muxer <session-identifier>                    # build the session (or attach if it is running)
muxer                                         # no argument: start defaultSession, or list sessions if unset
muxer --config <path> <session-identifier>    # use an alternative config file
```

Behaviour when called with a session identifier:

- **Session already running** → `muxer` attaches to it (or switches with
  `switch-client` if you are already inside tmux).
- **Session does not exist yet** → `muxer` builds it from the config and then
  attaches.
- **Identifier not found in the config** → an error plus the list of available
  sessions.
- **`always` set in the config and tmux not running yet** → the `always`
  session is built first (in the background), then the requested session is built or
  attached as above. If the requested session *is* the `always` session, it is
  only built once. If `always.selected` is `true`, `muxer` then attaches to the
  `always` session instead of the requested one (both are running either way).
  If tmux is already running (any tmux session exists, e.g. when you're
  inside tmux), `always` is ignored entirely: `muxer` only builds/attaches to
  the requested session.

Behaviour when called without a session identifier:

- **`defaultSession` set in the config** → `muxer` builds/attaches to that
  session, exactly as if its identifier had been passed explicitly.
- **`defaultSession` not set** → `muxer` prints a notice that no default
  session is configured, then lists the available sessions.

### Options

| Option | Meaning |
| ------ | ------- |
| `--config <path>` | Use an alternative config file instead of the default `~/.config/muxer/muxer.conf`. Handy for testing a configuration without touching your production file. |
| `--verify [path]` | Verify the configuration (default config path, or the given path) without building any session. See [Validation](#validation). |
| `--list` | Print the current `defaultSession` and the available session identifiers, regardless of whether `defaultSession` is set. See [`--list` output](#--list-output). |
| `--describe <session-identifier>` | Print a description of a session: its windows and panes. See [`--describe` output](#--describe-output). |

### Validation

`--verify` performs structural checks against the config. On success it exits
`0` and prints nothing. On failure it prints one line per problem — each
naming the exact location and what's wrong — to stderr, and exits `1`:

```
shop.selectedWindow: no window named "prod" (defined windows: editor, dev, test)
shop.windows[1].panes[0].split: must be "horizontal", "vertical", "h", or "v" (got diagonal)
```

The same checks run every time `muxer` loads its config: if any fails,
`muxer` lists the problems and exits `1` without touching tmux.

Checks performed:

- The file is valid JSON and a top-level object.
- `defaultSession`, if present, is a string naming an existing session identifier.
- `always`, if present, is an object whose `name` is a string naming an
  existing session identifier and whose optional `selected` is a boolean; no
  other fields are allowed.
- Each session's `windows`, if present, is an array of pane nodes.
- Each pane node is unambiguously a leaf or a split: leaf-only fields
  (`path`, `cmd`) and split-only fields (`split`, `panes`) don't mix on the
  same node.
- `split` is one of `"horizontal"`, `"vertical"`, `"h"`, `"v"`.
- `panes` (on a split) is a non-empty array.
- `cmd` and `paneInit` are a string or an array of strings.
- `size`, if present, is a number.
- `selectedWindow`, if present, names an existing window in that session.

### `--list` output

`--list` first prints the current `defaultSession`, then the available
session identifiers:

```
defaultSession: shop

Available sessions:

blog
shop
```

If `always` is set, it's shown on its own line below `defaultSession`
(`always: <identifier>`, followed by ` (selected)` if `always.selected` is
`true`); otherwise that line is omitted.

If `defaultSession` is unset:

```
defaultSession: not set

Available sessions:

blog
shop
```

The same format is used for the notice `muxer` prints when it's called with
no session identifier and no `defaultSession` is set (see
[Usage](#usage)).

### `--describe` output

`--describe <session-identifier>` prints an indented tree of the session's
windows and panes — each node's name, path, split direction, and command(s).
For example, describing `shop` from the [Example](#example) config below:

```
shop
├─ editor  (~/projects/acme-shop)  cmd: nvim
├─ dev  [horizontal]
│  ├─ (~/projects/acme-shop)  cmd: npm run dev
│  └─ [vertical]
│     ├─ (~/projects/acme-shop/docker)
│     └─ (~/projects/acme-shop)  cmd: lazygit
└─ test  (~/projects/acme-shop)  cmd: npm run test:watch
```

## Configuration

The config is a JSON object. Every top-level key is a **session identifier**,
except for the optional `defaultSession` and `always` keys described below. A session
contains a `windows` array; each window is a **pane node**.

A session identifier is what you pass on the command line, what
`defaultSession` refers to, and what the session is looked up by in the
config. It is *not* necessarily the name of the resulting tmux session — see
`sessionName` in [Session fields](#session-fields).

### Top-level fields

| Field            | Type              | Meaning                                                                 |
| ---------------- | ----------------- | ------------------------------------------------------------------------ |
| `defaultSession` | string (optional) | Identifier of the session to build/attach when `muxer` is called with no session identifier. If unset, `muxer` prints a notice and lists the available sessions. |
| `always`         | object (optional) | A session that is always started together with the first one: when `muxer` builds or attaches to a session while tmux isn't running yet, it first builds this one in the background. If tmux is already running, `always` is ignored. It is never built twice, e.g. when it is itself the requested session. Fields: `name` (string, required) — the session identifier; `selected` (boolean, optional, default `false`) — if `true`, `muxer` attaches to the `always` session instead of the requested one once both are running. |

```json
{
  "always": { "name": "notes" },
  "defaultSession": "shop",
  "notes": { "windows": [{ "name": "notes", "path": "~/notes", "cmd": "nvim" }] },
  "shop": { "windows": [{ "name": "editor", "path": "~/projects/acme-shop" }] }
}
```

With this config and tmux not yet running, `muxer shop` (or plain `muxer`)
first creates `notes` in the background, then builds and attaches to `shop`. `muxer notes` builds `notes`
once and attaches to it.

With `"always": { "name": "notes", "selected": true }`, `muxer shop` still
creates both sessions, but attaches to `notes` rather than `shop`. Once tmux is
running, `muxer <identifier>` ignores `always` and just builds/attaches to the
requested session.

`defaultSession` and `always` are special keys, not session identifiers
themselves — they never appear among the listed session identifiers (in
`--list` or the fallback listing), though their values are shown as header
lines by both. See
[`--list` output](#--list-output).

### Pane nodes

A pane node is either a **leaf** (a concrete tmux pane) or a **split** (a
container that is divided into several panes).

**Leaf:**

| Field  | Type                        | Meaning                                                       |
| ------ | --------------------------- | ------------------------------------------------------------- |
| `name` | string (optional)           | Window name (top level) or pane title.                        |
| `path` | string (optional)           | Working directory. See [Path resolution](#path-resolution).   |
| `cmd`  | string \| string[] (opt.)   | Startup command(s). Multiple entries = multiple lines (below).|

**Split:**

| Field   | Type                          | Meaning                                              |
| ------- | ----------------------------- | ---------------------------------------------------- |
| `name`  | string (optional)             | Window name (only relevant at the top level).        |
| `split` | `"horizontal"` \| `"vertical"` (also `h`/`v`) | Split direction.                     |
| `panes` | pane node[]                   | Child panes; themselves leaves or splits.            |
| `size`  | number (optional)             | Size of this pane as a percentage of its parent split. |

Splits can be nested to any depth. By default sibling panes are sized evenly;
set `size` on individual panes to override this — panes without `size` evenly
divide whatever space is left after the sized ones are accounted for.

### Session fields

| Field            | Type                       | Meaning                                                                |
| ---------------- | -------------------------- | ---------------------------------------------------------------------- |
| `windows`        | pane node[] (optional)     | The windows of the session. If omitted (or empty), `muxer` creates a single bare window named after the session and skips `paneInit`/`selectedWindow`. |
| `paneInit`       | string \| string[] (opt.)  | Setup command(s) run **before** `cmd` in **every** leaf pane.          |
| `selectedWindow` | string (optional)          | Name of the window that is active after the build (otherwise the first).|
| `basePath`       | string (optional)          | Base directory for this session's panes, and the working directory of every pane without its own `path`. A leading `~` is expanded to `$HOME`. See [Path resolution](#path-resolution). |
| `sessionName`    | string (optional)          | Name of the actual tmux session. Defaults to the session's identifier (its top-level key) if unset. Lets the identifier and the visible tmux session name differ — e.g. to use spaces or characters tmux's own identifiers don't allow. |

### Path resolution

A leaf's `path` is resolved against the session's `basePath` as follows:

| `path`               | Resolves to                                  |
| --------------------- | --------------------------------------------- |
| `"."`                  | `basePath` itself.                            |
| `"./sub/dir"`          | `basePath/sub/dir`.                           |
| `"/abs/olute/path"`    | Used as-is (absolute).                        |
| `"~/from/home"`        | Expanded to `$HOME/from/home` (independent of `basePath`). |
| omitted                | `basePath`; if that isn't set either, the pane inherits tmux's default working directory. |

`basePath` itself is optional; a `.`-based `path` without a `basePath` set has
no defined base and should be avoided. With `basePath` set, `"path": "."` and
an omitted `path` are equivalent.

Example:

```json
{
  "weather": {
    "basePath": "~/projects/weather-app",
    "windows": [
      { "name": "editor", "path": ".", "cmd": "nvim" },
      { "name": "docs", "path": "./docs" },
      { "name": "ui-kit", "path": "~/projects/ui-kit" }
    ]
  }
}
```

## How rendering works

1. **Pane first, command second.** Each pane is created with its working
   directory already set (`tmux ... -c <path>`), so the shell *starts* in the
   right directory. **Only afterwards** are `paneInit` and `cmd` typed into that
   shell via `send-keys`. `paneInit`/`cmd` therefore always run in the pane's
   path.
2. **Working directory = left-most leaf.** A newly created pane takes the `path`
   of the left-most leaf in its subtree as its cwd. Because the first child of a
   split always "keeps" the originating pane, every leaf ends up in its own
   `path`.
3. **`cmd` as a string or an array.** A string is a single command. An array
   sends each entry as its own line (its own Enter) — e.g.
   `["nvm use 20", "npm run dev"]`. Note: separate lines are independent; if the
   second command should run only when the first succeeds, use a single entry
   with `&&`: `["nvm use 20 && npm run dev"]`.
4. **`paneInit` runs in every pane.** It is prepended to the commands of each
   leaf. Useful for setup that should be identical everywhere — for example a
   uniform Node version per session (`"paneInit": "nvm use 20"`). Background:
   `nvm use` takes effect **per shell**, and each pane is its own shell — a
   one-off command before the session is built would not reach the panes, but
   `paneInit` does.

> For `send-keys` commands such as `nvm`/`fnm` to work, they must be available in
> the pane's interactive shell (typically via `.bashrc`).

## Example

```json
{
  "shop": {
    "paneInit": "nvm use 20",
    "selectedWindow": "dev",
    "windows": [
      {
        "name": "editor",
        "path": "~/projects/acme-shop",
        "cmd": "nvim"
      },
      {
        "name": "dev",
        "split": "horizontal",
        "panes": [
          {
            "path": "~/projects/acme-shop",
            "cmd": "npm run dev"
          },
          {
            "split": "vertical",
            "panes": [
              {
                "path": "~/projects/acme-shop/docker"
              },
              {
                "path": "~/projects/acme-shop",
                "cmd": "lazygit"
              }
            ]
          }
        ]
      },
      {
        "name": "test",
        "path": "~/projects/acme-shop",
        "cmd": ["npm run test:watch"]
      }
    ]
  },
  "blog": {
    "windows": [
      { "name": "blog", "path": "~/projects/hello-blog" }
    ]
  }
}
```

Running …

```bash
muxer shop
```

… creates three windows. Every pane runs `nvm use 20` first; the `dev` window is
a horizontal split with `npm run dev` on the left and a vertical sub-split on the
right with `lazygit` at the bottom; the `test` window starts `npm run test:watch`.
The `dev` window is active after the build.
