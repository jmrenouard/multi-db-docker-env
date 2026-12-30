# Explanation

Architecture decisions, trade-offs, and system internals.

| Area | Document | Scope |
|---|---|---|
| Architecture | [Global Topology and Routing](architecture-overview/global-topology-and-routing.md) | Traefik vs HAProxy TCP routing. |
| Architecture | [Eight Infrastructure Families](architecture-overview/eight-infrastructure-families.md) | 8 families, 36 active + 5 EOL topologies. |
| Decisions | [ADR-001: Unified `./mdb` CLI](design-decisions/adr-001-unified-mdb-cli.md) | Go CLI and isolated stacks. |
| Decisions | [ADR-002: Structured Portal and Versioned MkDocs](design-decisions/adr-002-diataxis-versioned-mkdocs.md) | Quadrants, virtual docs, IONOS SFTP. |
| Decisions | [ADR-003: Go Web UI and L7 GR Health Checks](design-decisions/adr-003-go-webui-and-gr-healthchecks.md) | Embedded UI, WSL2 bridge, `:9200` probes. |
| Deep Dives | [Quorum, Replication, and TLS](deep-dives/quorum-replication-and-tls.md) | `RPO=0` trade-offs and TDE/KMS limits. |

See also: [Global Topology](architecture-overview/global-topology-and-routing.md), [TDE Reference](../03-reference/configuration/tde-and-encryption-reference.md).
