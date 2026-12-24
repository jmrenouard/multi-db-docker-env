# Guides pratiques

Utilisez ces procédures opérationnelles pour déployer, exploiter et dépanner le
laboratoire.

| Domaine | Guide | Opérations couvertes |
| :--- | :--- | :--- |
| Déploiement | [Déployer les profils autonomes et clusters](deploiement/deployer-standalone-et-clusters.md) | Préflight, MariaDB, Patroni, Galera et MySQL 9.7 (`innodb97`). |
| Déploiement | [Déployer PostgreSQL distribué et clusters NoSQL](deploiement/deployer-pg-distribue-et-nosql.md) | Réplication PG 17/18/19, `pgedge`, `bucardo`, `citus`, CockroachDB, YugabyteDB et MongoDB. |
| Exploitation | [Administrer les clusters avec la console Web](exploitation/administrer-clusters-avec-webui.md) | `./mdb ui`, Admin GR, 36 solutions, sauvegardes, accès clients et proxys. |
| Exploitation | [Sauvegarder, restaurer et changer de moteur](exploitation/sauvegarder-restaurer-et-changer-moteur.md) | Sauvegarde logique, restauration et purge contrôlée des volumes. |
| Incidents HA | [Remédier à une bascule ou perte de quorum](gestion-incidents/remedier-bascule-et-quorum.md) | Diagnostic Patroni, test de bascule et réamorçage Galera. |
| Sécurité | [Configurer TLS, PKI et limites TDE](securite/configurer-tls-pki-et-limites-tde.md) | Génération PKI, contrôle SSL, renouvellement et limites TDE. |
