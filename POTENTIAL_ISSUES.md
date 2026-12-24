# System Audit, Warnings & Technical Debt Tracker

> **Consolidated Single Source of Truth**:
> All audit findings (including the Ponytail Quality Audit & Sourcery AI reviews), root cause analyses (`RCA`), technical dead-ends (`IMP`), current approximations (`APP`), and roadmap ideas (`IDEA`) have been unified into [`docs/RCA_REGISTER.md`](docs/RCA_REGISTER.md), and phase milestones into [`ROADMAP.md`](ROADMAP.md) / [`docs/ACTION_LOGBOOK.md`](docs/ACTION_LOGBOOK.md).
>
> - **Errors & Root Cause Analyses**: [`docs/RCA_REGISTER.md#1-errors--bugs-encountered-root-cause-analysis--rca`](docs/RCA_REGISTER.md)
> - **Technical Dead-Ends (`IMP`)**: [`docs/RCA_REGISTER.md#2-technical-dead-ends--abandoned-leads-imp`](docs/RCA_REGISTER.md)
> - **Known Approximations (`APP`)**: [`docs/RCA_REGISTER.md#3-current-approximations--simplifying-assumptions-app`](docs/RCA_REGISTER.md)
> - **Future Roadmap Ideas (`IDEA`)**: [`docs/RCA_REGISTER.md#4-unimplemented-ideas--future-roadmap-idea`](docs/RCA_REGISTER.md)
>
> - **`v2.8.0` Baseline**: `36` active, `24` TLS dirs, `32` E2E images, PG 19, upgraded stacks (`Spock 5.0.15`, `Citus 15.0`, `CRDB v26.4`, `YB 2026.1.3.3`, `YT 1.21.23`, `Patroni` PG 19, `PgPool 4.7.4`), and `Bucardo 5.6.0` on PG 18 (`RCA-181`: PG 19 `escape_string_warning` incompatibility).
>
> This file is intentionally kept as a drift-free pointer for external links and `tests/test_project_governance_rules.py`.
