# Project hardening runner

`harden` and `verify` are built-in templates for a two-stage project run. They
are deliberately not scheduled and not part of this repository's CI: you start
them with `workflow_dispatch`, review the artifacts, and decide what to keep.

## Why two stages

A single "clean up the project" prompt drifts: it rewrites instead of moving
code, skips verification, and reports success without evidence. Splitting the
work gives each stage one job and one contract.

| Template | Agent | Job |
|---|---|---|
| `harden` | build | Survey the project, rank phases, harden and modularize, verify each phase, hand off. |
| `verify` | build | Run the project's own checkers, classify failures, fix only what the change caused. |

`harden` is the runner. `verify` is the checker it chains into.

## Modes

Both templates take a `mode` variable so the same prompt works for a dry run
and a real change:

- `harden` `mode=plan` (default) — read-only: survey, ranked plan, proposed
  diffs in the response. `mode=apply` — edit the working tree in phases.
- `verify` `mode=report` — run checkers, change nothing. `mode=fix` (default) —
  repair `caused` failures only.

Other variables: `scope` (focus area; blank means the whole project) and
`max_files` (change budget).

## The safety envelope

The prompts are written to be safe to run unattended, but the workflow still
owns the blast radius:

- **Manual only.** `workflow_dispatch` with a `confirm-spend` gate. No
  `schedule`, `push`, or `pull_request` trigger.
- **Plan by default.** No edits and no pull request until you choose `apply`.
- **One branch, one PR.** `apply` opens a pull request for review; nothing
  merges automatically.
- **Budget first.** The `gate` step runs before the paid step, and the ledger
  is cached across runs.
- **No scope widening.** The templates forbid reformatting untouched code,
  deleting tests, skipping checks, loosening linters, and touching secrets or
  CI environment files.
- **Stop on ambiguity.** A phase that needs a product decision is reported in
  the handoff instead of guessed.

## Chaining

`harden` returns a stable handoff (`## Survey`, `## Plan`, `## Changes`,
`## Verification`, `## Handoff`). Feed the response artifact to `verify` as
context:

```yaml
      - name: Harden and modularize
        id: harden
        uses: Cairnstew/opencode-ci@v0.4.0
        with:
          command: run
          prompt-template: harden
          vars: |
            mode=apply
          artifacts-dir: .opencode-ci

      - name: Verify the change
        id: verify
        if: steps.harden.outputs.exit_code == '0'
        uses: Cairnstew/opencode-ci@v0.4.0
        with:
          command: run
          prompt-template: verify
          vars: |
            mode=fix
          context: ${{ steps.harden.outputs.response_file }}
```

`verify` ends with `## Chain: stop | repeat`. On `repeat`, run it again; on
`stop`, every check passes or only out-of-scope failures remain. The same
handoff can also be consumed by a project's own CI once the pull request opens.

A complete, copy-pasteable workflow is in
[`examples/harden-project.yml`](../examples/harden-project.yml).

## Reviewing the output

Read these before merging an `apply` run:

1. The `## Survey` section — did it find the real build and check commands?
2. The `## Plan` — is each phase small and independently verifiable?
3. The `## Changes` — are they moves and minimal fixes, or a rewrite?
4. The `## Verification` table — every phase needs a command and a result.
5. The `## Handoff` — phases left open and why.

If the plan is a rewrite, stop and narrow `scope`. The templates treat a small,
verified change as the success case, not a large diff.
