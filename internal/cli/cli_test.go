package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func runArgs(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errb bytes.Buffer
	err = Execute(context.Background(), IO{In: bytes.NewReader(nil), Out: &out, Err: &errb}, args)
	return out.String(), errb.String(), err
}

func TestList(t *testing.T) {
	out, _, err := runArgs(t, "list")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "plaze/hello") {
		t.Fatalf("list missing hello:\n%s", out)
	}
	if !strings.Contains(out, "salotz/spellcheck") {
		t.Fatalf("list missing spellcheck:\n%s", out)
	}
}

func TestRunRequiresSubcommand(t *testing.T) {
	_, _, err := runArgs(t, "hello")
	if err == nil || !strings.Contains(err.Error(), "plz run") {
		t.Fatalf("got %v", err)
	}
}

func TestRunPrintHello(t *testing.T) {
	out, _, err := runArgs(t, "run", "--print", "hello")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "plaze/hello") && !strings.Contains(out, "$PLAY") && !strings.Contains(out, "Play:") {
		// body mentions $PLAY which expands
		if !strings.Contains(out, "working directory") && !strings.Contains(out, "Working directory") && !strings.Contains(out, "cwd") && !strings.Contains(strings.ToLower(out), "hello") {
			t.Fatalf("print hello:\n%s", out)
		}
	}
}

func TestShowJSON(t *testing.T) {
	out, _, err := runArgs(t, "--output", "json", "show", "salotz/spellcheck")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"fq": "salotz/spellcheck"`) && !strings.Contains(out, `"fq":"salotz/spellcheck"`) {
		t.Fatalf("json:\n%s", out)
	}
}

func TestDryRunSpellcheck(t *testing.T) {
	out, _, err := runArgs(t, "run", "--dry-run", "spellcheck", "README.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "play:    salotz/spellcheck") {
		t.Fatalf("dry-run:\n%s", out)
	}
	if !strings.Contains(out, "README.md") {
		t.Fatalf("missing arg in plan:\n%s", out)
	}
	if !strings.Contains(out, "goose acp") {
		t.Fatalf("expected acp command:\n%s", out)
	}
}

func TestUnknownPlay(t *testing.T) {
	_, _, err := runArgs(t, "run", "no-such-play")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestVersion(t *testing.T) {
	out, _, err := runArgs(t, "version")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "plz ") {
		t.Fatalf("version: %q", out)
	}
}

func TestMissingRequired(t *testing.T) {
	_, _, err := runArgs(t, "run", "spellcheck")
	if err == nil || !strings.Contains(err.Error(), "required") {
		t.Fatalf("got %v", err)
	}
}

func TestWhich(t *testing.T) {
	out, _, err := runArgs(t, "which", "plaze://salotz/review")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "builtin") {
		t.Fatalf("which: %q", out)
	}
}
