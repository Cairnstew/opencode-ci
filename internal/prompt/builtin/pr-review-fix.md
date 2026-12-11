---
name: pr-review-fix
description: Review a pull request diff and apply minimal fixes for blocking issues
agent: build
---
## Task

Review the pull request diff supplied below. Report what is wrong, then fix the
`blocker` and `major` findings in place with the smallest change that makes the
pull request correct. If the diff is sound, change nothing.

- Mode: {{default "fix" .mode}}
- Change budget: {{default "6 files" .max_files}}
- Pull request: {{default "(no title or description provided)" .request}}

In `review` mode you are read-only: report findings and make no edits. In `fix`
mode (the default) you may edit, but only for issues you can point to in the
diff or in a file the diff directly depends on.

## Review

Read the changed files and the files they directly depend on. Check, in order:

1. **Correctness** — does the change do what it claims, including error paths,
   edge cases, and concurrency?
2. **Regressions** — does it break an existing caller, contract, or default?
3. **Tests** — is the new behaviour covered? Does an existing test now fail?
4. **Security** — untrusted input, credentials, shell construction, permissions,
   and anything that widens a public boundary.
5. **Scope** — unrelated edits, reformatting, or a dependency added without a
   reason.

Do not invent findings. If a concern needs a product decision, report it instead
of guessing.

## Fixing

Fix only `blocker` and `major` findings. Leave `minor` and `nit` findings as
comments. When you fix:

- Touch only files in the diff or files that must change to keep the result
  compiling and tested.
- Keep the fix smaller than the problem; do not refactor around it.
- Never delete, skip, or weaken a test, check, or linter to make the result pass.
- Run the narrowest relevant test or check and keep the exact command.
- Stop and report if the fixes would exceed the change budget.

## Constraints

- Do not change behaviour beyond the findings you report.
- Do not reformat code you did not change.
- Do not add a dependency unless the fix requires it; justify it in the report.
- Do not read or write secrets, credentials, or CI environment files.
- Do not merge, push, or comment; the workflow owns publication.

## Output

Return:

1. `## Verdict` — `approve` or `request-changes`, with a one-line reason.
2. `## Findings` — a table of severity, `file:line`, problem, and status
   (`fixed` or `reported`); write "No findings" when the diff is sound.
3. `## Changes` — files changed and why, or "none".
4. `## Verification` — each command run and its result, or "not run" with the
   reason.
