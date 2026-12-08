package play

import (
	"fmt"
	"regexp"
	"strings"
)

const Scheme = "plaze"

var tokenRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// Ref is a parsed play identifier. Empty Namespace means a short name.
type Ref struct {
	Namespace string
	Name      string
	Raw       string
}

// FQ returns namespace/name.
func FQ(namespace, name string) string {
	return namespace + "/" + name
}

// URI returns plaze://namespace/name.
func URI(namespace, name string) string {
	return Scheme + "://" + namespace + "/" + name
}

// Dotted returns namespace.name.
func Dotted(namespace, name string) string {
	return namespace + "." + name
}

// ValidateToken checks a namespace or name segment.
func ValidateToken(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return fmt.Errorf("empty")
	}
	if len(s) > 64 {
		return fmt.Errorf("%q is longer than 64 characters", s)
	}
	if !tokenRe.MatchString(s) {
		return fmt.Errorf("%q must be lowercase alphanumeric with single hyphens (example: zypper-dup-digest)", s)
	}
	return nil
}

// ParseRef accepts:
//
//	plaze://namespace/name
//	namespace/name
//	namespace.name
//	name                    (short; Namespace empty)
func ParseRef(raw string) (Ref, error) {
	s := strings.TrimSpace(raw)
	s = strings.Trim(s, `'"`)
	if s == "" {
		return Ref{}, fmt.Errorf("empty play name")
	}
	ref := Ref{Raw: s}

	if strings.Contains(s, "://") {
		scheme, rest, ok := strings.Cut(s, "://")
		if !ok || scheme != Scheme {
			return Ref{}, fmt.Errorf("%q: unknown scheme (want plaze://namespace/name)", s)
		}
		ns, name, err := splitTwo(rest, "/")
		if err != nil {
			return Ref{}, fmt.Errorf("%q: %w", s, err)
		}
		ref.Namespace, ref.Name = ns, name
		return finishRef(ref)
	}

	if strings.Count(s, "/") == 1 {
		ns, name, err := splitTwo(s, "/")
		if err != nil {
			return Ref{}, fmt.Errorf("%q: %w", s, err)
		}
		ref.Namespace, ref.Name = ns, name
		return finishRef(ref)
	}
	if strings.Contains(s, "/") {
		return Ref{}, fmt.Errorf("%q: fully qualified name is namespace/name (one slash)", s)
	}

	if strings.Count(s, ".") == 1 {
		ns, name, err := splitTwo(s, ".")
		if err != nil {
			return Ref{}, fmt.Errorf("%q: %w", s, err)
		}
		ref.Namespace, ref.Name = ns, name
		return finishRef(ref)
	}
	if strings.Contains(s, ".") {
		return Ref{}, fmt.Errorf("%q: dotted alias is namespace.name (one dot); use namespace/name for the canonical handle", s)
	}

	if err := ValidateToken(s); err != nil {
		return Ref{}, fmt.Errorf("play name: %w", err)
	}
	ref.Name = s
	return ref, nil
}

func splitTwo(s, sep string) (string, string, error) {
	a, b, ok := strings.Cut(s, sep)
	if !ok || a == "" || b == "" {
		return "", "", fmt.Errorf("need namespace%stoken", sep)
	}
	return a, b, nil
}

func finishRef(ref Ref) (Ref, error) {
	if err := ValidateToken(ref.Namespace); err != nil {
		return Ref{}, fmt.Errorf("namespace: %w", err)
	}
	if err := ValidateToken(ref.Name); err != nil {
		return Ref{}, fmt.Errorf("name: %w", err)
	}
	return ref, nil
}

// IsShort is true when the human typed only the play name.
func (r Ref) IsShort() bool {
	return r.Namespace == ""
}

// Match reports whether this ref selects play p.
func (r Ref) Match(p Play) bool {
	if r.Name != p.Name {
		return false
	}
	if r.IsShort() {
		return true
	}
	return r.Namespace == p.Namespace
}
