---
title: 'Piloter les volets et le chauffage selon la phase, le mode et la présence'
type: 'feature'
ticket: 4
created: '2026-12-23'
status: done
route: 'full'
route_source: 'auto'
baseline_revision: '269b1a46d49510d1f45c9bc695143a8f7afbf43b'
review_loop_iteration: 0
review: 'quick'
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md
  - docs/architecture/adr/0011-scenarios-declares-dans-la-configuration.md
---

<frozen-after-approval reason="intention validée par VinZ & Caro : fusion de la PR 105 et demande de build du 23/12/2026">

## Intent

**Problem:** Les volets et la consigne du chauffage dépendent encore des scènes de Domoticz.

**Approach:** Étendre le moteur de scénarios (AD-19 à AD-24) : volets et thermostat, variantes par mode, Été et présence, bornes par volet, rejeu au changement, valeur retenue publiée. Cinq scénarios de plus dans `config/scenarios.yaml`.

## Boundaries & Constraints

**Always:** les six scénarios d'éclairage gardent leur comportement ; aucune route, variable ni conteneur de plus ; parité dzVents citée dans les tests.

**Never:** rattrapage d'une phase manquée, nouvelle tentative, chauffe-eau, écran, notification.

</frozen-after-approval>

## Code Map

- `internal/modele/scenario.go` -- `Contexte`, `Variante`, `Action.Retenue`, `rejeu`, bornes, `valeurRetenue`.
- `internal/config/scenarios.go` -- lecture et refus au démarrage.
- `internal/scenarios/scenarios.go` -- contexte, rejeu, bornes, chauffage arrêté, valeur retenue.
- `internal/phases/moteur.go` -- `Reglages()`, passé au moteur par `cmd/`.
- `config/scenarios.yaml`, `tests/config/scenarios.yaml`.

## Tasks & Acceptance

- [x] Vocabulaire étendu et refus au démarrage (tests négatifs).
- [x] Moteur : variantes, bornes, rejeu, thermostat arrêté, valeur retenue.
- [x] Cinq scénarios ; tests de parité `Scene_0` à `Scene_4`, `Device_Presence_Domicile`, `Device_Mode_Domicile`.
- [x] Intégration, Bruno, Playwright, OpenAPI, docs, ERD, Graphify.
- [x] Correctifs Domoticz et wiki préparés (hors dépôt).

## Implementation Notes

- Implémenté directement (sans sous-agent).
- L'examen lit le contexte avant l'heure, pour qu'un choix de mode qui fait commencer la Journée soit vu au même examen : une commande par volet.
- Position d'un volet injoignable : traitée comme inconnue (AD-20).
- Le volet déjà à la valeur visée est écarté par `sansRefermer` et `sansRouvrir`.
- Le parcours e2e et l'intégration visent un scénario de `tests/config` actif seulement avec l'Été, sur le volet de la chambre : aucun autre parcours n'est dérangé. `E03-REQ-60` est vérifié avec la fausse passerelle des tests unitaires.

## Vérification de conception

`graphify update .` fait. Contrôle Archify `architecture-hub` : 0 erreur, 12 liens non déclarés et 6 modules non cartographiés, tous antérieurs à la story ; aucun module ni lien nouveau. `erd-modele` complété (`scenario.variantes`, `rejeu`, `position`, `consigne`, bornes).

## Review Triage Log

Relecture directe du diff. Un point gardé en limite : un choix de mode qui tombe entre le calcul des échéances de deux scénarios d'un même examen (quelques microsecondes) peut laisser au rejeu seul la phase qu'il fait commencer.

## Verification

- `go vet ./...`, `go test ./internal/...` (dont `-race` sur `scenarios` et `integration`) : réussis.
- `config verifier --config ../../config` : valide.
- Parcours Docker sans internet (Playwright, Bruno) : par la CI.
- 2026-12-26 : fusion (PR 108) et scripts Domoticz désactivés. 2026-12-27 : soirée et nuit jugées bonnes par VinZ & Caro ; story close sur leur confirmation, sans attendre la semaine d’observation prévue par la fiche.
