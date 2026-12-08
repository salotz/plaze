// Package api is the stable product resource types for --output json|yaml.
package api

import "github.com/salotz/plaze/internal/play"

const (
	APIVersion = "plaze/v1alpha1"
	KindPlay   = "Play"
	KindList   = "PlayList"
	KindPlan   = "LaunchPlan"
)

// Play is a catalog entry as a resource.
type Play struct {
	APIVersion  string   `json:"apiVersion" yaml:"apiVersion"`
	Kind        string   `json:"kind" yaml:"kind"`
	URI         string   `json:"uri" yaml:"uri"`
	FQ          string   `json:"fq" yaml:"fq"`
	Dotted      string   `json:"dotted" yaml:"dotted"`
	Namespace   string   `json:"namespace" yaml:"namespace"`
	Name        string   `json:"name" yaml:"name"`
	Title       string   `json:"title" yaml:"title"`
	Description string   `json:"description" yaml:"description"`
	Keywords    []string `json:"keywords,omitempty" yaml:"keywords,omitempty"`
	Version     string   `json:"version" yaml:"version"`
	Runtime     string   `json:"runtime" yaml:"runtime"`
	Mode        string   `json:"mode" yaml:"mode"`
	TimeoutSec  int      `json:"timeoutSec" yaml:"timeoutSec"`
	ShortOK     bool     `json:"shortNameUnique" yaml:"shortNameUnique"`
	Models      []Model  `json:"models" yaml:"models"`
	Arguments   []Arg    `json:"arguments,omitempty" yaml:"arguments,omitempty"`
	Examples    []Ex     `json:"examples,omitempty" yaml:"examples,omitempty"`
	Source      Source   `json:"source" yaml:"source"`
	Body        string   `json:"body,omitempty" yaml:"body,omitempty"`
}

// Model is one acceptable model.
type Model struct {
	ID       string `json:"id" yaml:"id"`
	Provider string `json:"provider" yaml:"provider"`
	Role     string `json:"role" yaml:"role"`
}

// Arg is a documented positional.
type Arg struct {
	Name        string `json:"name" yaml:"name"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
	Required    bool   `json:"required" yaml:"required"`
}

// Ex is a help example.
type Ex struct {
	Command     string `json:"command" yaml:"command"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

// Source is where the package was loaded.
type Source struct {
	Kind string `json:"kind" yaml:"kind"`
	Path string `json:"path" yaml:"path"`
}

// PlayList is list output.
type PlayList struct {
	APIVersion string `json:"apiVersion" yaml:"apiVersion"`
	Kind       string `json:"kind" yaml:"kind"`
	Items      []Play `json:"items" yaml:"items"`
}

// LaunchPlan is dry-run output.
type LaunchPlan struct {
	APIVersion string   `json:"apiVersion" yaml:"apiVersion"`
	Kind       string   `json:"kind" yaml:"kind"`
	Play       string   `json:"play" yaml:"play"`
	Runtime    string   `json:"runtime" yaml:"runtime"`
	Mode       string   `json:"mode" yaml:"mode"`
	Model      Model    `json:"model" yaml:"model"`
	ModelWhy   string   `json:"modelReason" yaml:"modelReason"`
	CWD        string   `json:"cwd" yaml:"cwd"`
	Args       []string `json:"args,omitempty" yaml:"args,omitempty"`
	Command    []string `json:"command,omitempty" yaml:"command,omitempty"`
	Prompt     string   `json:"prompt" yaml:"prompt"`
}

// FromPlay maps a domain play to an API resource.
func FromPlay(p play.Play, shortOK bool, includeBody bool) Play {
	out := Play{
		APIVersion:  APIVersion,
		Kind:        KindPlay,
		URI:         p.URI(),
		FQ:          p.FQ(),
		Dotted:      p.Dotted(),
		Namespace:   p.Namespace,
		Name:        p.Name,
		Title:       p.DisplayTitle(),
		Description: p.Description,
		Keywords:    p.Keywords,
		Version:     p.Version,
		Runtime:     p.Runtime,
		Mode:        p.Mode,
		TimeoutSec:  p.TimeoutSec,
		ShortOK:     shortOK,
		Source:      Source{Kind: p.Source.Kind, Path: p.Source.Path},
	}
	for _, m := range p.Models {
		out.Models = append(out.Models, Model{ID: m.ID, Provider: m.Provider, Role: m.Role})
	}
	for _, a := range p.Arguments {
		out.Arguments = append(out.Arguments, Arg{Name: a.Name, Description: a.Description, Required: a.Required})
	}
	for _, e := range p.Examples {
		out.Examples = append(out.Examples, Ex{Command: e.Command, Description: e.Description})
	}
	if includeBody {
		out.Body = p.Body
	}
	return out
}
