package play

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// ParseFile reads a PLAY.md from disk.
func ParseFile(path string) (Play, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Play{}, err
	}
	p, err := Parse(raw)
	if err != nil {
		return Play{}, fmt.Errorf("%s: %w", path, err)
	}
	p.Source = Source{Kind: SourceFile, Path: path}
	return p, nil
}

// Parse decodes PLAY.md bytes (YAML front matter + markdown body).
func Parse(raw []byte) (Play, error) {
	fm, body, err := splitFrontMatter(raw)
	if err != nil {
		return Play{}, err
	}
	var p Play
	if err := yaml.Unmarshal(fm, &p); err != nil {
		return Play{}, fmt.Errorf("front matter: %w", err)
	}
	p.Body = strings.TrimSpace(string(body))
	applyDefaults(&p)
	if err := p.ValidateFrontMatter(); err != nil {
		return Play{}, err
	}
	if p.Body == "" {
		return Play{}, fmt.Errorf("play body is empty (need markdown after the front matter)")
	}
	return p, nil
}

func applyDefaults(p *Play) {
	if p.APIVersion == "" {
		p.APIVersion = APIVersion
	}
	if p.Kind == "" {
		p.Kind = KindPlay
	}
	if p.Runtime == "" || p.Runtime == RuntimeGoose || p.Runtime == RuntimePrint {
		p.Runtime = RuntimeACP
	}
	if p.Mode == "" {
		p.Mode = ModeOneShot
	}
	if p.Version == "" {
		p.Version = "0.0.0"
	}
	for i := range p.Models {
		p.Models[i].Role = strings.ToLower(strings.TrimSpace(p.Models[i].Role))
		p.Models[i].Provider = strings.ToLower(strings.TrimSpace(p.Models[i].Provider))
		p.Models[i].ID = strings.TrimSpace(p.Models[i].ID)
	}
	p.Runtime = strings.ToLower(strings.TrimSpace(p.Runtime))
	p.Mode = strings.ToLower(strings.TrimSpace(p.Mode))
	if p.Mode == "oneshot" {
		p.Mode = ModeOneShot
	}
}

func splitFrontMatter(raw []byte) (front []byte, body []byte, err error) {
	b := bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n"))
	b = bytes.TrimPrefix(b, []byte("\ufeff"))
	if !bytes.HasPrefix(b, []byte("---\n")) && !bytes.Equal(b, []byte("---")) {
		return nil, nil, fmt.Errorf("PLAY.md must start with YAML front matter delimited by ---")
	}
	rest := b[4:]
	idx := bytes.Index(rest, []byte("\n---\n"))
	endOnly := bytes.Index(rest, []byte("\n---"))
	if idx >= 0 {
		front = rest[:idx]
		body = rest[idx+5:]
		return front, body, nil
	}
	if endOnly >= 0 && endOnly+4 == len(rest) {
		return rest[:endOnly], nil, nil
	}
	// Closing --- at EOF without trailing newline.
	if bytes.HasSuffix(rest, []byte("\n---")) {
		return rest[:len(rest)-4], nil, nil
	}
	return nil, nil, fmt.Errorf("PLAY.md front matter is missing a closing --- line")
}
