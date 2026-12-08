package model

import (
	"testing"

	"github.com/salotz/plaze/internal/play"
)

func sample() play.Play {
	return play.Play{
		Namespace: "salotz",
		Name:      "spellcheck",
		Models: []play.Model{
			{ID: "gpt-4.1-mini", Provider: "openai", Role: play.RolePreferred},
			{ID: "default", Provider: "agent", Role: play.RoleFallback},
		},
	}
}

func TestSelectDefaultsToAgent(t *testing.T) {
	c, err := Select(sample(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	if c.Override || c.Model.ID != "default" {
		t.Fatalf("got %+v", c)
	}
}

func TestSelectOverride(t *testing.T) {
	c, err := Select(sample(), "gpt-4.1-mini", false)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Override || c.Model.ID != "gpt-4.1-mini" {
		t.Fatalf("got %+v", c)
	}
	_, err = Select(sample(), "nope", false)
	if err == nil {
		t.Fatal("expected error")
	}
}
