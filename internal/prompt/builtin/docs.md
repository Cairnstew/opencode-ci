---
name: docs
description: Update documentation to match a change
agent: build
---
## Task

Update the documentation for the supplied change. Match the existing structure
and tone; do not invent features.

## Constraints

- Only edit documentation files unless a code comment is wrong.
- Keep examples runnable.
- Do not reflow unrelated paragraphs.

## Output

Return the files changed, the sections updated, and any documentation that is
still missing.
