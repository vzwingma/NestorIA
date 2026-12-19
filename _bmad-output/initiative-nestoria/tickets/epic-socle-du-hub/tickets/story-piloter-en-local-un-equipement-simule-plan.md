---
title: 'Piloter en local un équipement simulé'
type: feature
ticket: '1'
created: '2026-12-19'
status: in-progress
baseline_revision: '6fd6fb0b8318c0102e219c7982efa8233b8a38be'
route: full
route_source: auto
risk: high
review: ''
review_source: ''
lenses_ran: []
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestoria/tickets/epic-socle-du-hub/epic-socle-du-hub.md
  - docs/architecture.md
  - docs/adr/0001-langage-go.md
  - docs/adr/0005-jetons-identite-emis-par-le-hub.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E01-REQ-01, E01-REQ-02, E01-REQ-03, E01-REQ-04, E01-REQ-05, E01-REQ-06, E01-REQ-07, E01-REQ-08, E01-REQ-09, E01-REQ-10, E01-REQ-11, E01-REQ-32, E01-REQ-33, E01-REQ-34, E01-REQ-44, E01-REQ-45, E01-REQ-46, E01-REQ-47, E01-REQ-48 ; INV-1, INV-3, INV-6, INV-7 ; OKR-1, OKR-3

**Problem:** Le dépôt ne contient aucun code : pas de hub, pas de simulateur, pas de CI. Tous les autres stories et epics dépendent de ce socle.

**Approach:** Module Go `hub/` (binaires `nestoria-hub` et `nestoria-sim`) : configuration YAML stricte, modèle d'équipement unifié, adaptateur Zigbee2MQTT sur Mosquitto, API REST locale `/api/v1` protégée par JWT EdDSA (ADR-0005), journal JSON Lines. Contrat OpenAPI embarqué et vérifié par les tests ; collection Bruno ; parcours Playwright ; CI GitHub Actions qui construit, teste et signe le binaire ARM64 ; script d'installation qui refuse un binaire non signé.

## Boundaries & Constraints

**Always:** INV-1 (aucun appel réseau hors broker local), INV-3 (toute route `/api/v1` exige un jeton EdDSA valide, `none`/HS256 refusés, `kid` contrôlé), INV-6 (chaque commande et chaque refus d'identité journalisés), INV-7 (seul un binaire signé par la CI s'installe).

**Never:** registre des appareils, appairage, renouvellement, rejeu, révocation, TLS local, borne basse de l'heure (E05) ; groupes (1.2) ; deCONZ (1.5) ; Freebox et alertes (1.3) ; supervision (1.4) ; toucher deCONZ, Domoticz ou la ConBee.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E01-REQ-01, E01-REQ-03, E01-REQ-04 | Lister | 2 pièces, 4 équipements simulés | `GET /api/v1/equipements` : id, nom, pièce, type, capacités communes, disponibilité | — |
| E01-REQ-02 | Config invalide | équipement vers pièce inconnue ; champ inconnu | démarrage refusé, message nommant fichier et erreur | code de sortie ≠ 0 |
| E01-REQ-05, E01-REQ-09 | Allumer | `POST .../commandes {"capacite":"marche","valeur":true}` | 200, état confirmé par l'équipement, `delaiMs` | — |
| E01-REQ-06 | Capacité absente | `consigne` sur la lumière | 422 motif `capacite_absente`, aucun message MQTT | journalisé |
| E01-REQ-06 | Injoignable | équipement coupé (disponibilité offline) | 503 motif `injoignable` | journalisé |
| E01-REQ-07, INV-3 | Identité | sans jeton, expiré, `kid` inconnu, `alg: none`, HS256 | 401, aucune action | refus journalisé |
| E01-REQ-08, INV-6 | Journal | 1 commande acceptée + 1 refusée | 2 entrées : heure, auteur, origine, nature, résultat | — |
| E01-REQ-44, E01-REQ-45 | Contrat | route enregistrée absente de l'OpenAPI ; réponse non conforme | test en échec | CI rouge |
| E01-REQ-46, E01-REQ-47, E01-REQ-48 | Couverture | route sans `.bru`, sans test d'intégration ; parcours Playwright rouge | test en échec | CI rouge |
| E01-REQ-32, E01-REQ-33, INV-7 | Signature | binaire CI ; binaire modifié d'un octet | installé ; refusé | sortie ≠ 0 |

</frozen-after-approval>

## Code Map

Dépôt vierge de code (docs, BMAD, `scripts/mesure_latence_domoticz.py` à imiter pour la mesure de latence du hub). Pas de `.gitignore` : à créer (ignorer `_bmad/custom/config.user.toml`).

## Tasks & Acceptance

**Execution:**
- [ ] `hub/go.mod`, `hub/internal/config` -- chargement YAML strict de `hub/config/{pieces,equipements}.yaml`, erreurs nommant le fichier -- REQ-01/02
- [ ] `hub/internal/modele` -- types, capacités communes par type, traduction Zigbee2MQTT -- REQ-03/04
- [ ] `hub/internal/z2m` -- adaptateur MQTT : état, disponibilité, commande `/set`, attente de l'accusé avec délai -- REQ-05/06/09
- [ ] `hub/internal/jeton` -- clé Ed25519 + `kid`, émission et vérification JWT EdDSA seul -- REQ-07
- [ ] `hub/internal/journal` -- JSON Lines + lecture des dernières entrées -- REQ-08
- [ ] `hub/internal/api` + `hub/internal/api/openapi.yaml` -- routes, table de routes, contrat embarqué publié -- REQ-05..09, 44
- [ ] `hub/cmd/nestoria-hub` -- `serve`, `cle generer`, `jeton emettre`, `config verifier`
- [ ] `hub/cmd/nestoria-sim` -- lumière, prise, climat, ouverture au format Zigbee2MQTT, canal de contrôle -- REQ-10
- [ ] `hub/internal/integration` -- tests de chaque route contre hub+sim+broker (en process ou `NESTORIA_URL`), validation OpenAPI, couverture routes/Bruno -- REQ-45..47
- [ ] `bruno/` -- une requête `.bru` par route -- REQ-46
- [ ] `e2e/` -- parcours Playwright API -- REQ-48
- [ ] `deploy/` -- unités systemd, `installer-hub.sh` (vérif openssl Ed25519), test de refus -- REQ-32/33
- [ ] `.github/workflows/hub.yml` -- tests, e2e sans internet, build ARM64 signé sur main -- REQ-32, 11
- [ ] `scripts/mesure_latence_hub.py`, `hub/README.md`, `docs/hub/installation-pi.md` -- relevé p95 sur le Pi, convention de parité -- OKR-3, REQ-34

**Acceptance Criteria:**
- OKR-3: WHEN 100 commandes sont envoyées sur le Pi sans internet, le relevé shall donner un p95 ≤ 160 ms (étape humaine).
- E01-REQ-11: WHEN la CI exécute les tests dans un espace réseau sans route externe, les commandes shall réussir.
- E01-REQ-34: WHEN un test reproduit un script dzVents, son nom ou sa description shall citer le script (ex. `Devices_TempHumidity.lua`).

## Implementation Notes

## Plan Change Log

## Review Triage Log

## Design Notes

- Capacités communes (noms d'API) : `marche`, `niveau` (0-100 %), `position`, `consigne`, `temperature`, `humidite`, `ouverture`. Écriture : `marche`, `niveau`, `position`, `consigne`. Traduction Z2M : `state` ON/OFF, `brightness` 0-254, `position`, `current_heating_setpoint`, `temperature`, `humidity`, `contact` (ouverture = non contact).
- Accusé = message d'état Zigbee2MQTT portant la valeur demandée ; sans accusé sous 2 s → 504 `sans_accuse`.
- Erreurs au format Problem Details (RFC 9457) avec champ `motif`.
- Signature : clé Ed25519 en secret GitHub `NESTORIA_SIGNATURE_CLE`, clé publique versionnée `deploy/cle-publique-ci.pem`, vérification par `openssl pkeyutl -verify -rawin` (fonctionne hors ligne sur Pi OS).
- Jeton : `iss` id du hub, `sub`, `typ: appareil`, `role`, `app`, `gen`, `iat`, `exp` (90 j). Pas de registre en 1.1 : signature + `kid` + expiration + émetteur + type.

## Verification

**Commands:**
- `cd hub && go vet ./... && go test ./...` -- expected: vert, toutes routes couvertes
- `cd e2e && npx playwright test` contre un hub démarré -- expected: vert
- `npx @usebruno/cli run bruno --env local` -- expected: vert
- `deploy/test-installer.sh` -- expected: binaire signé accepté, binaire altéré refusé

**Manual checks (if no CLI):**
- Sur le Pi : installation, `scripts/mesure_latence_hub.py --runs 100` câble internet débranché, p95 ≤ 160 ms.
