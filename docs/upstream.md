# Upstream issue reporting

An `issue-fix` run can discover that the root cause lives in another repository
(a dependency, tool, or service). This feature lets the run report that defect,
track it across repositories, and restart the source issue when the upstream
issue is resolved.

Hard rules:

- Writes are **owner-only**. The GitHub App is installed on `@Cairnstew`
  repositories; anything else is recorded as a proposal on the source issue and
  never filed.
- **No webhooks.** A scheduled watcher polls the upstream issues. No receiver or
  public endpoint is required.
- The model never calls GitHub. It writes `upstream.json`; deterministic Go code
  validates, deduplicates, redacts, and files.

## Flow

```
issue-fix run
   └─ writes upstream.json
        └─ opencode-ci upstream file
             ├─ propose: one comment on the source issue
             └─ file: create/update upstream issue
                      + tracking comment + upstream:pending
                         └─ scheduled upstream poll
                              ├─ resolved → dispatch issue-fix again
                              ├─ not planned → upstream:wontfix
                              └─ transferred → follow and keep watching
```

## Fresh-project setup

You need: the App installed on the source and target repositories, two secrets,
two workflows, and one config block.

### 1. Install the App

The App must be installed on every repository it may write to (issues only):

1. Open the App settings (`opencode-ci-network`) → **Install App**.
2. Select the repositories (or all repositories for the account).
3. Record the **App ID** from the App settings page.

The App needs `Issues: Read and write` and `Metadata: Read`. Do not grant
`Contents` or `Pull requests`; the current feature does not use them.

### 2. Store credentials

```bash
# In each consumer repository:
gh secret set OPENCODE_CI_APP_PRIVATE_KEY < path/to/app.private-key.pem
gh variable set OPENCODE_CI_APP_ID --body "<app-id>"

# Optional: restrict the installation token to named repositories.
# Empty = every repository the App is installed on for the owner.
gh variable set OPENCODE_UPSTREAM_REPOS --body "opencode-ci,tickerkit"
```

Keep the key at mode `0600`, never commit it, and delete the local copy after
storing it. The repository `.gitignore` should contain `/.secrets/` and
`*.private-key.pem`.

### 3. Add the workflows

Copy from this repository:

- [`examples/issue-fix.yml`](../examples/issue-fix.yml)
- [`examples/upstream-watch.yml`](../examples/upstream-watch.yml)

The only version to adjust is the `Cairnstew/opencode-ci@vX.Y.Z` pin.

### 4. Configure

Add to `.opencode-ci.json` (or rely on the defaults):

```json
{
  "upstream": {
    "enabled": true,
    "mode": "propose",
    "owners": ["your-owner"],
    "maxPerRun": 3,
    "maxPerDay": 5,
    "maxLinksPerIssue": 5,
    "maxRestarts": 3
  }
}
```

Set the repository variable that flips propose to file **after** a trial run:

```bash
gh variable set OPENCODE_UPSTREAM_MODE --body file
gh variable set OPENCODE_UPSTREAM_ALLOW --body "your-owner"
```

### 5. Create labels

```bash
opencode-ci upstream init --repo owner/name
```

or run the setup workflow (`examples/upstream-setup.yml`) with **Run workflow**.

### 6. Verify

```bash
opencode-ci upstream doctor
```

It reports (without printing secrets) whether the token covers the allowlist,
the labels exist, the dispatch workflow exists, and the config parses. Then open
a test issue and confirm the propose comment appears.

Expected time: under ten minutes, with no source edits.

## Commands

```
opencode-ci upstream file    --spec PATH --issue N [--mode propose|file]
opencode-ci upstream poll    [--label upstream:pending] [--dry-run]
opencode-ci upstream status  --issue N [--json]
opencode-ci upstream init    [--repo OWNER/NAME] [--dry-run]
opencode-ci upstream doctor  [--json]
```

`file` is safe to re-run: entries are matched by `key` and the hidden marker, so
a repeat run updates instead of duplicating. A missing `upstream.json` is a
no-op, so the workflow needs no conditional step.

`poll` only reads open source issues carrying `upstream:pending`. It never
comments on the upstream issue.

## Where state lives

One tracking comment per source issue (`<!-- opencode-upstream-links -->`)
contains a JSON block: link states, attempt count, and the restart cap. Labels
make enumeration cheap. There is no committed ledger and no database.

Upstream state transitions:

| Upstream | Source state | Action |
|---|---|---|
| open | `pending` | wait |
| closed, completed (`state_reason=completed`) | `resolved` | label, comment, dispatch |
| closed, not planned | `wontfix` | label, comment; human decides |
| transferred (301) | `transferred` | follow the new repository, keep watching |
| deleted / issues disabled / archived | `unavailable` | `upstream:needs-human` |
| reopened after resolved | `pending` | watch again; counts against the restart cap |

The restarted run receives `upstream_status` (for example
`resolved:Cairnstew/opencode-ci#16`) and the tracking comment as
`upstream.md` context. The `issue-fix` prompt uses that to remove a local
workaround or pin, rerun the checks, and decide whether the source issue is
finished.

## Security

- The model output is untrusted: field rules, size caps, credential-pattern
  scanning, HTML and `@mention` neutralisation, and an owner allowlist are
  enforced in Go.
- `sensitive: true` (or a credential/CVE-shaped report) is never filed.
- `UPSTREAM_TOKEN` is step-scoped; it is never written to `GITHUB_ENV`, an
  artifact, or the step summary.
- Upstream issues are filed once and never edited by the poller. Updates happen
  only when the same source issue reports materially new evidence.

## Troubleshooting

| Symptom | Cause / fix |
|---|---|
| `upstream file: ... is outside the upstream allowlist` | `owners`/`repos` do not match, or `upstream.enabled=false`. The link is still recorded as a proposal. |
| `403` when filing | App not installed on the target repo, or `Issues` permission missing. Run `upstream doctor`. |
| No propose comment | The model did not write `upstream.json` (no findings) or the run failed before the publish step. Check the run artifact. |
| Watcher does not restart | Source issue lacks `upstream:pending`, the tracking comment was deleted, or `maxRestarts` was reached (`upstream:needs-human`). |
| Labels missing | Run `opencode-ci upstream init`; label creation needs `issues: write` on the source repo. |
| Duplicate upstream issue | The hidden marker was removed by an edit. Close the duplicate; the next run adopts the surviving issue by `key`. |
