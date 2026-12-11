package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRedactArtifacts(t *testing.T) {
	dir := t.TempDir()
	secret := "super-secret-key-123"
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("token="+secret+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("clean\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	redactArtifacts(dir, []string{secret}, nil)

	a, _ := os.ReadFile(filepath.Join(dir, "a.txt"))
	if strings.Contains(string(a), secret) || !strings.Contains(string(a), "[REDACTED]") {
		t.Fatalf("secret not redacted: %s", a)
	}
	st, _ := os.Stat(filepath.Join(dir, "a.txt"))
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("mode changed to %o", st.Mode().Perm())
	}
	b, _ := os.ReadFile(filepath.Join(dir, "b.txt"))
	if string(b) != "clean\n" {
		t.Fatalf("clean file modified: %q", b)
	}
}

func TestRedactArtifactsSkipsSymlinks(t *testing.T) {
	dir := t.TempDir()
	outsideDir := t.TempDir()
	outside := filepath.Join(outsideDir, "outside.txt")
	secret := "super-secret-key-456"
	if err := os.WriteFile(outside, []byte("token="+secret+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "link.txt")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	redactArtifacts(dir, []string{secret}, nil)

	data, err := os.ReadFile(outside)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), secret) {
		t.Fatalf("redaction followed a symlink outside the artifact directory: %q", data)
	}
}
