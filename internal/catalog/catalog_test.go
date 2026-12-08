package catalog

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/salotz/plaze/internal/config"
	"github.com/salotz/plaze/internal/play"
)

func writePlay(t *testing.T, dir, ns, name string) {
	t.Helper()
	pdir := filepath.Join(dir, ns, name)
	if err := os.MkdirAll(pdir, 0o755); err != nil {
		t.Fatal(err)
	}
	body := `---
namespace: ` + ns + `
name: ` + name + `
description: test play ` + name + `
models:
  - id: default
    provider: goose
    role: fallback
runtime: acp
---

Hello from ` + ns + `/` + name + `.
`
	if err := os.WriteFile(filepath.Join(pdir, "PLAY.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadAndResolve(t *testing.T) {
	dir := t.TempDir()
	writePlay(t, dir, "salotz", "spellcheck")
	writePlay(t, dir, "acme", "spellcheck")
	writePlay(t, dir, "salotz", "hello")

	cat, err := Load(config.Default(), Options{
		ExtraRoots:  []string{dir},
		SkipBuiltin: true,
		SkipHost:    true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Plays) != 3 {
		t.Fatalf("got %d plays", len(cat.Plays))
	}

	p, err := cat.Resolve("salotz/hello")
	if err != nil {
		t.Fatal(err)
	}
	if p.FQ() != "salotz/hello" {
		t.Fatalf("got %s", p.FQ())
	}

	p, err = cat.Resolve("hello")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "hello" {
		t.Fatalf("got %s", p.FQ())
	}

	_, err = cat.Resolve("spellcheck")
	if err == nil {
		t.Fatal("expected ambiguous")
	}

	p, err = cat.Resolve("salotz.spellcheck")
	if err != nil {
		t.Fatal(err)
	}
	if p.Namespace != "salotz" {
		t.Fatalf("got %s", p.FQ())
	}

	_, err = cat.Resolve("nope")
	if err == nil {
		t.Fatal("expected unknown")
	}
}

func TestShadowFirstWins(t *testing.T) {
	a := t.TempDir()
	b := t.TempDir()
	writePlay(t, a, "salotz", "hello")
	writePlay(t, b, "salotz", "hello")
	cat, err := Load(config.Default(), Options{
		ExtraRoots:  []string{a, b},
		SkipBuiltin: true,
		SkipHost:    true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Plays) != 1 {
		t.Fatalf("plays=%d", len(cat.Plays))
	}
	if len(cat.Shadowed) != 1 {
		t.Fatalf("shadowed=%d", len(cat.Shadowed))
	}
	if cat.Plays[0].Source.Kind != play.SourceFile {
		t.Fatalf("source %+v", cat.Plays[0].Source)
	}
}
