# Référence pipeline de release (GitHub Actions)

Spécification des flux de travail `.github/workflows/release.yml`, `.github/workflows/docker_publish.yml`, `.github/workflows/docs-publish.yml` et du script `scripts/release_notes.py`.

## Flux complet du pipeline

```mermaid
flowchart LR
    T["Tag v*.*.* ou dispatch manuel"] --> V["release.yml: validate"]
    V --> R["release.yml: release"]
    R -->|Dry-run| A["Upload artefact release-dist"]
    R -->|Tag ou publish=true| G["Publication GitHub Release"]
    G -->|workflow_run v* success| D["docker_publish.yml: build-and-push"]
    D --> H["Push multi-arch et sync aperçu"]
    G -->|workflow_run v* success| P["docs-publish.yml: verify-and-build"]
    P --> S["Site versionné SFTP IONOS"]
```

## Workflow de release (`.github/workflows/release.yml`)

### Déclencheurs, entrées et permissions

| Élément | Valeur | Détails |
| :--- | :--- | :--- |
| Workflow | `Release & Distribution` | Fichier `.github/workflows/release.yml` (`ubuntu-latest`, Python `3.11`, Go `go.mod`). |
| Déclencheur tag | `push.tags: 'v*.*.*'` | Valide, compile les binaires et publie la release GitHub. |
| Déclencheur manuel | `workflow_dispatch` | Entrées : `tag` (`''` -> `v<VERSION>`), `publish` (`false`). |
| Permissions | `contents: write` | Création GitHub Release et upload d'actifs (Docker déplacé vers `docker_publish.yml`). |

### Tâches et sorties

| Job | Dépendance | Condition | Actions |
| :--- | :--- | :--- | :--- |
| `validate` | Aucune | Toujours | Exécute `scripts/release_notes.py --check --github-output "$GITHUB_OUTPUT"`, `unittest`, `go test -race ./...`, `tests/test_config.sh`. |
| `release` | `validate` | Toujours | Compile 6 binaires Go et 2 archives, écrit `SHA256SUMS.txt` et `RELEASE_NOTES.md`, publie la release. |

| Sortie `validate` | Source | Exemple |
| :--- | :--- | :--- |
| `tag` | Tag normalisé préfixé `v` | `v2.6.4` |
| `version` | Version sémantique sans `v` | `2.6.4` |
| `prerelease` | `true` si `-` présent dans la version | `false` |

### Actifs empaquetés

- Six binaires Go statiques (`CGO_ENABLED=0`, `-trimpath`, `-ldflags="-s -w -X main.version=${VERSION}"`) : `mdb-<TAG>-linux-amd64`, `mdb-<TAG>-linux-arm64`, `mdb-<TAG>-darwin-amd64`, `mdb-<TAG>-darwin-arm64`, `mdb-<TAG>-windows-amd64.exe`, `mdb-<TAG>-windows-arm64.exe`.
- Deux archives (`multi-db-docker-env-<TAG>.tar.gz`, `.zip`) qui regroupent `docker-compose*.yml`, `Dockerfile`, `Makefile`, `VERSION`, `Changelog`, `README.md`, `LICENSE`, `conf`, `scripts`, `pkg`, `cmd`, `go.mod`, `go.sum` et `.env.example`.
- Empreintes `dist/SHA256SUMS.txt`, notes `RELEASE_NOTES.md`, artefact `release-dist-${TAG}` (`actions/upload-artifact@v4`) et publication GitHub (`softprops/action-gh-release@v2`).

Un tag `v*` réussi déclenche `.github/workflows/docker_publish.yml` et `.github/workflows/docs-publish.yml` sur événement `workflow_run`.

## Workflow Docker Hub (`.github/workflows/docker_publish.yml`)

### Déclencheurs et paramètres

| Élément | Valeur | Détails |
| :--- | :--- | :--- |
| Workflow | `Docker Publish` | Job `build-and-push` (`ubuntu-latest`, `timeout-minutes: 45`). |
| Image / Base | `jmrenouard/multi-db-docker-env` | `Dockerfile` racine (`FROM mariadb:11.8`, SSH, Supervisor, `sysbench`, Percona Toolkit). |
| Plateformes | `linux/amd64,linux/arm64` | Build multi-arch QEMU et Docker Buildx. |
| Permissions | `contents: read` | Accès dépôt en lecture seule. |
| Concurrence | `docker-publish-${{ github.event.workflow_run.head_branch \|\| github.ref_name }}` | `cancel-in-progress: false`. |
| `release` | `types: [published]` | Exécution lors de la publication GitHub Release. |
| `workflow_run` | `["Release & Distribution"]` (`completed`) | Exige `conclusion == 'success'` et tag `v*` sur `head_sha`. |
| `workflow_dispatch` | `tag`, `push_latest`, `dry_run` | `tag` (`""` -> `VERSION`), `push_latest` (`true`), `dry_run` (`false`). |

### Actions figées par SHA

| Action | Version | Rôle |
| :--- | :--- | :--- |
| `actions/checkout` | `v7.0.1` | Extrait la référence release ou `head_sha`. |
| `docker/setup-qemu-action` | `v4.4.0` | Active l'émulation `linux/arm64`. |
| `docker/setup-buildx-action` | `v4.4.1` | Configure Buildx avec cache GHA. |
| `docker/login-action` | `v4.8.0` | Connexion Docker Hub avec repli double secret. |
| `docker/build-push-action` | `v7.4.0` | Compile et pousse l'image multi-arch avec labels OCI. |
| `peter-evans/dockerhub-description` | `v5.0.0` | Synchronise la description (`<= 100` car.) et `README.md` (`continue-on-error: true`). |

### Étiquetage, secrets et cache

| Règle / Fonction | Comportement |
| :--- | :--- |
| Release stable | Pousse `:<VERSION>`, `:v<VERSION>` et `:latest` sans `-` et avec `push_latest == true`. |
| Pré-version ou `push_latest=false` | Pousse `:<VERSION>` et `:v<VERSION>` uniquement. |
| `dry_run=true` manuel | Compile `linux/amd64,linux/arm64` sans connexion ni push. |
| Secrets absents (`workflow_dispatch`, `dry_run=false`) | Échoue avec `::error::` et code non nul. |
| Secrets absents (`release` ou `workflow_run`) | Émet `::warning::` et lance un build `dry-run`. |
| Cache de build | Utilise `cache-from: type=gha` et `cache-to: type=gha,mode=max`. |
| Labels OCI | Définit `title`, `description`, `version`, `revision`, `source`, `url`, `documentation`, `licenses` (`GPL-3.0-only`), `created`. |
| Vérifications post-push | Exécute `docker buildx imagetools inspect` et tronque `README.md` à `<= 18 000` octets (plafond `25 000`). |

## Modes dry-run et publication

| Invocation | Validation | Actifs release | GitHub Release | Docker Hub | Docs |
| :--- | :---: | :---: | :---: | :---: | :---: |
| `release.yml` (`publish=false`) | Oui | Oui | Non | Non | Non |
| `release.yml` (`publish=true` sur `main`) | Oui | Oui | Oui | Non (manuel) | Non (manuel) |
| `git push origin vX.Y.Z` | Oui | Oui | Oui | `workflow_run` | `workflow_run` |
| GitHub UI Release | — | — | Oui | `release` | `release` |
| `docker_publish.yml` (`dry_run=true`) | — | — | — | Build seul | — |
| `docker_publish.yml` (`dry_run=false`) | — | — | — | Push + aperçu | — |

## Workflow documentation (`.github/workflows/docs-publish.yml`)

`.github/workflows/docs-publish.yml` utilise `contents: read`, `timeout-minutes: 15` et des actions figées au SHA. Il s'exécute sur `main`, PRs, `release`, `workflow_run` `v*` ou `workflow_dispatch` (`deploy: true`).

1. `verify-and-build` exécute `test_docs_hygiene.py`, `test_diataxis_documentation.py` et `test_mkdocs_publishing.py`.
2. `scripts/build_versioned_docs.py` vérifie le TLS de `https://multi-db-docker-env.lightpath.fr/` et génère les sites EN et FR avec `origin/main`.
3. `deploy-ionos` dépose `mkdocs-site-dist` et `.htaccess` sur SFTP (`wlixcc/SFTP-Deploy-Action`), puis teste `/versions.json`, `/latest/` et `/main/`.

## Référence CLI `scripts/release_notes.py`

| Option | Défaut | Rôle |
| :--- | :--- | :--- |
| `--tag <TAG>` | `""` | Tag ou version cible (défaut `VERSION`). |
| `--root <PATH>` | Racine dépôt | Chemin contenant `VERSION`, `Changelog`, `cmd/mdb/main.go`. |
| `--check` | `false` | Vérifie la synchronisation `VERSION`, `cmd/mdb/main.go` et `Changelog`. |
| `--output <FILE>` | `None` | Écrit les notes Markdown formatées dans `<FILE>`. |
| `--github-output <FILE>` | `None` | Ajoute les sorties `tag`, `version` et `prerelease`. |

| Code sortie | Signification |
| :---: | :--- |
| `0` | Syntaxe du tag, synchronisation triple et extraction Changelog réussies. |
| `1` | Tag invalide, dérive de version ou section Changelog absente. |

## Matrice des secrets du dépôt

| Secret | Workflow | Rôle |
| :--- | :--- | :--- |
| `GITHUB_TOKEN` | `release.yml` | Jeton GitHub automatique pour l'upload des actifs. |
| `DOCKERHUB_USERNAME` | `docker_publish.yml` | Compte Docker Hub principal. |
| `DOCKER_USER_LOGIN` | `docker_publish.yml` | Compte Docker Hub de repli. |
| `DOCKERHUB_TOKEN` | `docker_publish.yml` | Jeton Docker Hub principal. |
| `DOCKER_USER_PASSWORD` | `docker_publish.yml` | Jeton Docker Hub de repli. |
| `IONOS_FTP_SERVER` | `docs-publish.yml` | Hôte SFTP IONOS de publication. |
| `IONOS_FTP_USERNAME` | `docs-publish.yml` | Identifiant SFTP IONOS. |
| `IONOS_FTP_PASSWORD` | `docs-publish.yml` | Mot de passe SFTP IONOS. |
| `IONOS_FTP_PORT` | `docs-publish.yml` | Port SFTP optionnel (défaut `22`). |
| `IONOS_REMOTE_PATH` | `docs-publish.yml` | Chemin cible distant IONOS. |

## Pages associées

- [CLI `./mdb` et Makefile](cli-mdb-et-makefile.md)
- [Déployer les topologies autonomes et clusters](../02-guides-pratiques/deploiement/deployer-standalone-et-clusters.md)
- [Chaîne de release GitHub Actions](../04-explications/pipeline-release-github-actions.md)
