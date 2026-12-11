package prompt

import (
	"fmt"
	"regexp"
	"strings"
)

var scaffoldName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// ValidName reports whether name is safe to use as a template file name.
// Names are lower-case letters, digits, and hyphens.
func ValidName(name string) bool {
	name = strings.TrimSuffix(strings.TrimSpace(name), ".md")
	return scaffoldName.MatchString(name)
}

// Scaffold returns a lint-clean starter template. Write it to
// <dir>/<name>.md, then edit the task, variables, and output contract.
func Scaffold(name, description, agent string) string {
	name = strings.TrimSuffix(strings.TrimSpace(name), ".md")
	description = oneLine(description)
	agent = oneLine(agent)
	if description == "" {
		description = "Describe what " + name + " does in one line"
	}
	if agent == "" {
		agent = "build"
	}
	return fmt.Sprintf(`---
name: %s
description: %s
agent: %s
---
## Task

{{default "Describe the single job this template performs." .task}}

## Inputs

- task: the work to do. It is optional; replace it with your own variables and
  document each one here.

## Constraints

- Do not touch files outside the task's scope.
- Do not reformat code you did not change.
- Do not add dependencies unless the task requires them.

## Output

Return:

1. What changed and why.
2. The exact verification commands and their results.
3. Anything left undone, with the reason.
`, name, description, agent)
}

// oneLine collapses whitespace so a description or agent cannot break the
// frontmatter.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
