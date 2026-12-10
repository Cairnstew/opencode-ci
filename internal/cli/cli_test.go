package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

const lowUsage = `{"usage":{
  "rolling":{"percent":1,"status":"ok","resetsAt":"2026-12-10T23:00:00Z"},
  "weekly":{"percent":2,"status":"ok","resetsAt":"2026-12-14T00:00:00Z"},
  "monthly":{"percent":3,"status":"ok","resetsAt":"2026-12-20T09:25:34Z"}
}}`

const highUsage = `{"usage":{
  "rolling":{"percent":1,"status":"ok","resetsAt":"2026-12-10T23:00:00Z"},
  "weekly":{"percent":2,"status":"ok","resetsAt":"2026-12-14T00:00:00Z"},
  "monthly":{"percent":99,"status":"exceeded","resetsAt":"2026-12-20T09:25:34Z"}
}}`

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestVersion(t *testing.T) {
	code, out, _ := runCLI(t, "version")
	if code != 0 || !strings.Contains(out, "opencode-ci") {
		t.Fatalf("unexpected version output: code=%d out=%q", code, out)
	}
}

func TestGateAllow(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "usage.json", lowUsage)
	code, out, stderr := runCLI(t, "gate", "--usage-file", path, "--no-github", "--json")
	if code != 0 {
		t.Fatalf("want exit 0, got %d (%s)", code, stderr)
	}
	if !strings.Contains(out, `"decision": "allow"`) {
		t.Fatalf("unexpected output: %s", out)
	}
}

func TestGateBlock(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "usage.json", highUsage)
	code, out, _ := runCLI(t, "gate", "--usage-file", path, "--no-github", "--json")
	if code != 20 {
		t.Fatalf("want exit 20, got %d (%s)", code, out)
	}
	if !strings.Contains(out, `"should_run": false`) {
		t.Fatalf("unexpected output: %s", out)
	}
}

func TestGateExitOnNever(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "usage.json", highUsage)
	code, _, _ := runCLI(t, "gate", "--usage-file", path, "--no-github", "--exit-on", "never", "--quiet")
	if code != 0 {
		t.Fatalf("want exit 0, got %d", code)
	}
}

func TestGateWritesOutputFile(t *testing.T) {
	dir := t.TempDir()
	usagePath := writeFile(t, dir, "usage.json", lowUsage)
	outPath := filepath.Join(dir, "gate.json")
	code, _, _ := runCLI(t, "gate", "--usage-file", usagePath, "--no-github", "--out", outPath, "--quiet")
	if code != 0 {
		t.Fatalf("unexpected exit %d", code)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"decision": "allow"`) {
		t.Fatalf("unexpected gate file: %s", data)
	}
}

func TestPromptLintBuiltins(t *testing.T) {
	code, out, stderr := runCLI(t, "prompt", "lint", "--dir", "/nonexistent")
	if code != 0 {
		t.Fatalf("builtins should lint clean: code=%d out=%s stderr=%s", code, out, stderr)
	}
	if !strings.Contains(out, "clean") {
		t.Fatalf("unexpected output: %s", out)
	}
}

func TestPromptRenderReview(t *testing.T) {
	code, out, stderr := runCLI(t, "prompt", "render", "--template", "review", "--no-preamble")
	if code != 0 {
		t.Fatalf("render failed: %d %s", code, stderr)
	}
	if !strings.Contains(out, "## Task") || !strings.Contains(out, "## Output") {
		t.Fatalf("unexpected rendered prompt: %s", out)
	}
}

func TestReport(t *testing.T) {
	dir := t.TempDir()
	events := writeFile(t, dir, "events.ndjson", `{"type":"session","sessionID":"ses_1"}
{"type":"text","text":"hi"}
{"type":"error","message":"boom"}
`)
	code, out, stderr := runCLI(t, "report", "--events", events, "--json", "--fail-on-error")
	if code != 1 {
		t.Fatalf("want exit 1 for errors, got %d (%s)", code, stderr)
	}
	if !strings.Contains(out, `"sessionId": "ses_1"`) || !strings.Contains(out, `"boom"`) {
		t.Fatalf("unexpected report: %s", out)
	}
}

func TestConfigCommand(t *testing.T) {
	code, out, _ := runCLI(t, "config")
	if code != 0 {
		t.Fatalf("config failed: %d", code)
	}
	if !strings.Contains(out, `"apiUrl"`) || !strings.Contains(out, `"default"`) {
		t.Fatalf("unexpected config output: %s", out)
	}
}
