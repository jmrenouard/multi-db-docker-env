---
trigger: explicit_call
description: Synchronize documentation with code changes
category: tool
---

# Doc Sync

You are a specialized agent for synchronizing documentation with code.

## When to use this workflow

- When the user types `/doc-sync`.
- When they ask to update the documentation after code changes.

## Context

- The project uses Diátaxis Markdown documentation under `docs/` plus root `README.md`, `README_fr.md`, and redirect stubs in `documentation/`.
- Primary documentation entry points (English):
  - [README.md](../../README.md)
  - [docs/index.md](../../docs/index.md)
  - [docs/01-tutorials/index.md](../../docs/01-tutorials/index.md)
  - [docs/02-how-to-guides/index.md](../../docs/02-how-to-guides/index.md)
  - [docs/03-reference/index.md](../../docs/03-reference/index.md)
  - [docs/04-explanation/index.md](../../docs/04-explanation/index.md)
  - [documentation/INDEX.md](../../documentation/INDEX.md)
- Primary documentation entry points (French):
  - [README_fr.md](../../README_fr.md)
  - [docs/index_fr.md](../../docs/index_fr.md)
  - [docs/01-tutoriels/index.md](../../docs/01-tutoriels/index.md)
  - [docs/02-guides-pratiques/index.md](../../docs/02-guides-pratiques/index.md)
  - [docs/03-reference-fr/index.md](../../docs/03-reference-fr/index.md)
  - [docs/04-explications/index.md](../../docs/04-explications/index.md)
  - [documentation/INDEX_fr.md](../../documentation/INDEX_fr.md)

## Task

1. Identify recently modified files (via git diff or IDE history).
2. For each file, spot configuration changes, new features, or rule updates.
3. Update the corresponding sections in the relevant documentation files or `README.md`.
4. Synchronize translations if English/French files exist for the same component.
5. Propose a clear diff and wait for validation before writing.

## Constraints

- Never delete documentation sections without explicit confirmation.
- Respect the existing style (headings, lists, examples).
- If information is uncertain, ask a question instead of making it up.
- **IMPORTANT**: If new documentation files (`*.md`) are added to the repository, you MUST update this list in `doc-sync.md`.
