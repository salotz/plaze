package play

import (
	"strings"
	"testing"
)

const sample = `---
apiVersion: plaze/v1alpha1
kind: Play
namespace: salotz
name: spellcheck
title: Spellcheck a document
description: Fix spelling without changing meaning.
runtime: acp
mode: one-shot
models:
  - id: gpt-4.1-mini
    provider: openai
    role: preferred
  - id: default
    provider: goose
    role: fallback
arguments:
  - name: path
    description: File to check
    required: true
examples:
  - command: plz spellcheck README.md
    description: Check a file
---

You are a careful copy editor.
Check $1 in $CWD.
Arguments: $ARGUMENTS
Play: $PLAY
`

func TestParseAndExpand(t *testing.T) {
	p, err := Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if p.FQ() != "salotz/spellcheck" {
		t.Fatalf("FQ = %q", p.FQ())
	}
	if p.URI() != "plaze://salotz/spellcheck" {
		t.Fatalf("URI = %q", p.URI())
	}
	if len(p.PreferredModels()) != 1 || len(p.FallbackModels()) != 1 {
		t.Fatalf("models preferred=%d fallback=%d", len(p.PreferredModels()), len(p.FallbackModels()))
	}
	got := Expand(p, ExpandContext{Args: []string{"README.md"}, CWD: "/tmp/proj"})
	if !strings.Contains(got, "Check README.md in /tmp/proj") {
		t.Fatalf("expand body:\n%s", got)
	}
	if !strings.Contains(got, "Play: salotz/spellcheck") {
		t.Fatalf("missing $PLAY:\n%s", got)
	}
	if miss := p.MissingRequired(nil); len(miss) != 1 {
		t.Fatalf("missing required = %v", miss)
	}
	if miss := p.MissingRequired([]string{"README.md"}); len(miss) != 0 {
		t.Fatalf("unexpected missing: %v", miss)
	}
}

func TestParseRequiresFallback(t *testing.T) {
	raw := `---
namespace: salotz
name: x
description: d
models:
  - id: mini
    provider: openai
    role: preferred
---
body
`
	_, err := Parse([]byte(raw))
	if err == nil || !strings.Contains(err.Error(), "fallback") {
		t.Fatalf("want fallback error, got %v", err)
	}
}

func TestParseRequiresFrontMatter(t *testing.T) {
	_, err := Parse([]byte("just a body\n"))
	if err == nil {
		t.Fatal("expected error")
	}
}
