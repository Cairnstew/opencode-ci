package prompt

import (
	"strings"
	"testing"
)

func TestValidName(t *testing.T) {
	valid := []string{"review", "fix-ci", "a1", "docs.md"}
	invalid := []string{"", "../evil", "Review", "fix ci", "-x", "a/b", ".hidden"}
	for _, name := range valid {
		if !ValidName(name) {
			t.Errorf("ValidName(%q) = false, want true", name)
		}
	}
	for _, name := range invalid {
		if ValidName(name) {
			t.Errorf("ValidName(%q) = true, want false", name)
		}
	}
}

func TestScaffoldLintsClean(t *testing.T) {
	tmpl, err := Parse(Scaffold("demo", "", "build"))
	if err != nil {
		t.Fatal(err)
	}
	tmpl.Path = "demo.md"
	if findings := Lint(tmpl); len(findings) > 0 {
		t.Fatalf("scaffold is not lint-clean: %+v", findings)
	}
}

func TestScaffoldRendersWithDefaults(t *testing.T) {
	tmpl, err := Parse(Scaffold("demo", "A demo task", "plan"))
	if err != nil {
		t.Fatal(err)
	}
	if tmpl.Name != "demo" || tmpl.Agent != "plan" || tmpl.Description != "A demo task" {
		t.Fatalf("unexpected frontmatter: %+v", tmpl)
	}
	out, err := Render(tmpl, RenderOptions{NoPreamble: true})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "<no value>") {
		t.Fatalf("unrendered variable:\n%s", out)
	}
	for _, want := range []string{"## Task", "## Constraints", "## Output"} {
		if !strings.Contains(out, want) {
			t.Errorf("scaffold missing %q:\n%s", want, out)
		}
	}
}

func TestScaffoldCollapsesFrontmatter(t *testing.T) {
	tmpl, err := Parse(Scaffold("demo", "line one\nline two", "build\nextra"))
	if err != nil {
		t.Fatal(err)
	}
	if tmpl.Description != "line one line two" {
		t.Errorf("description = %q", tmpl.Description)
	}
	if tmpl.Agent != "build extra" {
		t.Errorf("agent = %q", tmpl.Agent)
	}
}
