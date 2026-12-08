// Package catalog discovers play packages and resolves names.
package catalog

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/salotz/plaze/internal/config"
	"github.com/salotz/plaze/internal/play"
	"github.com/salotz/plaze/plays"
)

const playFileName = "PLAY.md"
const maxWalkDepth = 6

// Catalog is the merged set of plays, first-root-wins on FQ collision.
type Catalog struct {
	Plays    []play.Play
	Shadowed []Shadow
	Roots    []Root
}

// Root is one search path entry.
type Root struct {
	Kind string // flag | env | project | data | config | builtin
	Path string
}

// Shadow records an FQ that lost to an earlier root.
type Shadow struct {
	FQ     string
	Winner play.Source
	Loser  play.Source
}

// Options control discovery.
type Options struct {
	// ExtraRoots are prepended (highest priority), typically --play-path.
	ExtraRoots []string
	// CWD is the walk-up start for .plaze/plays. Empty means os.Getwd.
	CWD string
	// SkipBuiltin skips the embedded collection (tests).
	SkipBuiltin bool
	// SkipHost skips XDG and env and project (tests).
	SkipHost bool
}

// Load discovers plays using host config plus options.
func Load(cfg config.Config, opt Options) (Catalog, error) {
	roots := searchRoots(cfg, opt)
	cat := Catalog{Roots: roots}
	seen := map[string]play.Play{}
	for _, root := range roots {
		found, err := loadRoot(root)
		if err != nil {
			return cat, err
		}
		for _, p := range found {
			fq := p.FQ()
			if prev, ok := seen[fq]; ok {
				cat.Shadowed = append(cat.Shadowed, Shadow{
					FQ:     fq,
					Winner: prev.Source,
					Loser:  p.Source,
				})
				continue
			}
			seen[fq] = p
			cat.Plays = append(cat.Plays, p)
		}
	}
	sort.Slice(cat.Plays, func(i, j int) bool {
		return cat.Plays[i].FQ() < cat.Plays[j].FQ()
	})
	return cat, nil
}

func searchRoots(cfg config.Config, opt Options) []Root {
	var roots []Root
	add := func(kind, path string) {
		path = strings.TrimSpace(path)
		if path == "" {
			return
		}
		roots = append(roots, Root{Kind: kind, Path: path})
	}
	for _, p := range opt.ExtraRoots {
		add("flag", p)
	}
	if !opt.SkipHost {
		for _, p := range config.EnvPlayPath() {
			add("env", p)
		}
		for _, p := range cfg.Paths.PlayPath {
			add("config", p)
		}
		cwd := opt.CWD
		if cwd == "" {
			cwd = play.DefaultCWD()
		}
		if proj := findProjectPlays(cwd); proj != "" {
			add("project", proj)
		}
		add("data", filepath.Join(config.DataDir(), "plays"))
		add("config", filepath.Join(config.ConfigDir(), "plays"))
	}
	if !opt.SkipBuiltin {
		add("builtin", "embedded:plays")
	}
	return roots
}

func findProjectPlays(cwd string) string {
	dir, err := filepath.Abs(cwd)
	if err != nil {
		return ""
	}
	for {
		cand := filepath.Join(dir, ".plaze", "plays")
		if st, err := os.Stat(cand); err == nil && st.IsDir() {
			return cand
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func loadRoot(root Root) ([]play.Play, error) {
	if root.Kind == "builtin" {
		return loadFS(plays.FS, ".", play.Source{Kind: play.SourceBuiltin, Path: "embedded"})
	}
	st, err := os.Stat(root.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	if !st.IsDir() {
		return nil, fmt.Errorf("play path %s is not a directory", root.Path)
	}
	return loadWalk(root.Path)
}

func loadWalk(dir string) ([]play.Play, error) {
	var out []play.Play
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		if rel != "." && depth(rel) > maxWalkDepth {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			base := d.Name()
			if strings.HasPrefix(base, ".") && path != dir {
				return fs.SkipDir
			}
			return nil
		}
		if d.Name() != playFileName {
			return nil
		}
		p, err := play.ParseFile(path)
		if err != nil {
			return err
		}
		out = append(out, p)
		return nil
	})
	return out, err
}

func loadFS(fsys fs.FS, root string, src play.Source) ([]play.Play, error) {
	var out []play.Play
	err := fs.WalkDir(fsys, root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if d.Name() != playFileName {
			return nil
		}
		raw, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		p, err := play.Parse(raw)
		if err != nil {
			return fmt.Errorf("builtin %s: %w", path, err)
		}
		p.Source = play.Source{Kind: src.Kind, Path: path}
		out = append(out, p)
		return nil
	})
	return out, err
}

func depth(rel string) int {
	rel = filepath.ToSlash(rel)
	if rel == "." || rel == "" {
		return 0
	}
	return strings.Count(rel, "/") + 1
}

// Resolve picks one play for a human-typed name.
func (c Catalog) Resolve(raw string) (play.Play, error) {
	ref, err := play.ParseRef(raw)
	if err != nil {
		return play.Play{}, err
	}
	var hits []play.Play
	for _, p := range c.Plays {
		if ref.Match(p) {
			hits = append(hits, p)
		}
	}
	if len(hits) == 1 {
		return hits[0], nil
	}
	if len(hits) == 0 {
		sug := c.Suggest(raw)
		if len(sug) == 0 {
			return play.Play{}, fmt.Errorf("unknown play %q (try: plz list)", raw)
		}
		return play.Play{}, fmt.Errorf("unknown play %q; did you mean %s?", raw, strings.Join(sug, ", "))
	}
	var names []string
	for _, p := range hits {
		names = append(names, p.FQ())
	}
	sort.Strings(names)
	return play.Play{}, fmt.Errorf("play name %q is ambiguous; use a fully qualified name: %s", raw, strings.Join(names, ", "))
}

// Suggest returns close FQ names (prefix / contains), max 5.
func (c Catalog) Suggest(raw string) []string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	raw = strings.Trim(raw, `'"`)
	var out []string
	for _, p := range c.Plays {
		fq := p.FQ()
		if strings.HasPrefix(p.Name, raw) || strings.HasPrefix(fq, raw) || strings.Contains(fq, raw) || strings.Contains(p.Dotted(), raw) {
			out = append(out, fq)
		}
		if len(out) >= 5 {
			break
		}
	}
	return out
}

// ShortUnique is true when exactly one play in the catalog has this name.
func (c Catalog) ShortUnique(name string) bool {
	n := 0
	for _, p := range c.Plays {
		if p.Name == name {
			n++
		}
	}
	return n == 1
}
