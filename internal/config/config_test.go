package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, ".opencode-ci.json")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDefaultsValidate(t *testing.T) {
	cfg := Default()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("default invalid: %v", err)
	}
	if cfg.Timeout().Minutes() != 45 {
		t.Fatalf("unexpected timeout %s", cfg.Timeout())
	}
	if !cfg.Archived() || !cfg.AutoApprove() {
		t.Fatal("defaults should archive and auto-approve")
	}
}

func TestLoadMergesDefaults(t *testing.T) {
	path := writeConfig(t, `{
	  "run": {"timeout": "5m", "agent": "reviewer"},
	  "gate": {"windows": {"monthly": {"hard": 99}}}
	}`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Source != path {
		t.Fatalf("source not recorded: %q", cfg.Source)
	}
	if cfg.Run.Timeout != "5m" || cfg.Run.Agent != "reviewer" {
		t.Fatalf("override not applied: %+v", cfg.Run)
	}
	if cfg.Gate.Windows["monthly"].Hard == nil || *cfg.Gate.Windows["monthly"].Hard != 99 {
		t.Fatalf("monthly hard override lost: %+v", cfg.Gate.Windows["monthly"])
	}
	if cfg.Gate.Windows["rolling"].Hard == nil {
		t.Fatal("unrelated window default was dropped")
	}
	if cfg.APIURL == "" || len(cfg.KeyEnv) == 0 {
		t.Fatal("defaults lost")
	}
}

func TestLoadRejectsBadChain(t *testing.T) {
	path := writeConfig(t, `{
	  "chains": {"default": [
	    {"model": "a", "maxMonthlyPercent": 50},
	    {"model": "b", "maxMonthlyPercent": 60}
	  ]}
	}`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected capped-terminal validation error")
	}
}

func TestLoadRejectsBadTimeout(t *testing.T) {
	path := writeConfig(t, `{"run": {"timeout": "soon"}}`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestChainForFallsBackToDefault(t *testing.T) {
	cfg := Default()
	if entries, name := cfg.ChainFor("nope"); len(entries) == 0 || name != "default" {
		t.Fatalf("expected default chain, got %q with %d entries", name, len(entries))
	}
	if _, name := cfg.ChainFor(""); name != "default" {
		t.Fatalf("expected default chain for empty agent, got %q", name)
	}
}

func TestEnvOverrides(t *testing.T) {
	t.Setenv("OPENCODE_CI_API_URL", "https://example.test/usage")
	t.Setenv("OPENCODE_CI_ARTIFACTS_DIR", "/tmp/artifacts")
	t.Setenv("OPENCODE_CI_KEY_ENV", "FOO_KEY, BAR_KEY")
	cfg, err := Load(t.TempDir() + "/missing.json")
	if err == nil {
		t.Fatal("expected missing config error")
	}
	// Load with no explicit path uses discovery/defaults and does not fail.
	cfg, err = Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIURL != "https://example.test/usage" || cfg.ArtifactsDir != "/tmp/artifacts" {
		t.Fatalf("env overrides not applied: %+v", cfg)
	}
	if len(cfg.KeyEnv) != 2 || cfg.KeyEnv[0] != "FOO_KEY" {
		t.Fatalf("key env not applied: %+v", cfg.KeyEnv)
	}
}
