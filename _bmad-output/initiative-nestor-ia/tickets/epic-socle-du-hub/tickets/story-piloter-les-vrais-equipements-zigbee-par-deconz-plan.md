---
title: 'Piloter les vrais équipements Zigbee par deCONZ'
type: feature
ticket: 5
created: '2026-12-20'
status: draft
baseline_revision: ''
route: full
route_source: auto
risk: medium
review: ''
review_source: ''
lenses_ran: []
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md
  - docs/architecture/adr/0006-deconz-transitoire.md
  - docs/hub/modele-donnees.md
  - docs/hub/api.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E01-REQ-35, E01-REQ-36, E01-REQ-38, E01-REQ-39, E01-REQ-51, E01-REQ-52, INV-1, INV-3, INV-6, OKR-1, OKR-3

**Problem:** Le hub ne pilote que des équipements simulés ; les 16 vrais équipements Zigbee restent sous Domoticz seul.

**Approach:** Adaptateur deCONZ isolé (REST pour commander, WebSocket pour l'état et l'accusé) derrière l'interface `Pilote`, selon l'arch-epic AD-1 à AD-10 validé par VinZ & Caro le 19/12/2026 ; inventaire réel dans `config/`, simulé dans `tests/config/`.

## Boundaries & Constraints

**Always:** INV-1 (aucun accès internet), INV-3 (jeton sur chaque route), INV-6 (chaque commande journalisée). Code deCONZ seulement dans `internal/deconz/` et `internal/deconz/faux/`, importé seulement par `cmd/` (AD-10). Client deCONZ limité à `GET` et `PUT …/lights/<id>/state` (AD-5). Clé deCONZ remplacée par `***` dans toute erreur et tout log (AD-6). Une route = OpenAPI + Bruno + test d'intégration + Playwright.

**Never:** groupes natifs (story 1.2), Freebox (1.3), supervision, `/topology`, pile, LQI (1.4) ; écriture de configuration, appairage ou groupe deCONZ ; modification des scripts Domoticz ; règle exécutée par le hub ; retrait de l'adaptateur `z2m`.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E01-REQ-35 | Allumer une lumière variable | `marche: true`, niveau mémorisé 40 | PUT `{on:true, bri:102}` ; 200 après l'événement WebSocket `on:true` ; journal `succes` | — |
| E01-REQ-35 | Pas d'événement | WebSocket muet 2 s | 504 `sans_accuse` | journal `echec` |
| E01-REQ-35 | Ressource injoignable | deCONZ répond `reachable:false` ou erreur | 503 `injoignable` | journal `echec` |
| E01-REQ-36 | Changement venu de Domoticz | événement `changed` `on:false` | état du hub `marche:false` sous 2 s | — |
| E01-REQ-36 | Flux coupé | WebSocket fermé | équipements `deconz` injoignables ; reconnexion 1 s → 30 s ; relecture `/lights`, `/sensors` | commande pendant la coupure : 503 |
| E01-REQ-38 | Session de tests | toutes les requêtes reçues par le faux deCONZ | uniquement GET et PUT `/lights/<id>/state` | test en échec sinon |
| E01-REQ-51 | Capteur climat | ressources `…-01-0402`, `-0405` | un équipement : `temperature`, `humidite` (÷100) ; `mesure` de sa pièce dans `/pieces` | — |
| E01-REQ-52 | Pression | ressource `…-01-0403` | ignorée, absente de l'état et des hors inventaire | — |
| E01-REQ-39 | Équipement non déclaré | ressource deCONZ sans entrée YAML | listée par `GET /api/v1/equipements/hors-inventaire` | aucune commande possible |
| INV-6 | Clé dans une erreur | URL d'erreur `net/http` | message avec `***` | — |

</frozen-after-approval>

## Code Map

- `composants/hub/internal/api/api.go` -- `Pilote`, `Routes()`, `commander` (mappe `z2m.Err*` lignes ~248-258), `listerPieces` : ajouter `mesure`, route hors inventaire, erreurs depuis `modele`.
- `composants/hub/internal/modele/modele.go` -- `Equipement.Adresse` (chaîne) ; ajouter `ErrInjoignable/ErrSansAccuse/ErrRemplacee`, type `Inconnu`.
- `composants/hub/internal/z2m/z2m.go` -- modèle d'adaptateur (attentes, remplacement, règle de mémoire `VersZ2M`) ; ses erreurs deviennent des alias de `modele`. Ne pas changer son comportement.
- `composants/hub/internal/config/config.go` -- `adresse.nom` en dur, `ProtocoleZ2M` seul : passer à un registre de protocoles (nom, clé d'adresse, validation).
- `composants/hub/cmd/nestor-ia-hub/main.go` -- `servir` : démarrer un adaptateur par protocole présent, aiguilleur, enregistrer `deconz` ; variables `NESTOR_IA_DECONZ_URL`, `NESTOR_IA_DECONZ_CLE`.
- `composants/hub/cmd/nestor-ia-sim/main.go` -- ajouter le mode `deconz` (faux deCONZ).
- `composants/hub/internal/integration/harnais_test.go` -- `dossierConfig` → `tests/config` ; démarrer le faux deCONZ en mémoire ; couverture de routes vérifiée par `operationsNonCouvertes`.
- `composants/hub/internal/api/openapi.yaml`, `docs/hub/openapi.yaml` -- contrat.
- `composants/hub/Dockerfile` -- copier aussi `tests/config` dans `/config-tests`.
- `deploy/pi/docker-compose.yml`, `deploy/pi/docker-compose.e2e.yml` -- pile Pi = hub seul ; Mosquitto, sim, faux deCONZ en e2e.
- `config/*.yaml`, `tests/config/*.yaml` -- inventaire réel (16 équipements, 6 pièces, UUID v7) ; équipements `sim_` + quelques `deconz` simulés.
- `tests/bruno/`, `tests/playwright/tests/` -- sous-dossiers `deconz/` pour ce qui est propre à deCONZ.
- `docs/hub/modele-donnees.md`, `docs/hub/api.md`, `docs/exploitation/deploiement.md` -- mise à jour.

## Tasks & Acceptance

**Execution:**
- [ ] `composants/hub/internal/modele/` -- erreurs de pilotage et type `Inconnu` partagés -- AD-1.
- [ ] `composants/hub/internal/config/config.go` (+ tests) -- registre de protocoles, adresse générique -- AD-10.
- [ ] `composants/hub/internal/pilotage/multi.go` (+ tests) -- aiguilleur `Pilote` par protocole, `HorsInventaire` agrégé -- AD-1.
- [ ] `composants/hub/internal/deconz/` (+ tests unitaires) -- client REST (masque la clé), WebSocket `github.com/coder/websocket` v1.8.17, état, accusé, reconnexion, rattachement par préfixe, conversions -- AD-2 à AD-6.
- [ ] `composants/hub/internal/deconz/faux/` -- faux deCONZ REST + WebSocket, journal des requêtes, données fixes -- AD-9.
- [ ] `composants/hub/internal/deconz/isolation_test.go` -- `go list -deps` : seul `cmd/` importe `deconz` -- AD-10.
- [ ] `composants/hub/internal/api/` -- `mesure` dans `/pieces`, route hors inventaire, OpenAPI -- AD-1, E01-REQ-39, 51.
- [ ] `composants/hub/cmd/` -- câblage hub et mode `deconz` du simulateur.
- [ ] `config/`, `tests/config/`, `Dockerfile`, `deploy/pi/` -- AD-7, AD-8.
- [ ] `composants/hub/internal/integration/` -- tests de la matrice sur le faux deCONZ, dont le contrôle E01-REQ-38 en fin de suite.
- [ ] `tests/bruno/deconz/`, `tests/playwright/tests/deconz/` -- requêtes et parcours des routes ajoutées et d'une commande deCONZ.
- [ ] `docs/` -- modèle, API, déploiement (étape humaine : clé deCONZ, relevé `lights.json` / `sensors.json`).

**Acceptance Criteria:**
- AD-10: The `deconz` package shall be imported only by `cmd/nestor-ia-hub` and `cmd/nestor-ia-sim`.
- OKR-3: WHEN 20 commands run on the Prise Veilleuse Bébé on the Pi, the hub shall report a p95 `delaiMs` of 160 ms or less (manual check after deployment).
- E01-REQ-35: WHEN an administrator turns on a real light from the hub API on the Pi, the light shall turn on (manual check).

## Implementation Notes

## Plan Change Log

## Review Triage Log

## Design Notes

Registre de protocoles (config ne connaît pas `uniqueid`) :

```go
config.EnregistrerProtocole(config.Protocole{Nom: "deconz", CleAdresse: "uniqueid", Valider: deconz.ValiderAdresse})
```

`adresse` se lit en `map[string]string` à une seule clé, celle du protocole. `zigbee2mqtt` s'enregistre de la même façon depuis `cmd/` pour garder un seul chemin. L'accusé suit le modèle de `z2m` (liste d'attentes, `remplace`, minuterie unique de 2 s) ; la règle de mémoire de `VersZ2M` est reprise telle quelle (`on` + `bri` mémorisé). Pas de factorisation commune `z2m`/`deconz` : l'isolation demandée prime sur la duplication de ~40 lignes.

## Verification

**Commands:**
- `cd composants/hub && go vet ./... && go test ./...` -- expected: tout vert, dont isolation et couverture des routes.
- `cd composants/hub && go run ./cmd/nestor-ia-hub config verifier --config ../../config` et `--config ../../tests/config` -- expected: configuration valide.
- Pile e2e (`docs/exploitation/deploiement.md#tests-de-bout-en-bout`) -- expected: Bruno et Playwright verts.

**Manual checks (if no CLI):**
- Sur le Pi : allumer une vraie lumière, l'éteindre depuis Domoticz (état suivi sous 2 s), mesure p95 sur la Prise Veilleuse Bébé.
