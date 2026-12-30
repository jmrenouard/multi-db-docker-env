# ADR-002: Structured Portal and Versioned MkDocs Material Publishing

| Attribute | Value |
|---|---|
| **Status** | Accepted (Superseded in `main` by Documentation Consolidation) |
| **Deciders** | Multi-DB Engineering, LightPath Docs |

## Context

The repository previously held 24 EN/FR flat files under `documentation/` plus root `README.md`, `README_fr.md`, and `Changelog`.
Consolidating them directly into the four documentation quadrants (`docs/01-*`..`docs/04-*` EN and FR) removes split-brain duplication while keeping immutable `v2.3.0+` tag builds working.

## Options and Trade-Offs

| Option | Legacy Paths Intact | Versioned Tags | Verdict |
|---|---|---|---|
| Structured `docs/` + `mkdocs_hooks.py` + `build_versioned_docs.py` | Redirects (`documentation/INDEX*.md`) + tag fallback | Yes (`main` + `v2.3.0+`) | **Selected** |
| Move `documentation/*.md` into `docs/` | No (breaks links/tests) | Yes | Rejected |
| Static GitHub Wiki | Yes | No | Rejected |

## Decision

Organize `docs/` into EN and FR documentation quadrants (`01-tutorials`..`04-explanation`, `01-tutoriels`..`04-explications`) and replace legacy `documentation/INDEX*.md` with redirect stubs.
`scripts/mkdocs_hooks.py` injects `README*.md` and `Changelog` on `main` (restricting `documentation/*.md` injection to historical tags lacking `03-reference-fr/`), while `scripts/build_versioned_docs.py` builds immutable `v2.3.0+` overlays alongside `latest` (`main`) for IONOS SFTP hosting at `https://multi-db-docker-env.lightpath.fr/`.

## Consequences

- **Positive**: Strict genre separation, ASD-STE100 checks on `02-how-to-guides/`, and versioned static hosting.
- **Negative**: Links must resolve on disk (`test_docs_hygiene.py`) and through MkDocs hook rewrites.

## Related Reference and Procedures

- CLI reference: [MDB CLI and Makefile Reference](../../03-reference/cli-and-scripts/mdb-cli-and-makefile-reference.md)
- Deployment guide: [Deploy Standalone and Clusters](../../02-how-to-guides/deployment/deploy-standalone-and-clusters.md)
