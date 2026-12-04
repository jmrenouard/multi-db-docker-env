# Pipeline de release et publication Docker Hub (GitHub Actions)

Cette note explique l'architecture complète de livraison automatisée du dépôt.
Elle couvre `.github/workflows/release.yml`,
`.github/workflows/docker_publish.yml`, `.github/workflows/docs-publish.yml` et
`scripts/release_notes.py`.

## Flux global de livraison

```mermaid
flowchart LR
    T["Tag v*.*.* ou déclenchement manuel"] --> V["release.yml : validate"]
    V --> R["release.yml : release"]
    R -->|Dry-run| A["Artefact release-dist"]
    R -->|Tag ou publish=true| G["Publication GitHub Release"]
    G -->|workflow_run v* succès| D["docker_publish.yml : build-and-push"]
    D --> H["Push multi-arch et fiche Docker Hub"]
    G -->|workflow_run v* succès| P["docs-publish.yml : verify-and-build"]
    P --> S["Déploiement SFTP IONOS versionné"]
```

## Workflow de release (`.github/workflows/release.yml`)

### Déclencheurs, entrées et permissions

| Élément | Valeur | Détails |
| :--- | :--- | :--- |
| Workflow | `Release & Distribution` | Fichier `.github/workflows/release.yml` (`ubuntu-latest`, Python `3.11`, Go depuis `go.mod`). |
| Tag Git | `push.tags: 'v*.*.*'` | Valide la version, compile les actifs et publie la GitHub Release. |
| Manuel | `workflow_dispatch` | Entrées : `tag` (`string`, défaut `''` -> `v<VERSION>`) et `publish` (`boolean`, défaut `false`). |
| Permissions | `contents: write` | Création de release et envoi d'actifs uniquement (le push Docker migre vers `docker_publish.yml`). |

### Jobs et sorties

| Job | Dépendance | Condition | Actions |
| :--- | :--- | :--- | :--- |
| `validate` | Aucune | Toujours | Exécute `scripts/release_notes.py --check --github-output "$GITHUB_OUTPUT"`, `unittest`, `go test -race ./...` et `tests/test_config.sh`. |
| `release` | `validate` | Toujours | Compile 6 binaires Go et 2 archives, écrit `SHA256SUMS.txt` et `RELEASE_NOTES.md`, envoie `release-dist-${TAG}`, publie la release. |

| Sortie `validate` | Origine | Exemple |
| :--- | :--- | :--- |
| `tag` | Tag normalisé avec préfixe `v` | `v2.6.4` |
| `version` | Version sémantique sans `v` | `2.6.4` |
| `prerelease` | `true` si la version inclut `-` | `false` |

### Actifs produits

- Six binaires Go statiques (`CGO_ENABLED=0`, `-trimpath`,
  `-ldflags="-s -w -X main.version=${VERSION}"`) : `mdb-<TAG>-linux-amd64`,
  `mdb-<TAG>-linux-arm64`, `mdb-<TAG>-darwin-amd64`, `mdb-<TAG>-darwin-arm64`,
  `mdb-<TAG>-windows-amd64.exe` et `mdb-<TAG>-windows-arm64.exe`.
- Deux archives (`multi-db-docker-env-<TAG>.tar.gz` et `.zip`) qui regroupent
  `docker-compose*.yml`, `Dockerfile`, `Makefile`, `VERSION`, `Changelog`,
  `README.md`, `LICENSE`, `conf`, `scripts`, `pkg`, `cmd`, `go.mod`, `go.sum`
  et `.env.example`.
- Empreintes dans `dist/SHA256SUMS.txt` et notes dans `RELEASE_NOTES.md`.
- `actions/upload-artifact@v4` dépose l'artefact `release-dist-${TAG}`.
- `softprops/action-gh-release@v2` crée la GitHub Release sur tag `v*` ou si
  `publish == true`.

Le succès de `Release & Distribution` sur un tag `v*` lance ensuite
`.github/workflows/docker_publish.yml` et `.github/workflows/docs-publish.yml`
avec `workflow_run`.

## Publication Docker Hub (`.github/workflows/docker_publish.yml`)

### Déclencheurs, entrées et contexte d'exécution

| Élément | Valeur | Détails |
| :--- | :--- | :--- |
| Workflow | `Docker Publish` | Fichier `.github/workflows/docker_publish.yml`, job `build-and-push` (`ubuntu-latest`, `timeout-minutes: 45`). |
| Image / Base | `jmrenouard/multi-db-docker-env` | `Dockerfile` racine (`FROM mariadb:11.8`, SSH, Supervisor, `sysbench`, Percona Toolkit). |
| Plateformes | `linux/amd64,linux/arm64` | Construction multi-architecture avec QEMU et Docker Buildx. |
| Permissions | `contents: read` | Accès en lecture seule sur le dépôt. |
| Concurrence | `docker-publish-${{ github.event.workflow_run.head_branch \|\| github.ref_name }}` | `cancel-in-progress: false` protège chaque publication active. |
| `release` | `types: [published]` | Démarre lors de la publication d'une GitHub Release. |
| `workflow_run` | `["Release & Distribution"]` (`completed`) | Exige `conclusion == 'success'` et `startsWith(head_branch, 'v')`, récupère `head_sha`. |
| `workflow_dispatch` | `tag`, `push_latest`, `dry_run` | `tag` (`""` -> `VERSION`), `push_latest` (`true`), `dry_run` (`false` = push, `true` = build seul). |

### Actions épinglées par empreinte SHA

| Action | Version | Rôle |
| :--- | :--- | :--- |
| `actions/checkout` | `v7.0.1` | Récupère la référence de release ou `head_sha`. |
| `docker/setup-qemu-action` | `v4.4.0` | Active l'émulation `linux/arm64` sur le runner. |
| `docker/setup-buildx-action` | `v4.4.1` | Prépare Buildx avec cache GitHub Actions. |
| `docker/login-action` | `v4.8.0` | Authentifie Docker Hub avec double jeu de secrets. |
| `docker/build-push-action` | `v7.4.0` | Construit et pousse l'image multi-arch avec labels OCI. |
| `peter-evans/dockerhub-description` | `v5.0.0` | Synchronise la description courte (`<= 100` caractères) et `README.md` tronqué (`continue-on-error: true`). |

### Règles de tags, secrets, cache et contrôles post-push

| Règle / Fonction | Comportement |
| :--- | :--- |
| Release stable | Pousse `:<VERSION>`, `:v<VERSION>` et `:latest` hors préversion (`-` absent) si `push_latest == true`. |
| Préversion ou `push_latest=false` | Pousse `:<VERSION>` et `:v<VERSION>` uniquement, sans `:latest`. |
| Manuel `dry_run=true` | Construit `linux/amd64,linux/arm64` sans connexion ni push Docker Hub. |
| Secrets absents (`workflow_dispatch`, `dry_run=false`) | Échoue immédiatement avec `::error::` et code retour non nul. |
| Secrets absents (`release` ou `workflow_run`) | Émet `::warning::` et exécute une construction dry-run sans push. |
| Cache Buildx | Utilise `cache-from: type=gha` et `cache-to: type=gha,mode=max`. |
| Labels OCI | Définit `title`, `description`, `version`, `revision`, `source`, `url`, `documentation`, `licenses` (`GPL-3.0-only`), `created`. |
| Contrôles post-push | Exécute `docker buildx imagetools inspect` sur le manifeste et coupe `README.md` à `<= 18 000` octets avant expansion d'URL (sous la limite de `25 000` octets). |

## Modes dry-run et publication

| Déclenchement | Validation | Actifs release | GitHub Release | Docker Hub | Docs IONOS |
| :--- | :---: | :---: | :---: | :---: | :---: |
| `release.yml` (`publish=false`) | Oui | Oui | Non | Non | Non |
| `release.yml` (`publish=true` sur `main`) | Oui | Oui | Oui | Non (manuel) | Non (manuel) |
| `git push origin vX.Y.Z` | Oui | Oui | Oui | `workflow_run` | `workflow_run` |
| Release UI GitHub | — | — | Oui | `release` | `release` |
| `docker_publish.yml` (`dry_run=true`) | — | — | — | Build seul | — |
| `docker_publish.yml` (`dry_run=false`) | — | — | — | Push + fiche | — |

## Publication documentaire aval (`.github/workflows/docs-publish.yml`)

`.github/workflows/docs-publish.yml` applique `contents: read`,
`timeout-minutes: 15` et des actions épinglées par empreinte SHA. Ce workflow
tourne sur les pushs documentaires de `main`, les pull requests et
`workflow_dispatch` (`deploy` à `true`). Il démarre aussi sur
`release: [published]` et sur succès `workflow_run` de `Release & Distribution`
sur `v*`.

1. `verify-and-build` exécute `test_docs_hygiene.py`,
   `test_diataxis_documentation.py` et `test_mkdocs_publishing.py`.
2. `scripts/build_versioned_docs.py` sonde le certificat TLS sur
   `https://multi-db-docker-env.lightpath.fr/` et génère les sites anglais et
   français versionnés depuis `origin/main` lors des releases.
3. `deploy-ionos` transfère `mkdocs-site-dist` et `.htaccess` en SFTP avec
   `wlixcc/SFTP-Deploy-Action`, puis vérifie `/versions.json`, `/latest/` et
   `/main/`.

## Utilitaire `scripts/release_notes.py`

| Option | Défaut | Rôle |
| :--- | :--- | :--- |
| `--tag <TAG>` | `""` | Tag ou version cible (repli sur `VERSION`). |
| `--root <PATH>` | Racine dépôt | Répertoire de `VERSION`, `Changelog` et `cmd/mdb/main.go`. |
| `--check` | `false` | Vérifie la cohérence triple `VERSION`, `cmd/mdb/main.go`, `Changelog`. |
| `--output <FILE>` | `None` | Écrit les notes de version Markdown dans `<FILE>`. |
| `--github-output <FILE>` | `None` | Ajoute les sorties `tag`, `version` et `prerelease`. |

| Code retour | Signification |
| :---: | :--- |
| `0` | Syntaxe du tag, cohérence triple et extraction `Changelog` valides. |
| `1` | Tag invalide, écart de version ou section `Changelog` absente. |

## Matrice des secrets du dépôt

| Secret | Workflow | Rôle |
| :--- | :--- | :--- |
| `GITHUB_TOKEN` | `release.yml` | Jeton automatique pour publier la GitHub Release et ses actifs. |
| `DOCKERHUB_USERNAME` | `docker_publish.yml` | Compte principal Docker Hub. |
| `DOCKER_USER_LOGIN` | `docker_publish.yml` | Compte Docker Hub de repli si le principal manque. |
| `DOCKERHUB_TOKEN` | `docker_publish.yml` | Jeton principal d'accès Docker Hub. |
| `DOCKER_USER_PASSWORD` | `docker_publish.yml` | Jeton Docker Hub de repli si le principal manque. |
| `IONOS_FTP_SERVER` | `docs-publish.yml` | Hôte SFTP IONOS pour le site documentaire. |
| `IONOS_FTP_USERNAME` | `docs-publish.yml` | Nom d'utilisateur SFTP IONOS. |
| `IONOS_FTP_PASSWORD` | `docs-publish.yml` | Mot de passe SFTP IONOS. |
| `IONOS_FTP_PORT` | `docs-publish.yml` | Port SFTP optionnel (`22` par défaut). |
| `IONOS_REMOTE_PATH` | `docs-publish.yml` | Chemin distant sur l'hébergement IONOS. |

## Liens associés

- [Déployer les profils autonomes et clusters](../02-guides-pratiques/deploiement/deployer-standalone-et-clusters.md)
- [Architecture de la console Web et des sondes Group Replication](architecture-webui-et-healthchecks-gr.md)
- [Suites de tests et rapports](../03-reference-fr/suites-de-tests.md)
