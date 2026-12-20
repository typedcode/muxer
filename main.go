package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/spf13/cobra"

	"github.com/typedcode/muxer/internal/config"
	"github.com/typedcode/muxer/internal/session"
	"github.com/typedcode/muxer/internal/tmux"
)

// verifyNoPath is the sentinel NoOptDefVal for --verify when it's passed
// without an explicit path, meaning "use the config path already in
// effect" (the default, or whatever --config points at).
const verifyNoPath = "\x00default"

// version can be set at build time via -ldflags "-X main.version=...".
// Without it, resolveVersion falls back to the module version recorded by
// the Go toolchain (e.g. by `go install github.com/typedcode/muxer@v0.1.0`).
var version = "dev"

// resolveVersion returns the -ldflags version if set, otherwise the module
// version from the embedded build info, otherwise "dev".
func resolveVersion() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			return v
		}
	}
	return version
}

// errReported signals a failure whose explanation has already been printed,
// so main only has to set the exit code.
var errReported = errors.New("error already reported")

func main() {
	if err := newRootCmd().Execute(); err != nil {
		if !errors.Is(err, errReported) {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}
}

// options holds the root command's flag values.
type options struct {
	config   string
	verify   string
	list     bool
	describe string
}

func newRootCmd() *cobra.Command {
	var o options

	root := &cobra.Command{
		Use:               "muxer [session-identifier]",
		Short:             "Build ready-to-use tmux sessions from a declarative JSON configuration",
		Version:           resolveVersion(),
		Args:              cobra.MaximumNArgs(1),
		SilenceUsage:      true,
		SilenceErrors:     true,
		RunE:              o.run,
		ValidArgsFunction: o.completeIdentifiers,
	}

	root.Flags().StringVar(&o.config, "config", "", "use an alternative config file")
	root.Flags().StringVar(&o.verify, "verify", "", "verify the configuration (optionally at a given path) without building any session")
	root.Flags().Lookup("verify").NoOptDefVal = verifyNoPath
	root.Flags().BoolVar(&o.list, "list", false, "list the available session identifiers")
	root.Flags().StringVar(&o.describe, "describe", "", "print a description of a session: its windows and panes")

	_ = root.RegisterFlagCompletionFunc("describe", o.completeIdentifiers)
	_ = root.MarkFlagFilename("config")
	_ = root.MarkFlagFilename("verify")

	return root
}

func (o *options) configPath() string {
	if o.config != "" {
		return o.config
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".config/muxer/muxer.conf"
	}
	return filepath.Join(home, ".config", "muxer", "muxer.conf")
}

func (o *options) completeIdentifiers(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	cfg, err := config.Load(o.configPath())
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return cfg.Identifiers(), cobra.ShellCompDirectiveNoFileComp
}

func (o *options) run(cmd *cobra.Command, args []string) error {
	if cmd.Flags().Changed("verify") {
		return o.runVerify(args)
	}

	path := o.configPath()
	cfg, err := config.Load(path)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("Muxer config not found. %s does not exist.", path)
	}
	if err != nil {
		return err
	}

	if o.list {
		fmt.Print(ListOutput(cfg))
		return nil
	}

	if o.describe != "" {
		sess, err := cfg.Lookup(o.describe)
		if err != nil {
			return explainNotFound(cfg, err)
		}
		fmt.Print(Describe(sess))
		return nil
	}

	identifier := cfg.DefaultSession
	if len(args) == 1 {
		identifier = args[0]
	}
	if identifier == "" {
		fmt.Print(ListOutput(cfg))
		return nil
	}

	runner := session.Runner{Tmux: tmux.CLI{}, Out: os.Stdout}
	return explainNotFound(cfg, runner.Run(cfg, identifier))
}

func (o *options) runVerify(args []string) error {
	// pflag only attaches a value to an optional-value flag via
	// `--verify=path`; `--verify path` (space-separated, as documented)
	// leaves "path" as a plain positional argument instead. Treat that
	// leftover positional as the path too, since --verify never takes a
	// session identifier.
	path := o.verify
	switch {
	case path != verifyNoPath:
		// explicit --verify=path
	case len(args) == 1:
		path = args[0]
	default:
		path = o.configPath()
	}

	problems, err := config.Verify(path)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if len(problems) == 0 {
		return nil
	}
	for _, p := range problems {
		fmt.Fprintln(os.Stderr, p)
	}
	return errReported
}

// explainNotFound prints a notice plus the available sessions when err is a
// *config.NotFoundError, and returns err unchanged otherwise.
func explainNotFound(cfg *config.Config, err error) error {
	var nf *config.NotFoundError
	if !errors.As(err, &nf) {
		return err
	}
	fmt.Fprintf(os.Stderr, "No session '%s' found in config\n\n", nf.Identifier)
	fmt.Print(ListOutput(cfg))
	return errReported
}
