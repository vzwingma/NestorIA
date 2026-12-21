---
title: 'Story 1.2 : piloter des groupes natifs'
type: feature
ticket: '2'
created: '2026-12-21'
status: done
baseline_revision: '72e94cebea94416f86bdd14449b655ed47992f66'
route: full
route_source: auto
risk: medium
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md
  - composants/hub/README.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E01-REQ-12, E01-REQ-13, E01-REQ-14, E01-REQ-15, INV-1, INV-6, OKR-1

**Problem:** le hub ne connaît pas les groupes ; les dispositifs virtuels de Domoticz n'ont pas d'équivalent.

**Approach:** appliquer la section « Story 2 » de l'arch-epic (AD-18 à AD-22), validée par VinZ & Caro le 21/12/2026. Elle fait foi pour le modèle, l'API, le journal et les règles.

## Boundaries & Constraints

**Always:** INV-1, INV-6 ; commandes unitaires et leurs lignes de journal inchangées ; deCONZ sans groupes propres (AD-5) ; chaque route avec OpenAPI, Bruno, intégration et Playwright.

**Never:** volets (E02), supervision « coupée au mur » (1.4), emplacement du journal (E12), modification de `deconz` ou `z2m`.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E01-REQ-12 | Groupe imbriqué | éteindre « Toutes les lumières » | chaque lumière commandée une fois ; 200 ; 1 + N lignes, même `commandeId` | — |
| E01-REQ-12 | Niveau | `niveau: 40` | variables à 40 ; sans variation : `marche` vrai ; `niveau: 0` éteint | 422 si aucun membre variable |
| E01-REQ-13 | Cycle, membre inconnu, famille fausse, doublon | configuration | démarrage refusé, fichier et ligne, cycle nommé | — |
| E01-REQ-14 | Un membre allumé seul | lecture | `marche` vrai et `mixte` ; aucune commande émise | indisponibles listés |
| E01-REQ-15 | Membre muet ou injoignable | commande | 207, les autres commandés | motif par membre |
| E01-REQ-15 | Murale injoignable | commande | 200, `coupee_au_mur` | — |
| INV-6 | Refus avant envoi | groupe inconnu, corps invalide | une ligne `commande_groupe` | 404, 400, 413, 422, 503 journal |
| INV-1 | Client parti | requête abandonnée | la commande va à son terme et est journalisée | — |

</frozen-after-approval>

## Code Map

- `composants/hub/internal/modele` -- types, capacités ; y ajouter `Groupe`, familles, calcul d'état
- `composants/hub/internal/config/config.go` -- `Charger` : lire `groupes.yaml` (obligatoire, liste vide permise), mêmes erreurs nommées, `verifierIdentite`
- `composants/hub/internal/pilotage/multi.go` -- envoi parallèle aux membres
- `composants/hub/internal/api/api.go`, `openapi.yaml` -- `Routes()`, `commander`, `lireDemande`
- `composants/hub/internal/journal/journal.go` -- champs `commandeId`, `groupeId`
- `composants/hub/cmd/nestor-ia-hub/main.go` -- passer les groupes au serveur
- `config/`, `tests/config/`, `tests/bruno`, `tests/playwright`, `composants/hub/internal/integration`

## Tasks & Acceptance

**Execution:**
- [x] `internal/modele` -- groupe, familles, membres finals, état (AD-18, AD-19)
- [x] `internal/config` -- `groupes.yaml` validé, cycles (E01-REQ-13)
- [x] `internal/pilotage` -- commande parallèle détachée du client (AD-20, AD-21)
- [x] `internal/api`, `internal/journal` -- 3 routes, journal 1 + N (AD-22)
- [x] `config/`, `tests/config/` -- groupes et types
- [x] tests unitaires, intégration, Bruno, Playwright
- [x] `docs/hub`, README du hub, `erd-modele`

**Acceptance Criteria:**
- E01-REQ-12: WHEN un groupe imbriqué est commandé, le hub shall commander chaque équipement final une fois.
- INV-6: WHEN une commande de groupe est exécutée, le journal shall porter une ligne par équipement et une pour le groupe.

## Implementation Notes

- Implémentation faite dans la session principale, sans sous-agent d'implémentation (contexte déjà chargé) ; la revue reste confiée à un sous-agent sans contexte.

## Plan Change Log

## Review Triage Log

- Passe 1 (quick) : 2 medium corrigés, 2 low corrigés, 1 rejeté, 2 reportés après fusion (faits le 2026-12-21).
  - medium, corrigé : toute passerelle en erreur passait pour `coupee_au_mur` ; il faut aussi que la lumière soit dite injoignable.
  - medium, corrigé : pas de test d'un membre muet (207, envoi parallèle).
  - low, corrigé : ligne d'un cycle qui ne commence pas au premier groupe.
  - low, corrigé : test d'un groupe sans membre variable.
  - false : pas de ligne de journal au 503 ; conforme à AD-14 (la ligne INV-6 de la matrice cite à tort le 503).
  - après fusion : page Exploitation du wiki, et publication de `graph.html` (`outils/publier-pages.ps1`), depuis le PC.

## Vérification de conception

- Archify, avant (72e94ce) et après : 0 erreur, 7 liens non déclarés (les mêmes), 3 modules non cartographiés : aucun écart nouveau.
- Modèle de données : `groupe.nom` unique reporté dans `erd-modele` (conception validée).
- Graphify mis à jour ; `Pilote.Commander` gagne un appelant, `pilotage.Diffuser`.

## Verification

**Commands:**
- `cd composants/hub && gofmt -l . && go vet ./... && go test -race ./...` -- tout passe
- `cd composants/hub && go run ./cmd/nestor-ia-hub config verifier --config ../../config` -- configuration valide

- 2026-12-21 : recette des groupes vérifiée sur le Pi (VinZ & Caro).
