// Package config loads host tool config (TOML) and resolves search paths.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

const appName = "plaze"

// Config is host/tool behavior. Missing file means defaults.
type Config struct {
	ACP   ACP   `toml:"acp"`
	Paths Paths `toml:"paths"`

	// ConfigDir is the directory used for defaults (not from the file).
	ConfigDir string `toml:"-"`
}

// ACP is the Agent Client Protocol agent to spawn.
type ACP struct {
	// Argv is the agent server command. Default: goose acp.
	Argv []string `toml:"argv"`
}

// Paths lists extra play package roots.
type Paths struct {
	PlayPath []string `toml:"play_path"`
}

// Default returns built-in defaults (no file).
func Default() Config {
	return Config{
		ACP:       ACP{Argv: []string{"goose", "acp"}},
		ConfigDir: ConfigDir(),
	}
}

// Load reads config.toml if present. Missing file is not an error.
func Load() (Config, error) {
	cfg := Default()
	path := ConfigFile()
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return applyEnv(cfg), nil
		}
		return cfg, err
	}
	if err := toml.Unmarshal(raw, &cfg); err != nil {
		return cfg, fmt.Errorf("parse %s: %w", path, err)
	}
	cfg.ConfigDir = ConfigDir()
	if len(cfg.ACP.Argv) == 0 {
		cfg.ACP.Argv = []string{"goose", "acp"}
	}
	return applyEnv(cfg), nil
}

func applyEnv(cfg Config) Config {
	if v := strings.TrimSpace(os.Getenv("PLAZE__ACP_ARGV")); v != "" {
		cfg.ACP.Argv = strings.Fields(v)
	}
	return cfg
}

// ConfigDir is $PLAZE__CONFIG_DIR or $XDG_CONFIG_HOME/plaze or ~/.config/plaze.
func ConfigDir() string {
	if v := strings.TrimSpace(os.Getenv("PLAZE__CONFIG_DIR")); v != "" {
		return expandHome(v)
	}
	if v := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); v != "" {
		return filepath.Join(v, appName)
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", appName)
}

// ConfigFile is $PLAZE__CONFIG or <config-dir>/config.toml.
func ConfigFile() string {
	if v := strings.TrimSpace(os.Getenv("PLAZE__CONFIG")); v != "" {
		return expandHome(v)
	}
	return filepath.Join(ConfigDir(), "config.toml")
}

// DataDir is $XDG_DATA_HOME/plaze or ~/.local/share/plaze.
func DataDir() string {
	if v := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); v != "" {
		return filepath.Join(v, appName)
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", appName)
}

// ACPArgv is the agent server command.
func ACPArgv(cfg Config) []string {
	if len(cfg.ACP.Argv) > 0 {
		return cfg.ACP.Argv
	}
	return []string{"goose", "acp"}
}

func expandHome(p string) string {
	if strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return p
		}
		return filepath.Join(home, p[2:])
	}
	return p
}

// EnvPlayPath splits PLAZE__PLAY_PATH (os.PathListSeparator).
func EnvPlayPath() []string {
	raw := strings.TrimSpace(os.Getenv("PLAZE__PLAY_PATH"))
	if raw == "" {
		return nil
	}
	var out []string
	for _, p := range filepath.SplitList(raw) {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		out = append(out, expandHome(p))
	}
	return out
}
