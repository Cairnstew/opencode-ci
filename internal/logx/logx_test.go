package logx

import (
	"bytes"
	"strings"
	"testing"
)

func TestRedaction(t *testing.T) {
	var out bytes.Buffer
	l := New(Options{Out: &out, Level: Info})
	l.AddSecret("super-secret-key")
	l.Info("using super-secret-key", "token", "super-secret-key", "note", "ok")
	got := out.String()
	if strings.Contains(got, "super-secret-key") {
		t.Fatalf("secret leaked: %s", got)
	}
	if !strings.Contains(got, "[REDACTED]") {
		t.Fatalf("expected redaction marker: %s", got)
	}
	if !strings.Contains(got, "note=ok") {
		t.Fatalf("non-secret field lost: %s", got)
	}
}

func TestSecretLikeKeysAreRedacted(t *testing.T) {
	var out bytes.Buffer
	l := New(Options{Out: &out, Level: Info})
	l.Info("value", "api_key", "anything")
	if strings.Contains(out.String(), "anything") {
		t.Fatalf("secret-ish key not redacted: %s", out.String())
	}
}

func TestJSONMode(t *testing.T) {
	var out bytes.Buffer
	l := New(Options{Out: &out, Level: Info, JSON: true})
	l.Info("hello", "k", "v")
	if !strings.Contains(out.String(), `"msg":"hello"`) || !strings.Contains(out.String(), `"k":"v"`) {
		t.Fatalf("unexpected json log: %s", out.String())
	}
}

func TestLevelFilter(t *testing.T) {
	var out bytes.Buffer
	l := New(Options{Out: &out, Level: Warn})
	l.Debug("hidden")
	l.Info("hidden too")
	l.Warn("visible")
	if strings.Contains(out.String(), "hidden") || !strings.Contains(out.String(), "visible") {
		t.Fatalf("level filter failed: %s", out.String())
	}
}
