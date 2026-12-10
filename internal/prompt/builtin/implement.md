---
name: implement
description: Implement a scoped change from an issue or specification
agent: build
---
## Task

Implement the following request:

{{.request}}

## Constraints

- Keep the change minimal and scoped to the request.
- Do not modify unrelated files or reformat untouched code.
- Do not add dependencies unless the request requires them.
- If a test suite exists, run the narrowest relevant tests.

## Acceptance criteria

{{default "- The requested behaviour is implemented and verifiable." .acceptance}}

## Output

Return a concise summary with:

1. Files changed and why.
2. Exact verification commands and their results.
3. Anything not done, with the reason.
