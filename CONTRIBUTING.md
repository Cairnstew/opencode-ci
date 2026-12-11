# Contributing

## Setup

```bash
nix develop          # Go, gopls, golangci-lint, just, jq
# or: go 1.23+ on PATH
```

## Before opening a PR

```bash
just fmt             # gofmt
just vet             # go vet ./...
just test            # go test ./... -race -count=1
just build           # ./bin/opencode-ci
opencode-ci prompt lint --strict prompts/
nix flake check --no-build
```

CI runs the same checks plus `nix build .#opencode-ci`.

## Conventions

- One concept per package; keep the dependency direction shown in
  `docs/architecture.md`.
- Machine-readable output goes to stdout; diagnostics and logs go to stderr.
- Every new gate rule or chain rule needs a table test that names the failure
  mode, not just the happy path.
- Do not log or emit the API key. Register it with the logger and GitHub masker.
- Prompt changes must pass `opencode-ci prompt lint --strict`.
- User-visible behaviour changes need a README or docs update in the same PR.

## Adding a prompt or action

Scaffold a template, then edit and lint it:

```bash
opencode-ci prompt new review-security --description "Review auth changes"
opencode-ci prompt lint --strict prompts/review-security.md
opencode-ci prompt render --template review-security --no-preamble
```

A built-in ships from `internal/prompt/builtin/` (the `prompts/` symlink points
there). A local template in a consumer repo lives in `prompts/`. The full guide,
including variables, chaining, and adding an action input or workflow, is
[`docs/prompts.md`](docs/prompts.md).

## Commit style

Conventional prefixes are preferred: `feat:`, `fix:`, `docs:`, `test:`,
`refactor:`, `chore:`. Keep the subject imperative and under ~72 characters.

## Releasing

Tag `vX.Y.Z`; `.github/workflows/release.yml` runs GoReleaser and publishes
linux/darwin amd64/arm64 archives plus checksums.
