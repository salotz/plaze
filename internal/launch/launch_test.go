package launch

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/salotz/plaze/internal/model"
	"github.com/salotz/plaze/internal/play"
)

func TestPrintOnly(t *testing.T) {
	p := play.Play{
		Namespace: "plaze",
		Name:      "hello",
		Runtime:   play.RuntimeACP,
		Mode:      play.ModeOneShot,
		Body:      "Hello $1 from $PLAY",
		Models: []play.Model{
			{ID: "default", Provider: "agent", Role: play.RoleFallback},
		},
	}
	var out bytes.Buffer
	_, err := Run(context.Background(), IO{Out: &out, Err: &out}, Request{
		Play:      p,
		Args:      []string{"world"},
		CWD:       "/tmp",
		PrintOnly: true,
		Model:     model.Choice{Model: p.Models[0], Reason: "agent default"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "Hello world from plaze/hello") {
		t.Fatalf("got %q", got)
	}
	if !strings.HasSuffix(got, "\n\n") {
		t.Fatalf("missing blank line: %q", got)
	}
}

func TestPrepareACPCommand(t *testing.T) {
	p := play.Play{
		Namespace:   "salotz",
		Name:        "spellcheck",
		Title:       "Spellcheck",
		Description: "edit",
		Runtime:     play.RuntimeACP,
		Mode:        play.ModeOneShot,
		Body:        "Check $1",
		Models: []play.Model{
			{ID: "default", Provider: "agent", Role: play.RoleFallback},
		},
	}
	plan, err := Prepare(Request{
		Play:       p,
		Args:       []string{"README.md"},
		CWD:        "/work",
		ACPCommand: []string{"goose", "acp"},
		Model:      model.Choice{Model: p.Models[0], Reason: "agent default"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Runtime != play.RuntimeACP {
		t.Fatalf("runtime %s", plan.Runtime)
	}
	if strings.Join(plan.Command, " ") != "goose acp" {
		t.Fatalf("command %v", plan.Command)
	}
	if !strings.Contains(plan.Prompt, "Check README.md") {
		t.Fatalf("prompt:\n%s", plan.Prompt)
	}
}
