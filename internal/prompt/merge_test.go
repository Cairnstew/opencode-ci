package prompt

import "testing"

func TestMergeOverridesByName(t *testing.T) {
	base := []Template{
		{Name: "review", Description: "builtin review"},
		{Name: "harden", Description: "builtin harden"},
	}
	local := []Template{
		{Name: "review", Description: "local review"},
		{Name: "verify", Description: "local verify"},
	}
	got := Merge(base, local)
	if len(got) != 3 {
		t.Fatalf("want 3 templates, got %d: %+v", len(got), got)
	}
	want := []string{"harden", "review", "verify"}
	for i, name := range want {
		if got[i].Name != name {
			t.Errorf("position %d = %q, want %q", i, got[i].Name, name)
		}
	}
	if got[1].Description != "local review" {
		t.Errorf("local template did not override: %q", got[1].Description)
	}
}
