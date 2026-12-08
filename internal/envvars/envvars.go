// Package envvars is the SSOT for PLAZE__ environment help and live dumps.
package envvars

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/tabwriter"
)

const (
	SeeAlsoFullReference = "Full environment reference: plz help envvars"
	SeeAlsoLiveValues    = "Current process values: plz envvars"
)

// Var is one environment variable entry.
type Var struct {
	Name        string
	Summary     string
	Default     string
	HelpPrimary bool
	Commands    []string
	External    bool
}

// All is the registry.
func All() []Var {
	return []Var{
		{
			Name:        "PLAZE__CONFIG_DIR",
			Summary:     "Directory containing config.toml and optional plays/.",
			Default:     "${XDG_CONFIG_HOME}/plaze or ~/.config/plaze",
			HelpPrimary: true,
			Commands:    []string{"run", "list", "show", "doctor"},
		},
		{
			Name:        "PLAZE__CONFIG",
			Summary:     "Absolute path to config.toml.",
			Default:     "${PLAZE__CONFIG_DIR}/config.toml",
			HelpPrimary: true,
			Commands:    []string{"run", "list", "doctor"},
		},
		{
			Name:        "PLAZE__PLAY_PATH",
			Summary:     "Extra play package roots (os path list, first wins on FQ collision).",
			Default:     "empty",
			HelpPrimary: true,
			Commands:    []string{"run", "list", "show", "which", "doctor"},
		},
		{
			Name:        "PLAZE__ACP_ARGV",
			Summary:     "ACP agent server command (space-separated). Default: goose acp.",
			Default:     "goose acp (or config acp.argv)",
			HelpPrimary: true,
			Commands:    []string{"run", "doctor"},
		},
		{
			Name:     "XDG_CONFIG_HOME",
			Summary:  "Base for the default config directory.",
			Default:  "~/.config",
			External: true,
			Commands: []string{"run", "list", "doctor"},
		},
		{
			Name:     "XDG_DATA_HOME",
			Summary:  "Base for ~/.local/share/plaze/plays.",
			Default:  "~/.local/share",
			External: true,
			Commands: []string{"run", "list", "doctor"},
		},
		{
			Name:     "NO_COLOR",
			Summary:  "Disable color when set and non-empty.",
			Default:  "unset",
			External: true,
			Commands: []string{"list", "show"},
		},
	}
}

// FormatRootHelp is the primary env blurb for plz --help.
func FormatRootHelp() string {
	var b strings.Builder
	b.WriteString("Environment (primary):\n")
	for _, v := range All() {
		if !v.HelpPrimary {
			continue
		}
		fmt.Fprintf(&b, "  %s\n    %s\n", v.Name, v.Summary)
	}
	b.WriteString(SeeAlsoFullReference)
	b.WriteString("\n")
	b.WriteString(SeeAlsoLiveValues)
	b.WriteString("\n")
	return b.String()
}

// FormatFullReference is plz help envvars.
func FormatFullReference() string {
	var b strings.Builder
	b.WriteString("Environment variables plz reads.\n\n")
	b.WriteString("Tool names use PLAZE__ field separators (salotz RFC 027).\n")
	b.WriteString("Missing config.toml means defaults, not an error.\n\n")
	for _, v := range All() {
		kind := "tool"
		if v.External {
			kind = "platform"
		}
		fmt.Fprintf(&b, "%s (%s)\n", v.Name, kind)
		fmt.Fprintf(&b, "  %s\n", v.Summary)
		fmt.Fprintf(&b, "  default: %s\n\n", v.Default)
	}
	b.WriteString(SeeAlsoLiveValues)
	b.WriteString("\n")
	return b.String()
}

// WriteLive dumps current values.
func WriteLive(w io.Writer) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tSET\tVALUE")
	vars := All()
	sort.Slice(vars, func(i, j int) bool { return vars[i].Name < vars[j].Name })
	for _, v := range vars {
		val, ok := os.LookupEnv(v.Name)
		set := "no"
		shown := ""
		if ok {
			set = "yes"
			shown = val
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\n", v.Name, set, shown)
	}
	return tw.Flush()
}
