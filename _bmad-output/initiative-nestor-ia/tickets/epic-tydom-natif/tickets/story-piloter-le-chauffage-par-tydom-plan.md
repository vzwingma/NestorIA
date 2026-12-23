---
title: 'Piloter le chauffage par Tydom'
type: feature
ticket: '2'
created: '2026-12-23'
status: done
baseline_revision: '45827f0e0fb8a4c2e2c8e89bb0b2bb3246834ba8'
route: full
route_source: auto
risk: medium
review: quick
review_source: pinned
lenses_ran: [ecart-conception]
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-tydom-natif/tickets/story-piloter-le-chauffage-par-tydom.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-tydom-natif/arch-epic-tydom-natif/arch-epic-tydom-natif.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E02-REQ-21, 22, 23, 24, 25, 28, 29, 30, 31 ; INV-1, INV-3, INV-6 ; OKR-1

**Problem:** le chauffage ne se pilote que par Domoticz et le bridge Node.js.

**Approach:** construire la conception « Story 2 » de l'arch-epic E02, validée par VinZ & Caro le 23/12/2026, en deux lots. Lot 1 (ce build) : lecture et supervision. Lot 2 (commande de la consigne) : après l'essai de 5 °C (AD-12). Lancement demandé par VinZ & Caro (« tu peux lancer dès que la PR est mergée »), sans attendre la fin de la recette de la story 1.

## Boundaries & Constraints

**Always:** lot 1 n'écrit rien vers la box pour le thermostat (AD-3, AD-12) ; chaque route changée a son OpenAPI, sa requête Bruno, ses tests d'intégration et son parcours Playwright ; les tests de parité citent le script dzVents ; mot de passe et identifiant absents des logs et sorties.

**Never:** commande de consigne, champ `demande` (lot 2) ; écriture de `hvacMode` ou `antifrostOn` ; chauffage automatique (3.4) ; chauffe-eau ; changer les volets ou les lumières.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E02-REQ-23, 24 | Lecture | La box publie 18,4 °C, consigne 21, `NORMAL` | `etat` : temperature 18.4, consigne 21, regime `normal` | — |
| E02-REQ-23 | Valeur non sûre | Température périmée ou -99.9 ; consigne vide, 4 ou 31 | Ignorée, dernière valeur gardée (AD-15) | — |
| E02-REQ-31 | Arrêt hors hub | `hvacMode` `STOP`, `ANTI_FROST`, autre | `arret`, `hors_gel`, ignorée avec log | — |
| E02-REQ-22 | Commande au lot 1 | POST consigne, regime ou temperature | Refus, rien envoyé à la box | 422 |
| E02-REQ-30 | Muet | Aucune température à jour depuis le seuil climat | Alerte `equipement_muet`, résolue au retour | — |
| E02-REQ-30 | Injoignable | Thermostat en erreur ou absent de la box | `injoignable`, alerte `equipement_injoignable` | — |
| INV-1 | Redémarrage | `etats.json` existant | Dernier état rendu avant reconnexion | — |

</frozen-after-approval>

## Code Map

- `composants/hub/internal/modele/{modele,valeur}.go` -- type `thermostat` (consigne, temperature, regime), capacité `regime` ; aucune capacité commandable au lot 1.
- `composants/hub/internal/config/config.go` `admet` -- thermostat réservé à Tydom, comme le volet.
- `composants/hub/internal/tydom/{tydom,session,liaison}.go` -- thermostats à côté des volets (même `dispo`, même relecture 12 min).
- `composants/hub/internal/tydom/faux/faux.go` -- thermostat réglable ; `2001/2001` devient déclaré : ajouter un autre inconnu.
- `composants/hub/internal/supervision/supervision.go` -- thermostat : injoignable comme le volet, muet au seuil `SilenceClimat` (AD-16).
- `composants/hub/internal/api/openapi.yaml`, `config/equipements.yaml`, `tests/{config,bruno/tydom,playwright/tests/tydom}`, `internal/integration/tydom_test.go`, `docs/hub/`, `docs/exploitation/deploiement.md`, `docs/.archify/erd-modele/candidate.json`.

## Tasks & Acceptance

**Execution:**
- [x] `internal/modele`, `internal/config` -- type et capacité -- base commune
- [x] `internal/tydom`, `faux` -- lecture du thermostat, tests de la matrice -- lot 1
- [x] `internal/supervision` -- alertes du thermostat -- AD-16
- [x] `config/`, `tests/`, OpenAPI, docs, ERD, Graphify -- livrables
- [ ] Lot 2 : consigne et `demande` -- après le relevé de la vraie box (hors de ce build)
- [ ] Recette sur le Pi, par VinZ & Caro

**Acceptance Criteria:**
- E02-REQ-21: the test suite shall contain tests citing `Tydom_heat_getTemp`.
- INV-3: IF une requête sur le thermostat n'a pas de jeton valide, THEN the system shall la refuser.

## Implementation Notes

Lot 1 construit le 23/12/2026. Lot 2 non commencé : la story reste `in-progress`.

- La fausse box gagne un inconnu `3001/3001` : son thermostat est désormais déclaré.

Non prouvé avant la recette : valeurs réelles du thermostat, écriture de la consigne.

## Vérification de conception

Lot 2 : voir le dernier point de cette section ; aucun module ni arête nouveaux.

- Graphify (`graphify update .`) relancé ; `internal/tydom` garde les mêmes importateurs.
- Archify, comparé à `45827f0` : 0 erreur ; 12 arêtes non déclarées et 6 modules non cartographiés avant et après.
- Modèle de données : `erd-modele` et `docs/hub/` complétés comme validé avec la conception (`thermostat`, `regime`). Aucun écart de conception.

## Plan Change Log

- 23/12/2026, REPLAN validé par VinZ & Caro (remplace le bloc figé sur ces points) : hors gel à 10 °C, consigne de 10 à 30 °C ; lot 2 (commande, `demande`, AD-14) construit sur la même PR.
- 23/12/2026, demande de VinZ & Caro (dans le bloc figé, avec leur accord) : `tydom decrire` retirée ; aucun code de diagnostic. L'essai de 5 °C se fait par l'existant.

## Review Triage Log

Revue rapide faite dans la session, sans relecteur à contexte vierge (aucun sous-agent demandé).

## Verification

Lot 2 (23/12/2026) : `go vet` et `go test ./...` réussis, paquet `tydom` rejoué 15 fois ; configuration valide ; relecture par son auteur, sans relecteur indépendant. Playwright et Bruno : en CI.

**Commands** (depuis `composants/hub/`) :
- `go vet ./... && go test ./...` -- expected: succès
- `go run ./cmd/nestor-ia-hub config verifier --config ../../config` et `../../tests/config` -- expected: succès


Recette sur le Pi (23/12/2026, VinZ & Caro) : terminée, tout est OK.
