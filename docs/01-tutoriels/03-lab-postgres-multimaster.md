# Tutoriel 3 : Lab PostgreSQL multimaître

Exécutez une topologie PostgreSQL 18.7/19 bidirectionnelle (`pg18-birep` ou `pg19-birep`), sa suite de tests, `make bench-pg19` et `scripts/test_pg_limits_runner.sh`.

## Prérequis

- `./mdb doctor` valide sans autre conteneur PostgreSQL actif.

## Étapes

1. Démarrez `pg18-birep` et vérifiez les nœuds.

```bash
./mdb up pg18-birep
./mdb status all
```

2. Exécutez la suite de tests puis arrêtez la pile avant le benchmark.

```bash
./mdb test pg18-birep --suite
./mdb down pg18-birep
```

Sortie attendue : la réplication bidirectionnelle réussit avant l'arrêt des nœuds.

3. Lancez le benchmark isolé puis vérifiez l'absence de conteneur résiduel.

```bash
./mdb bench pg18-birep
./mdb status all
```

Sortie attendue : `./mdb bench` gère le cycle de vie complet et affiche latence et débit.

## Prochaine étape

Lisez la fiche [réplication multimaître](../03-reference-fr/pg-multimaster-et-benchmarks.md) ou le [guide d'exploitation](../02-guides-pratiques/exploitation/sauvegarder-restaurer-et-changer-moteur.md).
