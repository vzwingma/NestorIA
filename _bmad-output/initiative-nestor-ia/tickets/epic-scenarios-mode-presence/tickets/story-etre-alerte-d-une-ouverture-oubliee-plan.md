---
title: "Être alerté d'une ouverture oubliée"
type: feature
ticket: '3'
created: '2026-12-25'
status: done
baseline_revision: '5acc19dacc73f246edcd4ff44a88016f6e481842'
route: full
route_source: auto
risk: medium
review: self
---

# Plan de build, story 3.3

Conception validée par VinZ & Caro (PR 131 fusionnée) : [fiche](story-etre-alerte-d-une-ouverture-oubliee.md), arch-epic E03, section « Story 3 » (AD-40 à AD-46). Leur « lance le dev » vaut approbation du plan : aucune question ouverte.

## Approche

- `supervision.yaml` : section obligatoire `ouvertures`, contrôlée au démarrage.
- `alertes` : type `ouverture_oubliee`, champs `depuis` et `rappels`, faits `ouverte`, `rappel`, `resolue`, `rappels_arretes` (`Abonner`, pour E06 story 5).
- `ouvertures` (nouveau) : relit les capteurs chaque seconde ; n'importe que `modele` et `alertes`.
- `api` : `PUT /api/v1/alertes/{id}/rappels`, rôle `admin`, journalisé, ouvert à distance.

## Toujours, jamais

- Aucun équipement n'est commandé ; `scenarios.yaml`, la supervision des capteurs et les autres alertes ne changent pas.

## Notes d'implémentation

- Durées mesurées par `Ecoule` (monotone) ; les dates publiées viennent de `Horloge`.
- Une alerte résolue perd `prochainLe`.
- Une alerte ouverte au retour d'un capteur muet depuis longtemps est suivie, une seconde plus tard, du rappel déjà échu (un seul, AD-44).

## Journal des changements de plan

- 2026-12-25 : aucun.

## Relecture

Faite par l'agent sur le diff, sans relecteur séparé. Corrigé : `prochainLe` restait sur une alerte résolue ; motifs `alerte_resolue` et `sans_rappel` absents de l'OpenAPI.

## Vérification de conception

- Archify `architecture-hub` : module `ouvertures` et liens vers `alertes` et `modele` ajoutés, comme validé. Contrôle d'écart : 0 erreur ; les arêtes non déclarées (12) et les modules non cartographiés (6) sont ceux de la révision de base, aucun nouveau.
- Archify `erd-modele` : `depuis`, `rappels` et `ouvertures`.
- Graphify reconstruit ; `vuesAlertes` sert `/alertes`, `/maison` et la nouvelle route. La carte Zigbee ne prend pas ce type pour une anomalie (liste fermée).

## Vérification

- `go test ./...` du hub et de `composants/cloud` ; `-race` sur `alertes`, `ouvertures`, `integration` ; `config verifier` sur les deux dossiers ; `npm test` de l'application.
- Pile Docker sans internet (Bruno, Playwright) : par la CI.
- Recette sur le Pi validée par VinZ & Caro le 2026-12-27 : alertes reçues sur le téléphone, « tout fonctionne ». Wiki publié.
