// Package config loads the `.opencode-ci.json` policy document.
//
// Precedence (highest first):
//
//	--config flag  >  $OPENCODE_CI_CONFIG  >  ./.opencode-ci.json
//	               >  ./.github/opencode-ci.json
//	               >  $XDG_CONFIG_HOME/opencode-ci/config.json
//	               >  built-in defaults
//
// A small set of environment variables override individual fields so a
// workflow can tune one thing without editing the committed config.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Cairnstew/opencode-ci/internal/chain"
	"github.com/Cairnstew/opencode-ci/internal/gate"
	"github.com/Cairnstew/opencode-ci/internal/usage"
)

// OpenCode holds the binary invocation defaults.
type OpenCode struct {
	Binary string   `json:"binary,omitempty"`
	Args   []string `json:"args,omitempty"`
}

// Run holds headless execution defaults.
type Run struct {
	Timeout         string `json:"timeout,omitempty"`
	Agent           string `json:"agent,omitempty"`
	Model           string `json:"model,omitempty"`
	Format          string `json:"format,omitempty"` // json|default
	Archived        *bool  `json:"archived,omitempty"`
	Auto            *bool  `json:"auto,omitempty"`
	MaxContextBytes int    `json:"maxContextBytes,omitempty"`
	AuthProvider    string `json:"authProvider,omitempty"`
	DecisionLog     string `json:"decisionLog,omitempty"`
	SliceFile       string `json:"sliceFile,omitempty"`
}

// Config is the full document.
type Config struct {
	APIURL       string                   `json:"apiUrl,omitempty"`
	KeyEnv       []string                 `json:"keyEnv,omitempty"`
	OpenCode     OpenCode                 `json:"opencode,omitempty"`
	Gate         gate.Policy              `json:"gate,omitempty"`
	Chains       map[string][]chain.Entry `json:"chains,omitempty"`
	Run          Run                      `json:"run,omitempty"`
	ArtifactsDir string                   `json:"artifactsDir,omitempty"`
	Source       string                   `json:"-"`
}

func boolPtr(v bool) *bool { return &v }

// Default returns the built-in configuration.
//
// The default chain mirrors the nixos-config shape: a lead paid model with
// weekly/monthly caps and budget pacing, a second capped model, and a
// cap-free free-model terminal so ordinary work degrades instead of failing.
func Default() Config {
	f := func(v float64) *float64 { return &v }
	return Config{
		APIURL: usage.DefaultAPIURL,
		KeyEnv: []string{"OPENCODE_API_KEY", "OPENCODE_GO_API_KEY", "OPENCODE_ZEN_API_KEY"},
		OpenCode: OpenCode{
			Binary: "opencode",
		},
		Gate: gate.DefaultPolicy(),
		Chains: map[string][]chain.Entry{
			"default": {
				{
					Model:             "opencode-go/deepseek-v4.1-flash",
					MaxWeeklyPercent:  f(80),
					MaxMonthlyPercent: f(90),
					Pacing: chain.Pacing{
						Enable: true,
						Mode:   "budget",
					},
				},
				{
					Model:             "opencode-go/muse-spark-1.3-contributor",
					MaxWeeklyPercent:  f(95),
					MaxMonthlyPercent: f(95),
				},
				{
					Model: "opencode-go/longcat-2.5-preview-free",
				},
			},
		},
		Run: Run{
			Timeout:         "45m",
			Agent:           "build",
			Format:          "json",
			Archived:        boolPtr(true),
			Auto:            boolPtr(true),
			MaxContextBytes: 256 * 1024,
			AuthProvider:    "opencode-go",
			DecisionLog:     ".opencode-ci/model-select.log",
			SliceFile:       ".opencode-ci/slices.json",
		},
		ArtifactsDir: ".opencode-ci",
	}
}

// Load returns the effective config and records where it came from in Source.
func Load(explicit string) (Config, error) {
	cfg := Default()
	path := explicit
	if path == "" {
		path = os.Getenv("OPENCODE_CI_CONFIG")
	}
	if path == "" {
		path = discover()
	}
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return cfg, fmt.Errorf("config: read %s: %w", path, err)
		}
		// Decode into the defaults: omitted fields keep their default value.
		if err := json.Unmarshal(data, &cfg); err != nil {
			return cfg, fmt.Errorf("config: parse %s: %w", path, err)
		}
		cfg.Source = path
	}

	applyEnv(&cfg)
	if err := cfg.Validate(); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func discover() string {
	candidates := []string{
		".opencode-ci.json",
		filepath.Join(".github", "opencode-ci.json"),
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		candidates = append(candidates, filepath.Join(xdg, "opencode-ci", "config.json"))
	} else if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, ".config", "opencode-ci", "config.json"))
	}
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

func applyEnv(cfg *Config) {
	if v := strings.TrimSpace(os.Getenv("OPENCODE_CI_API_URL")); v != "" {
		cfg.APIURL = v
	}
	if v := strings.TrimSpace(os.Getenv("OPENCODE_CI_KEY_ENV")); v != "" {
		var names []string
		for _, part := range strings.Split(v, ",") {
			if p := strings.TrimSpace(part); p != "" {
				names = append(names, p)
			}
		}
		if len(names) > 0 {
			cfg.KeyEnv = names
		}
	}
	if v := strings.TrimSpace(os.Getenv("OPENCODE_CI_ARTIFACTS_DIR")); v != "" {
		cfg.ArtifactsDir = v
	}
	if v := strings.TrimSpace(os.Getenv("OPENCODE_CI_TIMEOUT")); v != "" {
		cfg.Run.Timeout = v
	}
	if v := strings.TrimSpace(os.Getenv("OPENCODE_CI_MODEL")); v != "" {
		cfg.Run.Model = v
	}
	if v := strings.TrimSpace(os.Getenv("OPENCODE_CI_AGENT")); v != "" {
		cfg.Run.Agent = v
	}
	if v := strings.TrimSpace(os.Getenv("OPENCODE_CI_OPENCODE_BIN")); v != "" {
		cfg.OpenCode.Binary = v
	}
}

// Validate checks every section.
func (c *Config) Validate() error {
	if strings.TrimSpace(c.APIURL) == "" {
		return errors.New("config: apiUrl must not be empty")
	}
	if len(c.KeyEnv) == 0 {
		return errors.New("config: keyEnv must list at least one env var")
	}
	if err := c.Gate.Validate(); err != nil {
		return err
	}
	for name, entries := range c.Chains {
		if err := chain.Validate(entries); err != nil {
			return fmt.Errorf("config: chains.%s: %w", name, err)
		}
	}
	if c.Run.Format != "" && c.Run.Format != "json" && c.Run.Format != "default" {
		return fmt.Errorf("config: run.format must be json|default, got %q", c.Run.Format)
	}
	if _, err := time.ParseDuration(c.Run.Timeout); err != nil {
		return fmt.Errorf("config: run.timeout: %w", err)
	}
	if c.Run.MaxContextBytes < 0 {
		return errors.New("config: run.maxContextBytes must be >= 0")
	}
	if c.ArtifactsDir == "" {
		return errors.New("config: artifactsDir must not be empty")
	}
	return nil
}

// Timeout returns the parsed run timeout.
func (c Config) Timeout() time.Duration {
	d, err := time.ParseDuration(c.Run.Timeout)
	if err != nil || d <= 0 {
		return 45 * time.Minute
	}
	return d
}

// ChainFor returns the chain for an agent, falling back to `default`.
func (c Config) ChainFor(agent string) ([]chain.Entry, string) {
	if agent != "" {
		if entries, ok := c.Chains[agent]; ok && len(entries) > 0 {
			return entries, agent
		}
	}
	if entries, ok := c.Chains["default"]; ok && len(entries) > 0 {
		return entries, "default"
	}
	return nil, ""
}

// Archived reports whether runs should be archived by default.
func (c Config) Archived() bool {
	if c.Run.Archived == nil {
		return true
	}
	return *c.Run.Archived
}

// AutoApprove reports whether runs should pass --auto by default.
func (c Config) AutoApprove() bool {
	if c.Run.Auto == nil {
		return true
	}
	return *c.Run.Auto
}

// Marshal returns the effective config as indented JSON (used by `config`
// diagnostics and tests).
func (c Config) Marshal() ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}
