---
title: 'Story 1.8 : lire les logs du hub à l''œil'
type: feature
ticket: '8'
created: '2026-12-23'
status: in-progress
baseline_revision: 'cfdb216829ecce3e1d7e62cd1e6fdf59a3804332'
route: full
route_source: auto
risk: low
review: ''
review_source: ''
lenses_ran: []
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md
  - composants/hub/README.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E01-REQ-79, E01-REQ-80, E01-REQ-81, E01-REQ-82, E01-REQ-83, E01-REQ-84, INV-1, INV-6, OKR-5

**Problem:** les logs du hub, en JSON et en UTC, ne permettent pas de repérer une panne à l'œil ; les alertes et les commandes réussies n'y sont pas.

**Approach:** appliquer la section « Story 8 » de l'arch-epic (AD-44 à AD-48), validée par VinZ & Caro le 23/12/2026 (« lance l'implémentation »). Elle fait foi.

## Boundaries & Constraints

**Always:** INV-1, INV-6 ; journal (format, AD-14) et API inchangés ; textes « hub démarré », « connecté au flux deCONZ », « connecté à la box Tydom », « accès distant : liaison ouverte » conservés ; aucun secret, adresse MAC ni position dans les logs.

**Never:** niveau à chaud, collecte sur le NAS, logs AWS (E12) ; écran (E06). Ne pas toucher aux lignes de log de `z2m` (story E04 en cours en parallèle).

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E01-REQ-79 | Heure de Paris | 13:07:44.324 UTC, hiver puis été | `2026-12-23 14:07:44.324 INFO  Tydom           …` ; +2 h en été | — |
| E01-REQ-80 | Niveaux | info, warn, error | colonne alignée | erreur après « : » |
| E01-REQ-81 | Noms | volet, Player, scénario | nom déclaré, aucun UUID | identifiant inconnu : laissé tel quel |
| E01-REQ-82 | Alerte | ouverte, répétée, résolue | une `WARN`, rien, une `INFO` | rappel au démarrage |
| E01-REQ-83 | Groupe avec un échec | 1 membre muet | une ligne groupe, une ligne membre | journal en panne : une `ERROR` |
| E01-REQ-84 | Texte étranger | saut de ligne, code couleur | une ligne, caractères échappés | — |

</frozen-after-approval>

## Code Map

- `composants/hub/internal/logs` (nouveau) -- gestionnaire `slog` ; la rubrique est un attribut posé par `cmd/` (`log.With`)
- `composants/hub/internal/alertes/alertes.go` -- `Ouvrir`, `Resoudre` ; logger facultatif (nil : muet, commandes `sauvegarde`)
- `composants/hub/internal/commandes/commandes.go` -- `Journaliser`, `ExecuterGroupe` (les membres réussis ne sont que dans le journal)
- `composants/hub/internal/api/{api,phases,scenarios}.go` -- `journaliser` : lignes de mode, d'Été et de choix de scénario
- `composants/hub/internal/scenarios/scenarios.go` -- `noter`, `declencher`
- `presence`, `supervision`, `machine`, `phases`, `tydom` -- phrases en français avec les noms
- `composants/hub/cmd/nestor-ia-hub/{main,surveillance,scenarios,distant}.go` -- créer le gestionnaire après la configuration (fuseau de `cfg.Calendrier.Fuseau`), un logger par rubrique

## Tasks & Acceptance

**Execution:**
- [ ] `internal/logs` -- ligne, heure, rubrique, échappement + tests -- AD-44, AD-45, AD-48
- [ ] `internal/modele` -- table des noms -- AD-48
- [ ] `internal/alertes` -- lignes d'ouverture, de résolution et de rappel -- AD-46
- [ ] `internal/commandes`, `api`, `scenarios` -- lignes de commande et de scénario -- AD-47
- [ ] `presence`, `supervision`, `machine`, `phases`, `tydom` -- phrases et noms
- [ ] `cmd/nestor-ia-hub` -- branchement des rubriques
- [ ] `docs/`, `docs/graphify/`, diagramme du hub

**Acceptance Criteria:**
- E01-REQ-81: WHEN une ligne cite un équipement, un groupe, une mesure ou un scénario, le hub shall donner son nom.

## Implementation Notes

- Implémentation dans la session principale, sans sous-agent (contexte déjà chargé).

## Plan Change Log

## Review Triage Log

## Verification

**Commands:**
- `cd composants/hub && gofmt -l . && go vet ./... && go test -race ./...` -- tout passe
