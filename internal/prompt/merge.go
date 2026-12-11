package prompt

import "sort"

// Merge combines template sets, letting later entries override earlier ones by
// name, and returns the result sorted by name.
//
// This is how a local prompts/ directory shadows a built-in: the local file
// wins, and the same name is never listed or linted twice.
func Merge(sets ...[]Template) []Template {
	byName := make(map[string]Template)
	for _, set := range sets {
		for _, t := range set {
			byName[t.Name] = t
		}
	}
	out := make([]Template, 0, len(byName))
	for _, t := range byName {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
