# Security

## Reporting

Please report vulnerabilities privately through GitHub's **Security → Report a
vulnerability** flow, or email the maintainer. Do not open a public issue for a
secret-handling or supply-chain problem.

## Secrets

- The API key is read from `--key`, `--key-file`, `keyEnv`, or opencode's
  `auth.json`. It is never printed. The logger redacts registered secrets and
  the GitHub integration emits `::add-mask::` for the key.
- `run` writes the key to `auth.json` with mode `0600` and an atomic rename.
  Existing provider entries are preserved.
- `gate` and `usage` only need the usage endpoint. Use a dedicated key for CI so
  it can be rotated without touching developer machines.
- Prefer GitHub encrypted secrets over plain workflow env values. The composite
  action takes the key as an input (`opencode-api-key`) because composite
  actions cannot read `secrets` directly; pass
  `${{ secrets.OPENCODE_API_KEY }}`.

## Artifacts

Run artifacts contain the rendered prompt, repository context, the raw model
event stream, and the model response. Treat them as you would a CI log from a
private repository:

- The action uploads `.opencode-ci` by default. Set `upload-artifacts: false` if
  that is not acceptable.
- Artifacts never contain `auth.json`; the auth file lives outside the artifact
  directory.
- Prompt templates are linted for common secret patterns, but linting is not a
  substitute for review.

## Supply chain

- The CLI is built from the action ref with the Go standard library only.
- The action installs `@opencode/cli` from npm. Pin `opencode-version` and the
  action ref (`@<tag>` or a commit SHA) for reproducibility.
- The Nix package builds the same source with `buildGoModule` and no vendored
  dependencies.
