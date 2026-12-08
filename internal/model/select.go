// Package model picks a model from a play's acceptable set.
package model

import (
	"fmt"
	"strings"

	"github.com/salotz/plaze/internal/play"
)

// Choice is the model selected for a launch.
type Choice struct {
	Model  play.Model
	Reason string
	// Override is true when the operator asked for a specific model.
	Override bool
}

// Select picks a model.
//
// Default is the ACP agent's own configured model (no override). That is what
// "fallback" means on a play: whatever the agent already uses.
// Preferred entries are documentation and --model choices, not auto-applied
// (auto-applying openai:gpt-4.1-mini against a host with no OpenAI key 401s).
func Select(p play.Play, override string, wantFallback bool) (Choice, error) {
	override = strings.TrimSpace(override)
	if override != "" {
		if strings.EqualFold(override, play.RoleFallback) {
			c, err := firstFallback(p)
			c.Override = c.Model.ID != "" && c.Model.ID != "default"
			return c, err
		}
		m, ok := find(p, override)
		if !ok {
			return Choice{}, fmt.Errorf("model %q is not listed on %s (use plz show %s)", override, p.FQ(), p.FQ())
		}
		return Choice{Model: m, Reason: "flag --model", Override: true}, nil
	}
	_ = wantFallback
	fb := p.FallbackModels()
	if len(fb) > 0 {
		return Choice{Model: fb[0], Reason: "agent default", Override: false}, nil
	}
	return Choice{
		Model:  play.Model{ID: "default", Provider: "agent", Role: play.RoleFallback},
		Reason: "agent default",
	}, nil
}

func firstFallback(p play.Play) (Choice, error) {
	fb := p.FallbackModels()
	if len(fb) == 0 {
		return Choice{}, fmt.Errorf("%s has no fallback model", p.FQ())
	}
	return Choice{Model: fb[0], Reason: "fallback"}, nil
}

func find(p play.Play, id string) (play.Model, bool) {
	for _, m := range p.Models {
		if m.ID == id {
			return m, true
		}
		if m.Provider+":"+m.ID == id {
			return m, true
		}
	}
	return play.Model{}, false
}

// Spec is provider:id for logs.
func Spec(m play.Model) string {
	if m.Provider == "" {
		return m.ID
	}
	return m.Provider + ":" + m.ID
}
