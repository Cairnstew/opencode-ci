---
name: triage
description: Classify an issue and propose a scoped plan
agent: plan
---
## Task

Triage the following issue. Classify it, identify the affected area, and produce
an ordered implementation plan with file ownership.

{{default "(The issue is supplied as `issue.md` under `## Repository context`.)" .issue}}

## Constraints

- Do not implement anything.
- Do not speculate about files you have not seen; say what must be checked.
- Keep the plan to at most seven steps.

## Output

Return:

- Type: bug | feature | docs | chore | question
- Severity: low | medium | high
- Affected files or directories
- Ordered plan with a validation step for each item
