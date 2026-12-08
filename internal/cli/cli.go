// Package cli is the plz command-line interface.
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"text/tabwriter"

	"github.com/salotz/plaze/internal/api"
	"github.com/salotz/plaze/internal/catalog"
	"github.com/salotz/plaze/internal/config"
	"github.com/salotz/plaze/internal/envvars"
	"github.com/salotz/plaze/internal/launch"
	"github.com/salotz/plaze/internal/model"
	"github.com/salotz/plaze/internal/play"
	"github.com/salotz/plaze/internal/render"
	"github.com/salotz/plaze/internal/version"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// IO bundles process streams.
type IO struct {
	In  io.Reader
	Out io.Writer
	Err io.Writer
}

// DefaultIO uses process stdio.
func DefaultIO() IO {
	return IO{In: os.Stdin, Out: os.Stdout, Err: os.Stderr}
}

type flags struct {
	dryRun    bool
	printOnly bool
	fallback  bool
	quiet     bool
	verbose   bool
	noColor   bool
	plain     bool
	model     string
	output    string
	playPath  []string
}

// NewRoot builds the cobra command tree.
func NewRoot(streams IO) *cobra.Command {
	var f flags
	root := &cobra.Command{
		Use:   "plz",
		Short: "Please do this: launch a named agent play",
		Long: `plz is the plaze launcher. Run a play by name:

  plz run spellcheck README.md
  plz run salotz/zypper-dup-digest
  plz list
  plz show spellcheck

A play is a named, repeatable agent job. The catalog is the stable object.
The agent backend is ACP (Agent Client Protocol). Goose is the default
ACP server (goose acp).

` + envvars.FormatRootHelp(),
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
	root.SetIn(streams.In)
	root.SetOut(streams.Out)
	root.SetErr(streams.Err)

	pf := root.PersistentFlags()
	pf.BoolVarP(&f.dryRun, "dry-run", "n", false, "Print the launch plan and do not run")
	pf.BoolVar(&f.printOnly, "print", false, "Print the expanded prompt; do not start an agent")
	pf.BoolVar(&f.fallback, "fallback", false, "Use the play's fallback model")
	pf.BoolVarP(&f.quiet, "quiet", "q", false, "Suppress non-essential stderr")
	pf.BoolVarP(&f.verbose, "verbose", "v", false, "Show ACP agent stderr and tool-call notices")
	pf.BoolVar(&f.noColor, "no-color", false, "Disable color")
	pf.BoolVar(&f.plain, "plain", false, "Write raw Markdown even when stdout is a TTY")
	pf.StringVar(&f.model, "model", "", "Model id listed on the play (or 'fallback')")
	pf.StringVarP(&f.output, "output", "o", "", "Output format: json|yaml|table")
	pf.StringSliceVar(&f.playPath, "play-path", nil, "Extra play package root (repeatable, highest priority)")

	root.AddCommand(newRunCmd(streams, &f))
	root.AddCommand(newListCmd(streams, &f))
	root.AddCommand(newShowCmd(streams, &f))
	root.AddCommand(newWhichCmd(streams, &f))
	root.AddCommand(newDoctorCmd(streams, &f))
	root.AddCommand(newEnvvarsCmd(streams, &f))
	root.AddCommand(newVersionCmd(streams))

	help := &cobra.Command{
		Use:   "help [play|command]",
		Short: "Help about plz, a subcommand, or a play",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return root.Help()
			}
			if args[0] == "envvars" {
				_, err := fmt.Fprint(streams.Out, envvars.FormatFullReference())
				return err
			}
			c, _, err := root.Find([]string{args[0]})
			if err == nil && c != nil && c != root && c.Name() == args[0] {
				return c.Help()
			}
			return runShow(streams, f, args[0], true)
		},
	}
	root.SetHelpCommand(help)

	return root
}

// Execute runs plz with process args.
func Execute(ctx context.Context, streams IO, args []string) error {
	root := NewRoot(streams)
	root.SetArgs(args)
	err := root.ExecuteContext(ctx)
	if err == nil {
		return nil
	}
	msg := err.Error()
	if strings.Contains(msg, "unknown command") {
		return fmt.Errorf("%s; to launch a play: plz run <play>", msg)
	}
	return err
}

func newRunCmd(streams IO, f *flags) *cobra.Command {
	return &cobra.Command{
		Use:   "run <play> [args...]",
		Short: "Launch a play over ACP",
		Long: `Launch a named play. The agent reply is printed; ACP/Goose banners are not.

Examples:
  plz run spellcheck README.md
  plz run --print salotz/summarize-log
  plz run --dry-run zypper-dup-digest
  cat notes.txt | plz run journal-capture
`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runPlay(cmd.Context(), streams, *f, args[0], args[1:])
		},
	}
}

func newListCmd(streams IO, f *flags) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"catalog", "ls"},
		Short:   "List plays in the catalog",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cat, err := loadCat(*f)
			if err != nil {
				return err
			}
			if isStructured(f.output) {
				list := api.PlayList{APIVersion: api.APIVersion, Kind: api.KindList}
				for _, p := range cat.Plays {
					list.Items = append(list.Items, api.FromPlay(p, cat.ShortUnique(p.Name), false))
				}
				return writeStructured(streams.Out, f.output, list)
			}
			tw := tabwriter.NewWriter(streams.Out, 0, 0, 2, ' ', 0)
			fmt.Fprintln(tw, "NAME\tSHORT\tTITLE\tMODE")
			for _, p := range cat.Plays {
				short := ""
				if cat.ShortUnique(p.Name) {
					short = p.Name
				}
				fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", p.FQ(), short, p.DisplayTitle(), p.Mode)
			}
			return tw.Flush()
		},
	}
}

func newShowCmd(streams IO, f *flags) *cobra.Command {
	return &cobra.Command{
		Use:   "show <play>",
		Short: "Show one play (metadata and body)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runShow(streams, *f, args[0], false)
		},
	}
}

func newWhichCmd(streams IO, f *flags) *cobra.Command {
	return &cobra.Command{
		Use:   "which <play>",
		Short: "Print the source path of a play",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cat, err := loadCat(*f)
			if err != nil {
				return err
			}
			p, err := cat.Resolve(args[0])
			if err != nil {
				return err
			}
			fmt.Fprintln(streams.Out, p.Source.Kind+"\t"+p.Source.Path)
			return nil
		},
	}
}

func newDoctorCmd(streams IO, f *flags) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check config, catalog, and ACP agent",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			cat, err := catalog.Load(cfg, catalog.Options{ExtraRoots: f.playPath})
			if err != nil {
				return err
			}
			fmt.Fprintf(streams.Out, "plz %s\n", version.String())
			fmt.Fprintf(streams.Out, "config dir:  %s\n", config.ConfigDir())
			fmt.Fprintf(streams.Out, "config file: %s\n", config.ConfigFile())
			fmt.Fprintf(streams.Out, "data dir:    %s\n", config.DataDir())
			fmt.Fprintln(streams.Out, "search path:")
			for _, r := range cat.Roots {
				fmt.Fprintf(streams.Out, "  %-8s %s\n", r.Kind, r.Path)
			}
			fmt.Fprintf(streams.Out, "plays: %d\n", len(cat.Plays))
			if len(cat.Shadowed) > 0 {
				fmt.Fprintf(streams.Out, "shadowed FQ names: %d\n", len(cat.Shadowed))
				for _, s := range cat.Shadowed {
					fmt.Fprintf(streams.Out, "  %s winner=%s loser=%s\n", s.FQ, s.Winner.Path, s.Loser.Path)
				}
			}
			argv := config.ACPArgv(cfg)
			fmt.Fprintf(streams.Out, "acp argv: %s\n", strings.Join(argv, " "))
			if len(argv) > 0 {
				path, err := exec.LookPath(argv[0])
				if err != nil {
					fmt.Fprintf(streams.Out, "acp binary: %s not on PATH\n", argv[0])
				} else {
					fmt.Fprintf(streams.Out, "acp binary: %s\n", path)
				}
			}
			return nil
		},
	}
}

func newEnvvarsCmd(streams IO, f *flags) *cobra.Command {
	return &cobra.Command{
		Use:   "envvars",
		Short: "Print plaze-relevant environment values for this process",
		Long:  envvars.FormatFullReference(),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if isStructured(f.output) {
				type row struct {
					Name  string `json:"name" yaml:"name"`
					Set   bool   `json:"set" yaml:"set"`
					Value string `json:"value,omitempty" yaml:"value,omitempty"`
				}
				var rows []row
				for _, v := range envvars.All() {
					val, ok := os.LookupEnv(v.Name)
					r := row{Name: v.Name, Set: ok}
					if ok {
						r.Value = val
					}
					rows = append(rows, r)
				}
				return writeStructured(streams.Out, f.output, rows)
			}
			return envvars.WriteLive(streams.Out)
		},
	}
}

func newVersionCmd(streams IO) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print plz version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			fmt.Fprintln(streams.Out, "plz "+version.String())
			return nil
		},
	}
}

func runShow(streams IO, f flags, raw string, helpStyle bool) error {
	cat, err := loadCat(f)
	if err != nil {
		return err
	}
	p, err := cat.Resolve(raw)
	if err != nil {
		return err
	}
	if isStructured(f.output) {
		return writeStructured(streams.Out, f.output, api.FromPlay(p, cat.ShortUnique(p.Name), true))
	}
	short := p.Name
	if !cat.ShortUnique(p.Name) {
		short = "(not unique; use " + p.FQ() + ")"
	}
	fmt.Fprintf(streams.Out, "%s\n", p.DisplayTitle())
	fmt.Fprintf(streams.Out, "  uri:         %s\n", p.URI())
	fmt.Fprintf(streams.Out, "  fq:          %s\n", p.FQ())
	fmt.Fprintf(streams.Out, "  dotted:      %s\n", p.Dotted())
	fmt.Fprintf(streams.Out, "  short:       %s\n", short)
	fmt.Fprintf(streams.Out, "  runtime:     %s\n", p.Runtime)
	fmt.Fprintf(streams.Out, "  mode:        %s\n", p.Mode)
	fmt.Fprintf(streams.Out, "  source:      %s %s\n", p.Source.Kind, p.Source.Path)
	fmt.Fprintf(streams.Out, "  description: %s\n", p.SummaryLine())
	fmt.Fprintln(streams.Out, "  models:")
	for _, m := range p.Models {
		fmt.Fprintf(streams.Out, "    - %s:%s (%s)\n", m.Provider, m.ID, m.Role)
	}
	if len(p.Arguments) > 0 {
		fmt.Fprintln(streams.Out, "  arguments:")
		for _, a := range p.Arguments {
			req := ""
			if a.Required {
				req = " (required)"
			}
			fmt.Fprintf(streams.Out, "    - %s%s: %s\n", a.Name, req, a.Description)
		}
	}
	if len(p.Examples) > 0 {
		fmt.Fprintln(streams.Out, "  examples:")
		for _, e := range p.Examples {
			fmt.Fprintf(streams.Out, "    %s\n", e.Command)
			if e.Description != "" {
				fmt.Fprintf(streams.Out, "      %s\n", e.Description)
			}
		}
	}
	if !helpStyle {
		fmt.Fprintln(streams.Out, "\n--- body ---")
		fmt.Fprintln(streams.Out, p.Body)
	}
	return nil
}

func runPlay(ctx context.Context, streams IO, f flags, raw string, argv []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	cat, err := catalog.Load(cfg, catalog.Options{ExtraRoots: f.playPath})
	if err != nil {
		return err
	}
	p, err := cat.Resolve(raw)
	if err != nil {
		return err
	}
	if miss := p.MissingRequired(argv); len(miss) > 0 && !f.dryRun && !f.printOnly {
		var names []string
		for _, a := range miss {
			names = append(names, a.Name)
		}
		return fmt.Errorf("%s missing required argument(s): %s\n\nSee: plz show %s", p.FQ(), strings.Join(names, ", "), p.FQ())
	}
	choice, err := model.Select(p, f.model, f.fallback)
	if err != nil {
		return err
	}
	stdin := ""
	if in, ok := streams.In.(*os.File); ok {
		st, err := in.Stat()
		if err == nil && st.Mode()&os.ModeCharDevice == 0 {
			b, err := io.ReadAll(in)
			if err != nil {
				return err
			}
			stdin = string(b)
		}
	} else if streams.In != nil && streams.In != os.Stdin {
		if buf, ok := streams.In.(*bytes.Buffer); ok && buf.Len() > 0 {
			stdin = buf.String()
		}
	}

	req := launch.Request{
		Play:          p,
		Args:          argv,
		CWD:           play.DefaultCWD(),
		Stdin:         stdin,
		Model:         choice,
		ACPCommand:    config.ACPArgv(cfg),
		Verbose:       f.verbose,
		DryRun:        f.dryRun,
		PrintOnly:     f.printOnly,
		OverrideModel: choice.Override,
		Render: render.Options{
			Color:      !f.noColor,
			ForcePlain: f.plain,
		},
	}

	if f.dryRun {
		plan, err := launch.Prepare(req)
		if err != nil {
			return err
		}
		if isStructured(f.output) {
			doc := api.LaunchPlan{
				APIVersion: api.APIVersion,
				Kind:       api.KindPlan,
				Play:       p.FQ(),
				Runtime:    plan.Runtime,
				Mode:       plan.Mode,
				Model:      api.Model{ID: choice.Model.ID, Provider: choice.Model.Provider, Role: choice.Model.Role},
				ModelWhy:   choice.Reason,
				CWD:        plan.CWD,
				Args:       argv,
				Command:    plan.Command,
				Prompt:     plan.Prompt,
			}
			return writeStructured(streams.Out, f.output, doc)
		}
		fmt.Fprintf(streams.Out, "play:    %s\n", p.FQ())
		fmt.Fprintf(streams.Out, "runtime: %s\n", plan.Runtime)
		fmt.Fprintf(streams.Out, "mode:    %s\n", plan.Mode)
		fmt.Fprintf(streams.Out, "model:   %s (%s)\n", model.Spec(choice.Model), choice.Reason)
		fmt.Fprintf(streams.Out, "cwd:     %s\n", plan.CWD)
		if len(plan.Command) > 0 {
			fmt.Fprintf(streams.Out, "command: %s\n", strings.Join(plan.Command, " "))
		}
		fmt.Fprintln(streams.Out, "--- prompt ---")
		fmt.Fprintln(streams.Out, plan.Prompt)
		return nil
	}

	_, err = launch.Run(ctx, launch.IO{In: streams.In, Out: streams.Out, Err: streams.Err}, req)
	return err
}

func loadCat(f flags) (catalog.Catalog, error) {
	cfg, err := config.Load()
	if err != nil {
		return catalog.Catalog{}, err
	}
	return catalog.Load(cfg, catalog.Options{ExtraRoots: f.playPath})
}

func isStructured(output string) bool {
	switch strings.ToLower(strings.TrimSpace(output)) {
	case "json", "yaml":
		return true
	default:
		return false
	}
}

func writeStructured(w io.Writer, output string, v any) error {
	switch strings.ToLower(strings.TrimSpace(output)) {
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(v)
	case "yaml":
		enc := yaml.NewEncoder(w)
		enc.SetIndent(2)
		defer enc.Close()
		return enc.Encode(v)
	case "", "table":
		return fmt.Errorf("internal: writeStructured called for table")
	default:
		return fmt.Errorf("unknown --output %q (want json|yaml|table)", output)
	}
}
