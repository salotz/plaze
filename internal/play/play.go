// Package play is the play package format: parse, names, validation, expansion.
package play

import (
	"fmt"
	"strings"
)

const (
	APIVersion = "plaze/v1alpha1"
	KindPlay   = "Play"

	RuntimeACP   = "acp"
	RuntimeGoose = "goose" // alias of acp
	RuntimePrint = "print" // legacy; --print is the CLI print path

	ModeOneShot     = "one-shot"
	ModeInteractive = "interactive"

	RolePreferred = "preferred"
	RoleFallback  = "fallback"

	SourceBuiltin = "builtin"
	SourceFile    = "file"
)

// Play is one named, human-startable agent job.
type Play struct {
	APIVersion  string    `yaml:"apiVersion"`
	Kind        string    `yaml:"kind"`
	Namespace   string    `yaml:"namespace"`
	Name        string    `yaml:"name"`
	Title       string    `yaml:"title"`
	Description string    `yaml:"description"`
	Keywords    []string  `yaml:"keywords"`
	Version     string    `yaml:"version"`
	Models      []Model   `yaml:"models"`
	Runtime     string    `yaml:"runtime"`
	Mode        string    `yaml:"mode"`
	TimeoutSec  int       `yaml:"timeout"`
	Arguments   []Arg     `yaml:"arguments"`
	Examples    []Example `yaml:"examples"`
	Body        string    `yaml:"-"`

	// Source is filled by the catalog, not the file.
	Source Source `yaml:"-"`
}

// Model is an acceptable model for this play.
type Model struct {
	ID       string `yaml:"id"`
	Provider string `yaml:"provider"`
	Role     string `yaml:"role"`
}

// Arg describes one positional argument the human may pass.
type Arg struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Required    bool   `yaml:"required"`
}

// Example is a help snippet.
type Example struct {
	Command     string `yaml:"command"`
	Description string `yaml:"description"`
}

// Source locates where a play was loaded from.
type Source struct {
	Kind string // builtin | file
	Path string
}

// FQ is the canonical handle: namespace/name.
func (p Play) FQ() string {
	return FQ(p.Namespace, p.Name)
}

// URI is the canonical machine id: plaze://namespace/name.
func (p Play) URI() string {
	return URI(p.Namespace, p.Name)
}

// Dotted is the shell-friendly alias: namespace.name.
func (p Play) Dotted() string {
	return Dotted(p.Namespace, p.Name)
}

// PreferredModels returns models with role preferred, in file order.
func (p Play) PreferredModels() []Model {
	var out []Model
	for _, m := range p.Models {
		if strings.EqualFold(m.Role, RolePreferred) {
			out = append(out, m)
		}
	}
	return out
}

// FallbackModels returns models with role fallback, in file order.
func (p Play) FallbackModels() []Model {
	var out []Model
	for _, m := range p.Models {
		if strings.EqualFold(m.Role, RoleFallback) {
			out = append(out, m)
		}
	}
	return out
}

// DisplayTitle prefers Title, then FQ.
func (p Play) DisplayTitle() string {
	if strings.TrimSpace(p.Title) != "" {
		return p.Title
	}
	return p.FQ()
}

// RequiredArgs missing from argv.
func (p Play) MissingRequired(argv []string) []Arg {
	var missing []Arg
	for i, a := range p.Arguments {
		if a.Required && i >= len(argv) {
			missing = append(missing, a)
		}
	}
	return missing
}

// SummaryLine is one-line catalog text.
func (p Play) SummaryLine() string {
	desc := strings.TrimSpace(p.Description)
	desc = strings.ReplaceAll(desc, "\n", " ")
	if desc == "" {
		return p.DisplayTitle()
	}
	return desc
}

// ValidateFrontMatter checks required fields after defaults are applied.
func (p Play) ValidateFrontMatter() error {
	var errs []string
	if p.APIVersion != "" && p.APIVersion != APIVersion {
		errs = append(errs, fmt.Sprintf("apiVersion %q is not %s", p.APIVersion, APIVersion))
	}
	if p.Kind != "" && p.Kind != KindPlay {
		errs = append(errs, fmt.Sprintf("kind %q is not %s", p.Kind, KindPlay))
	}
	if err := ValidateToken(p.Namespace); err != nil {
		errs = append(errs, "namespace: "+err.Error())
	}
	if err := ValidateToken(p.Name); err != nil {
		errs = append(errs, "name: "+err.Error())
	}
	if strings.TrimSpace(p.Description) == "" {
		errs = append(errs, "description is required")
	}
	if p.Runtime != RuntimeACP && p.Runtime != RuntimeGoose && p.Runtime != RuntimePrint {
		errs = append(errs, fmt.Sprintf("runtime %q is not acp", p.Runtime))
	}
	if p.Mode != ModeOneShot && p.Mode != ModeInteractive {
		errs = append(errs, fmt.Sprintf("mode %q is not one-shot or interactive", p.Mode))
	}
	if p.TimeoutSec < 0 {
		errs = append(errs, "timeout must be >= 0")
	}
	if len(p.Models) == 0 {
		errs = append(errs, "models must list at least one entry, including a fallback")
	}
	nFallback := 0
	for i, m := range p.Models {
		if strings.TrimSpace(m.ID) == "" {
			errs = append(errs, fmt.Sprintf("models[%d].id is required", i))
		}
		if strings.TrimSpace(m.Provider) == "" {
			errs = append(errs, fmt.Sprintf("models[%d].provider is required", i))
		}
		role := strings.ToLower(strings.TrimSpace(m.Role))
		if role != RolePreferred && role != RoleFallback {
			errs = append(errs, fmt.Sprintf("models[%d].role %q is not preferred or fallback", i, m.Role))
		}
		if role == RoleFallback {
			nFallback++
		}
	}
	if len(p.Models) > 0 && nFallback < 1 {
		errs = append(errs, "models must include at least one role: fallback")
	}
	if len(errs) == 0 {
		return nil
	}
	return fmt.Errorf("%s", strings.Join(errs, "; "))
}
