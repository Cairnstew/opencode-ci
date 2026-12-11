# Security

## Reporting

Please report vulnerabilities privately through GitHub's **Security → Report a
vulnerability** flow, or email the maintainer. Do not open a public issue for a
secret-handling or supply-chain problem.

## Key isolation

The credential is treated as a per-step secret, not a job-wide environment
variable:

- The composite action does **not** write the key to `GITHUB_ENV`. It is passed
  only to the `Run opencode-ci` step's `env`, so later steps (artifact upload,
  caller steps) never inherit it.
- `auth.json` is written under an ephemeral `XDG_DATA_HOME` in
  `$RUNNER_TEMP/opencode-ci-data`, with `umask 077`, and the directory is
  deleted when the run step exits.
- Before artifacts are uploaded, the CLI replaces any occurrence of the
  credential in `prompt.md`, `events.ndjson`, `stderr.log`, `response.md`,
  `run.json`, and the summary with `[REDACTED]`. This covers an agent or tool
  echoing an environment value.
- OIDC exchanges a one-hour token; no long-lived key is stored.
- Environment deployment branch policies restrict the OIDC credential/secret to
  `main` and `v*` tags. PR refs and forks cannot use it.

## Secrets

- **Prefer OIDC** (one-hour token, no stored secret). The credential is
  environment-scoped and the environment is restricted to `main`/`v*`.
  Entitlement/scope requirements: [`docs/credentials.md`](docs/credentials.md).
- If you must store a key, use an encrypted GitHub secret and pass
  `opencode-api-key: ${{ secrets.OPENCODE_API_KEY }}` (composite actions cannot
  read `secrets` directly). Do not use the production credential for PR jobs;
  use a separate low-budget key.
- The API key is read from `--key`, `--key-file`, `keyEnv`, or opencode's
  `auth.json`. It is never printed. The logger redacts registered secrets and
  the GitHub integration emits `::add-mask::` for the key.
- `run` writes the key to `auth.json` with mode `0600` and an atomic rename.
  Existing provider entries are preserved.
- `gate` and `usage` only need the usage endpoint. Use a dedicated key for CI so
  it can be rotated without touching developer machines.

## Repository controls

- `main` is protected by a ruleset: PR required, linear history, no
  deletions/force pushes, required `Test`/`Nix`/`Secrets`/`Actions` checks.
- `v*` tags cannot be deleted, force-updated, or moved.
- `production` restricts the credential to `main`/`v*`; admins cannot bypass.
- Secret scanning and push protection are enabled; Dependabot security updates
  are enabled.
- The default workflow token is read-only
  (`can_approve_pull_request_reviews: false`).
- `CODEOWNERS` marks workflows, `action.yml`, and credential-handling code.
- The `Security` workflow runs gitleaks and actionlint on every PR/push.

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
