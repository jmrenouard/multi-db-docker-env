# Release Pipeline (GitHub Actions) Reference

Specification for `.github/workflows/release.yml`,
`.github/workflows/docker_publish.yml`, `.github/workflows/docs-publish.yml`,
and `scripts/release_notes.py`.

## End-to-End Pipeline Flow

```mermaid
flowchart LR
    T["Tag v*.*.* or manual dispatch"] --> V["release.yml: validate"]
    V --> R["release.yml: release"]
    R -->|Dry-run| A["Upload release-dist Artifact"]
    R -->|Tag or publish=true| G["Publish GitHub Release"]
    G -->|workflow_run v* success| D["docker_publish.yml: build-and-push"]
    D --> H["Push Multi-Arch & Overview Sync"]
    G -->|workflow_run v* success| P["docs-publish.yml: verify-and-build"]
    P --> S["IONOS SFTP Versioned Site"]
```

## Release Workflow (`.github/workflows/release.yml`)

### Triggers, Inputs, and Permissions

| Item | Value | Details |
| :--- | :--- | :--- |
| Workflow | `Release & Distribution` | File `.github/workflows/release.yml` (`ubuntu-latest`, Python `3.11`, Go from `go.mod`). |
| Tag trigger | `push.tags: 'v*.*.*'` | Validates, builds assets, and publishes GitHub Release. |
| Manual trigger | `workflow_dispatch` | Inputs: `tag` (`string`, default `''` -> `v<VERSION>`), `publish` (`boolean`, default `false`). |
| Permissions | `contents: write` | GitHub Release creation and asset upload only (Docker push moved to `docker_publish.yml`). |

### Jobs and Outputs

| Job | Needs | Condition | Actions |
| :--- | :--- | :--- | :--- |
| `validate` | None | Always | Runs `scripts/release_notes.py --check --github-output "$GITHUB_OUTPUT"`, `unittest`, `go test -race ./...`, `tests/test_config.sh`. |
| `release` | `validate` | Always | Builds 6 Go binaries and 2 archives, writes `SHA256SUMS.txt` and `RELEASE_NOTES.md`, uploads `release-dist-${TAG}`, publishes GitHub Release. |

| `validate` Output | Source | Example |
| :--- | :--- | :--- |
| `tag` | Normalized `v`-prefixed tag | `v2.6.4` |
| `version` | Semantic version without `v` | `2.6.4` |
| `prerelease` | `true` if `-` exists in version | `false` |

### Packaged Release Assets

- Six static Go binaries (`CGO_ENABLED=0`, `-trimpath`,
  `-ldflags="-s -w -X main.version=${VERSION}"`): `mdb-<TAG>-linux-amd64`,
  `mdb-<TAG>-linux-arm64`, `mdb-<TAG>-darwin-amd64`, `mdb-<TAG>-darwin-arm64`,
  `mdb-<TAG>-windows-amd64.exe`, `mdb-<TAG>-windows-arm64.exe`.
- Two archives (`multi-db-docker-env-<TAG>.tar.gz`, `.zip`) that package
  `docker-compose*.yml`, `Dockerfile`, `Makefile`, `VERSION`, `Changelog`,
  `README.md`, `LICENSE`, `conf`, `scripts`, `pkg`, `cmd`, `go.mod`, `go.sum`,
  and `.env.example`.
- Checksums in `dist/SHA256SUMS.txt` and notes in `RELEASE_NOTES.md`.
- `actions/upload-artifact@v4` uploads `release-dist-${TAG}`.
- `softprops/action-gh-release@v2` publishes the GitHub Release on `v*` tag
  push or `publish == true`.

Successful completion on a `v*` tag triggers
`.github/workflows/docker_publish.yml` and `.github/workflows/docs-publish.yml`
through `workflow_run`.

## Docker Hub Publish Workflow (`.github/workflows/docker_publish.yml`)

### Triggers, Inputs, and Runtime Settings

| Item | Value | Details |
| :--- | :--- | :--- |
| Workflow | `Docker Publish` | File `.github/workflows/docker_publish.yml`, job `build-and-push` (`ubuntu-latest`, `timeout-minutes: 45`). |
| Image / Base | `jmrenouard/multi-db-docker-env` | Root `Dockerfile` (`FROM mariadb:11.8` with SSH, Supervisor, `sysbench`, Percona Toolkit). |
| Platforms | `linux/amd64,linux/arm64` | Multi-arch build with QEMU and Docker Buildx. |
| Permissions | `contents: read` | Read-only repository access. |
| Concurrency | `docker-publish-${{ github.event.workflow_run.head_branch \|\| github.ref_name }}` | `cancel-in-progress: false`. |
| `release` | `types: [published]` | Runs when a GitHub Release publishes. |
| `workflow_run` | `["Release & Distribution"]` (`completed`) | Requires `conclusion == 'success'` and `startsWith(head_branch, 'v')`, checks out `head_sha`. |
| `workflow_dispatch` | `tag`, `push_latest`, `dry_run` | `tag` (`""` -> `VERSION`), `push_latest` (`true`), `dry_run` (`false` = push, `true` = build only). |

### SHA-Pinned Actions

| Action | Release | Role |
| :--- | :--- | :--- |
| `actions/checkout` | `v7.0.1` | Checks out release ref or `head_sha`. |
| `docker/setup-qemu-action` | `v4.4.0` | Enables `linux/arm64` emulation. |
| `docker/setup-buildx-action` | `v4.4.1` | Configures Buildx with GHA cache. |
| `docker/login-action` | `v4.8.0` | Logs into Docker Hub with dual secret fallback. |
| `docker/build-push-action` | `v7.4.0` | Builds and pushes multi-arch image with OCI labels. |
| `peter-evans/dockerhub-description` | `v5.0.0` | Syncs short description (`<= 100` chars) and trimmed `README.md` (`continue-on-error: true`). |

### Tagging, Credentials, Cache, and Post-Push Checks

| Rule / Feature | Behavior |
| :--- | :--- |
| Stable release | Pushes `:<VERSION>`, `:v<VERSION>`, and `:latest` when non-prerelease (`-` absent) and `push_latest == true`. |
| Prerelease or `push_latest=false` | Pushes `:<VERSION>` and `:v<VERSION>` only, omitting `:latest`. |
| Manual `dry_run=true` | Builds `linux/amd64,linux/arm64` without login or push. |
| Missing secrets (`workflow_dispatch`, `dry_run=false`) | Fails fast with `::error::` and exits non-zero. |
| Missing secrets (`release` or `workflow_run`) | Logs `::warning::` and runs a dry-run build without push. |
| Build cache | Uses `cache-from: type=gha` and `cache-to: type=gha,mode=max`. |
| OCI labels | Sets `title`, `description`, `version`, `revision`, `source`, `url`, `documentation`, `licenses` (`GPL-3.0-only`), `created`. |
| Post-push checks | Runs `docker buildx imagetools inspect` on the live manifest and trims `README.md` to `<= 18,000` bytes before URL expansion (under the `25,000`-byte Docker Hub cap). |

## Dry-Run vs Publication Modes

| Invocation | Validate | Release Assets | GitHub Release | Docker Hub | Docs Deploy |
| :--- | :---: | :---: | :---: | :---: | :---: |
| `release.yml` (`publish=false`) | Yes | Yes | No | No | No |
| `release.yml` (`publish=true` on `main`) | Yes | Yes | Yes | No (manual dispatch) | No (manual dispatch) |
| `git push origin vX.Y.Z` | Yes | Yes | Yes | `workflow_run` | `workflow_run` |
| GitHub UI Release | — | — | Yes | `release` | `release` |
| `docker_publish.yml` (`dry_run=true`) | — | — | — | Build only | — |
| `docker_publish.yml` (`dry_run=false`) | — | — | — | Push + overview | — |

## Downstream Documentation Workflow (`.github/workflows/docs-publish.yml`)

`.github/workflows/docs-publish.yml` uses `contents: read`,
`timeout-minutes: 15`, and SHA-pinned actions. It runs on `main` doc pushes,
pull requests, `release: [published]`, `workflow_run` success of
`Release & Distribution` on a `v*` ref, and manual `workflow_dispatch`
(`deploy` default `true`).

1. `verify-and-build` runs `test_docs_hygiene.py`,
   `test_diataxis_documentation.py`, and `test_mkdocs_publishing.py`.
2. `scripts/build_versioned_docs.py` probes TLS readiness on
   `https://multi-db-docker-env.lightpath.fr/` and builds versioned English and
   French sites with `origin/main` on release events.
3. `deploy-ionos` uploads `mkdocs-site-dist` and `.htaccess` over SFTP
   (`wlixcc/SFTP-Deploy-Action`), then checks `/versions.json`, `/latest/`, and
   `/main/`.

## `scripts/release_notes.py` CLI Reference

| Flag | Default | Purpose |
| :--- | :--- | :--- |
| `--tag <TAG>` | `""` | Target release tag or version (defaults to `VERSION`). |
| `--root <PATH>` | Repo root | Base path with `VERSION`, `Changelog`, `cmd/mdb/main.go`. |
| `--check` | `false` | Enforces 3-way sync across `VERSION`, `cmd/mdb/main.go`, `Changelog`. |
| `--output <FILE>` | `None` | Writes formatted Markdown release notes to `<FILE>`. |
| `--github-output <FILE>` | `None` | Appends `tag`, `version`, and `prerelease` outputs. |

| Exit Code | Meaning |
| :---: | :--- |
| `0` | Tag syntax, 3-way version sync, and Changelog extraction succeeded. |
| `1` | Invalid tag, version mismatch, or missing Changelog section. |

## Repository Secrets Matrix

| Secret | Workflow | Role |
| :--- | :--- | :--- |
| `GITHUB_TOKEN` | `release.yml` | Automatic GitHub token for release asset uploads. |
| `DOCKERHUB_USERNAME` | `docker_publish.yml` | Primary Docker Hub login account. |
| `DOCKER_USER_LOGIN` | `docker_publish.yml` | Fallback Docker Hub account when primary is empty. |
| `DOCKERHUB_TOKEN` | `docker_publish.yml` | Primary Docker Hub personal access token. |
| `DOCKER_USER_PASSWORD` | `docker_publish.yml` | Fallback Docker Hub token when primary is empty. |
| `IONOS_FTP_SERVER` | `docs-publish.yml` | IONOS SFTP host for documentation deployment. |
| `IONOS_FTP_USERNAME` | `docs-publish.yml` | IONOS SFTP account name. |
| `IONOS_FTP_PASSWORD` | `docs-publish.yml` | IONOS SFTP password. |
| `IONOS_FTP_PORT` | `docs-publish.yml` | Optional SFTP port (defaults to `22`). |
| `IONOS_REMOTE_PATH` | `docs-publish.yml` | Remote target path on IONOS hosting. |

## Related Pages

- [MDB CLI and Makefile Reference](mdb-cli-and-makefile-reference.md)
- [Deploy Standalone and Clusters](../../02-how-to-guides/deployment/deploy-standalone-and-clusters.md)
- [ADR-002: Versioned MkDocs Material Site](../../04-explanation/design-decisions/adr-002-diataxis-versioned-mkdocs.md)
