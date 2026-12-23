---
title: 'Connaître la présence et la connexion par la Freebox'
type: feature
ticket: '3'
created: '2026-12-21'
status: done
baseline_revision: '9c3156f94e52d6b0178b4a77440b5bfbf6aa641d'
route: full
route_source: auto
risk: medium
review: 'quick'
review_source: 'auto'
lenses_ran: []
review_loop_iteration: 0
context:
  - '_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md'
  - 'docs/architecture/architecture.md'
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E01-REQ-16, E01-REQ-17, E01-REQ-18, E01-REQ-19, E01-REQ-20, E01-REQ-21, E01-REQ-22, E01-REQ-23, E01-REQ-24, E01-REQ-49, E01-REQ-50, E01-REQ-54, INV-1, INV-2, INV-11, OKR-1, OKR-5

**Problem:** Le hub ne sait pas si la maison est occupée, ni si la connexion internet ou le Player répondent, et perd ses états au redémarrage.

**Approach:** Réaliser la section « Story 3 » de l'arch-epic (AD-23 à AD-31), validée par VinZ & Caro le 21/12/2026.

## Boundaries & Constraints

**Always:** INV-1 (local), INV-2 (aucun port entrant), INV-11 (règles déterministes). Lecture seule sur la Freebox hors autorisation et session. Ni adresse MAC ni jeton dans l'API, les logs, le journal ou etats.json. Une route = OpenAPI + Bruno + intégration + Playwright.

**Never:** commande d'équipement sur changement de présence ; NAS, supervision, invités (stories 1.4 et E07) ; publier les diagrammes HTML (poste de l'utilisateur).

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E01-REQ-17 | Départ | 2 relevés complets sans téléphone | absents | un relevé raté remet le compte à zéro |
| E01-REQ-18 | Retour | 1 relevé avec un téléphone | presents | — |
| E01-REQ-21/22 | Freebox muette | aucun relevé complet 30 s | présence conservée, alerte freebox_muette | résolue au relevé complet |
| E01-REQ-22 | Jeton refusé | invalid_token | alerte freebox_non_autorisee seule | nouvel essai 5 min plus tard ou nouveau jeton |
| E01-REQ-19/24 | Internet | non up sur 2 relevés, puis up | alerte ouverte une fois puis résolue | — |
| E01-REQ-20 | Player éteint | lan inactif | injoignable, aucune alerte | — |
| E01-REQ-23 | Redémarrage | etats.json présent | présence, alertes, états restaurés, aucune commande | fichier illisible mis de côté |
| E01-REQ-54 | Horloge | non synchronisée 60 s après démarrage | alerte | résolue à la synchronisation |

</frozen-after-approval>

## Code Map

- `composants/hub/internal/config/config.go` -- ajouter mesures.yaml (4e fichier obligatoire, empreinte)
- `composants/hub/internal/{freebox,freebox/faux,presence,alertes,etats,secrets,horloge}` -- nouveaux (AD-23 à AD-29)
- `composants/hub/internal/{z2m,deconz,pilotage}` -- Restaurer l'état connu, sans toucher à la disponibilité
- `composants/hub/internal/api` -- 3 routes GET, openapi.yaml
- `composants/hub/cmd` -- câblage, `chiffrement generer`, `freebox autoriser|appareils`, `sim freebox`
- `deploy/pi`, `config`, `tests`, `docs/hub`, `.github/workflows/hub.yml`

## Tasks & Acceptance

**Execution:**
- [x] `internal/{secrets,alertes,etats,horloge}` -- briques et tests
- [x] `internal/freebox` et `faux` -- client HTTPS v16, autorisation, relevé
- [x] `internal/presence` -- règles d'AD-24 et AD-28, tests de la matrice
- [x] `internal/config`, `config/mesures.yaml`, `tests/config/mesures.yaml`
- [x] `z2m`, `deconz`, `pilotage` -- restauration
- [x] `internal/api` + openapi + intégration + Bruno + Playwright
- [x] `cmd`, `deploy/pi`, CI, docs

**Acceptance Criteria:**
- E01-REQ-16: WHEN l'autorisation est validée, the hub shall écrire le jeton chiffré (0600), illisible en clair.
- E01-REQ-49/50: WHEN l'API est lue, the hub shall publier Freebox et Player en mesures techniques et la présence en statut, hors des équipements.

## Implementation Notes

- Présence et mesures écrites à chaque changement de valeur seulement : après un redémarrage, `misAJour` est celle du dernier changement jusqu'au premier relevé.
- Certificats racines de la Freebox repris de deux sources communautaires aux empreintes identiques (la page officielle n'a pas pu être citée) : à confirmer à la recette par la connexion réelle.
- Vérifié sur la vraie Freebox (2026-12-22) : certificat TLS, lecture Wi-Fi et réseau local avec les permissions retirées, présence « presents » (2 téléphones sur 2), Player « normale » allumé et « injoignable » en veille.
- Non vérifié sur le Pi : passage à « absents » quand les téléphones quittent le Wi-Fi, et alerte puis résolution quand la Freebox est coupée du réseau. Story validée quand même par VinZ & Caro, qui ouvriront une anomalie si besoin.

## Plan Change Log

- 2026-12-23 (après livraison, VinZ & Caro) : délai de 15 min avant de déclarer le Player injoignable (AD-30), pour ne plus remplir les logs.
- 2026-12-22 (recette) : log de présence enrichi (nombre et noms des téléphones), à la demande de VinZ & Caro. Les noms restent hors de l'API, du journal et de etats.json.

## Review Triage Log

- Relecture du diff par l'auteur, sans relecteurs séparés. Corrigé : condition redondante dans `freebox autoriser`.

## Vérification de conception

- Graphify reconstruit (`graphify update .`).
- Archify : 7 arêtes non déclarées, identiques à l'état de base ; aucune nouvelle. Modules non cartographiés : les 3 de l'état de base et `internal/freebox/faux` (faux de test, comme `deconz/faux`).
- `architecture-hub` et `erd-modele` (candidate.json) mis à jour comme prévu par la conception validée ; HTML à régénérer et publier depuis le poste.

## Verification

**Commands:**
- `cd composants/hub && gofmt -l . && go vet ./... && go test -race ./...` -- expected: vert
- `go run ./cmd/nestor-ia-hub config verifier --config ../../config` -- expected: valide
- pile Docker sans internet (`docs/exploitation/deploiement.md#tests-de-bout-en-bout`) -- expected: vert (CI)

**Results (cloud):** `go test -race ./...` vert ; pile e2e sans internet verte (intégration, Bruno, 14 parcours Playwright).
