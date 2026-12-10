package prompt

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed builtin/*.md
var builtinFS embed.FS

// LoadNamed resolves a template by name. Search order:
//
//  1. name as a direct file path
//  2. <dir>/<name>
//  3. <dir>/<name>.md
//  4. the binary's embedded built-in templates
//
// `prompts/` in the repository is a symlink to the embedded directory, so the
// same files are available to humans and to the binary.
func LoadNamed(dir, name string) (Template, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Template{}, fmt.Errorf("prompt: empty template name")
	}
	if st, err := os.Stat(name); err == nil && !st.IsDir() {
		return LoadFile(name)
	}
	candidates := []string{
		filepath.Join(dir, name),
		filepath.Join(dir, name+".md"),
	}
	for _, cand := range candidates {
		if st, err := os.Stat(cand); err == nil && !st.IsDir() {
			return LoadFile(cand)
		}
	}
	base := strings.TrimSuffix(filepath.Base(name), ".md")
	data, err := builtinFS.ReadFile("builtin/" + base + ".md")
	if err != nil {
		return Template{}, fmt.Errorf("prompt: template %q not found (searched %s and built-ins)", name, dir)
	}
	t, err := Parse(string(data))
	if err != nil {
		return Template{}, fmt.Errorf("prompt: parse built-in %s: %w", base, err)
	}
	if t.Name == "" {
		t.Name = base
	}
	t.Path = "builtin/" + base + ".md"
	return t, nil
}

// Builtins returns every embedded template, sorted by name.
func Builtins() ([]Template, error) {
	entries, err := builtinFS.ReadDir("builtin")
	if err != nil {
		return nil, err
	}
	var out []Template
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		t, err := LoadNamed("", strings.TrimSuffix(e.Name(), ".md"))
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
