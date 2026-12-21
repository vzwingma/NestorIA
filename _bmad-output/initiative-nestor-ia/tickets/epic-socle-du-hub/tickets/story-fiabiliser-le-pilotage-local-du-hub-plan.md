---
title: 'Fiabiliser le pilotage local du hub'
type: feature
ticket: 6
created: '2026-12-21'
status: in-progress
baseline_revision: '733ac24db1fe1e3b9e6eb02c4b2fdb744cd6ea2a'
route: full
route_source: auto
risk: medium
review: ''
review_source: ''
lenses_ran: []
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md
  - docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md
  - docs/hub/api.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E01-REQ-57 à E01-REQ-76, INV-1, INV-3, INV-6, INV-7, OKR-3

**Problem:** Le hub perd le résultat d'une commande à l'arrêt, reste sourd ou bloqué après une coupure du broker, et accepte des requêtes, durées et fichiers mal formés.

**Approach:** Appliquer la section « Story 6 » de l'arch-epic (AD-11 à AD-17), validée par VinZ & Caro le 21/12/2026 avec le format du journal inchangé.

## Boundaries & Constraints

**Always:** INV-1 (aucun accès internet), INV-3 (jeton sur chaque route), INV-6 (journal complet, dans la limite acceptée par AD-14), INV-7 (déploiement par images). Motifs existants, format du journal et jetons déjà émis inchangés. Chaque réponse ajoutée a sa requête Bruno, son test d'intégration et son parcours Playwright, sauf `journal_indisponible`, impossible à provoquer dans la pile e2e.

**Never:** groupes (story 1.2) ; vivacité, rotation du journal, authentification Mosquitto, rôle `enfant` (E05) ; nouveau module ou nouvelle dépendance.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E01-REQ-57 | Arrêt | SIGTERM pendant une commande en attente | réponse 200, résultat au journal, sortie sans erreur | attente ≤ délai d'accusé + 3 s |
| E01-REQ-58 | Retour du broker | broker relancé sans message retenu | équipement disponible au message suivant ; commande 200 | — |
| E01-REQ-59 | Broker coupé | commande | 503 `injoignable`, rien publié à la reprise | commande en attente : 503 |
| E01-REQ-60 | Abonnement muet ou refusé | délai dépassé | erreur consignée, équipements injoignables, nouvel essai | — |
| E01-REQ-61 | État ancien ou retenu | reçu avant l'envoi | pas un accusé : 504 `sans_accuse` | — |
| E01-REQ-62 | Horloge en retard | émission à +3 min ; +10 min | accepté ; refusé ; expiration stricte | — |
| E01-REQ-63 | Texte long | chemin de 5 000 caractères | 200 caractères au journal | — |
| E01-REQ-64 | Dernière ligne coupée | ouverture puis écriture | ligne ignorée, entrée relue intacte | — |
| E01-REQ-65 | Journal en panne | commande | 503 `journal_indisponible`, aucune publication | entrée en échec gardée et réécrite |
| E01-REQ-66 | Écriture de la clé en échec | — | aucun fichier laissé, erreur | clé existante jamais écrasée |
| E01-REQ-67 | Délai d'accusé | `2`, `0s`, `20s` | démarrage refusé, variable nommée | — |
| E01-REQ-68 | Validité négative | `jeton emettre` | refusée | — |
| E01-REQ-69 | Méthode non prévue | `POST /pieces` | 405, `Allow` ; sans jeton 401 | — |
| E01-REQ-70, 71 | Corps de 5 Ko ; `{…}{…}` | commande | 413 ; 400 ; rien publié | journal `refus` |
| E01-REQ-72 | Équipements vides ; même nom | démarrage | refusé, fichier et nom cités | — |
| E01-REQ-73, 74 | Dépôt | CI | un `openapi.yaml` ; actions épinglées | test en échec sinon |
| E01-REQ-75, 76 | `Arreter` deux fois ; `-h` | — | aucune panique ; aide, code 0 | — |

</frozen-after-approval>

## Code Map

- `composants/hub/cmd/nestor-ia-hub/main.go` -- `servir` (rend la main avant la fin de `Shutdown`), `drapeaux` (erreur de durée ignorée), `executer` (aide).
- `composants/hub/internal/z2m/z2m.go` -- `abonner`, `toutInjoignable`, `majEtat`, `Commander` ; modèle : `deconnecter` et `coupe` de `deconz.go`.
- `composants/hub/internal/deconz/deconz.go` -- `traiter`, `relire`, `appliquer` : heure de réception pour l'accusé seulement.
- `composants/hub/internal/journal/journal.go` -- `Ouvrir`, `relire`, `Ecrire` ; ajouter `Pret`.
- `composants/hub/internal/jeton/jeton.go` -- `Generer`, `Emettre`, `Verifier`.
- `composants/hub/internal/api/api.go` -- `Handler`, `commander` ; ne pas déclarer de route sans méthode à côté de `GET /equipements/{id}` (panique de ServeMux).
- `composants/hub/internal/integration/contrat_test.go` -- `TestBrunoParRoute` refuse une requête hors contrat : admettre celles qui attendent 405.

## Tasks & Acceptance

**Execution:**
- [ ] `composants/hub/internal/journal/` -- bornes, réparation, entrée gardée, contrôle préalable (+ tests) -- AD-14, AD-15
- [ ] `composants/hub/internal/jeton/` -- horloge, clé atomique, validité (+ tests) -- AD-16, AD-17
- [ ] `composants/hub/internal/z2m/`, `internal/deconz/` -- connexion et accusé (+ tests) -- AD-12, AD-13
- [ ] `composants/hub/internal/api/` -- 405, 413, 400, 503, OpenAPI (+ tests) -- E01-REQ-65, 69 à 71
- [ ] `composants/hub/internal/config/`, `internal/simulateur/` -- équipements, arrêt répété (+ tests) -- E01-REQ-72, 75
- [ ] `composants/hub/cmd/nestor-ia-hub/` -- arrêt, délai, aide (+ tests) -- AD-11, E01-REQ-67, 76
- [ ] `tests/bruno/`, `tests/playwright/` -- 405, 413, 400
- [ ] `.github/workflows/hub.yml`, `deploy/pi/docker-compose.yml`, `docs/` -- action épinglée, délai d'arrêt, contrat unique, documentation -- E01-REQ-73, 74

**Acceptance Criteria:**
- OKR-3: WHEN 50 commands run in the e2e stack, the hub shall keep a p95 of 160 ms or less.
- Trous de la revue de la story 1 : jeton sans sujet, sans appareil ou de rôle inconnu, 504 `sans_accuse`, 503 `annulee`, compaction du journal et sous-commandes sont chacun couverts par un test.

## Implementation Notes

## Plan Change Log

## Review Triage Log

## Verification

**Commands:**
- `cd composants/hub && gofmt -l . && go vet ./... && go test -race -count=1 ./...` -- expected: aucune sortie de gofmt, tests verts
- `cd composants/hub && go run ./cmd/nestor-ia-hub config verifier --config ../../config` (et `../../tests/config`) -- expected: valide
- Pile Docker sans internet (`docs/exploitation/deploiement.md#tests-de-bout-en-bout`), exécutée par la CI -- expected: verte
