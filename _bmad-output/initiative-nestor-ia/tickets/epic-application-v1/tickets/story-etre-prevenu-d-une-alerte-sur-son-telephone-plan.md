---
title: "Être prévenu d'une alerte sur son téléphone"
type: feature
ticket: '5'
created: '2026-12-25'
status: in-progress
baseline_revision: '82e5f51'
route: full
route_source: auto
risk: medium
review: ''
review_source: ''
lenses_ran: []
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md
  - docs/architecture/adr/0019-notifications-envoyees-par-le-hub-firebase.md
  - docs/exploitation/deploiement.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E06-REQ-28, 29, 30, 67 à 75 ; INV-1, INV-2, INV-3, INV-6 ; OKR-5

**Problem:** une alerte ne se voit qu'en ouvrant l'application.

**Approach:** celle validée le 25/12/2026 (story 5, AD-41 à AD-50) : le hub envoie par Firebase ; AWS envoie un courriel quand la maison se tait. Deux PR, l'une après l'autre : AWS (étape 1), puis hub et application (étape 2).

## Boundaries & Constraints

**Always:** INV-1, INV-2, INV-3, INV-6 ; sans clé Firebase le hub et l'APK fonctionnent comme aujourd'hui ; ni adresse d'envoi ni clé dans les logs, le journal ou une réponse d'API.

**Never:** web et tablette ; Signal ; bouton dans la notification ; horaires de nuit ; rappels d'ouverture (story 3.3, non construite : le type `ouverture_oubliee` a sa famille, sans plus) ; ouvertures maison vide (3.5) ; ressource AWS ou clé créée depuis une session.

## I/O & Edge-Case Matrix

La table « Verification » de la fiche 5 fait foi.

</frozen-after-approval>

## Code Map

- `deploy/aws/distant.yaml`, `amorce.yaml` -- alarme et courriel ; droits de la CI. `.github/workflows/hub.yml` passe les paramètres ; tests des modèles dans `composants/cloud`.
- `composants/hub/internal/alertes` -- registre (`Toutes`, `Gravite`, `EstOuverte`) ; seul ajout : le type `notifications_en_echec`.
- `composants/hub/internal/distant/liaison.go` -- modèle d'une mesure avec alerte différée (`Mesures`, `surveiller`).
- `composants/hub/internal/api/api.go` (`Routes`, `lireObjet`, `journaliser`, `origine`), `distant.go`, `openapi.yaml` (`x-distante`), `surveillance.go` (`listerMesuresTechniques`).
- `composants/hub/cmd/nestor-ia-hub/main.go`, `surveillance.go` -- câblage ; `distant.go` pour le modèle d'un réglage facultatif.
- `composants/hub/internal/integration` -- harnais ; `tests/bruno` ; `tests/parcours.sh` ; `deploy/pi/docker-compose{,.e2e}.yml` ; `cmd/nestor-ia-sim` -- faux services.
- `composants/app` -- `app/_layout.tsx`, `alertes.tsx`, `reglages.tsx`, `src/donnees/maison.tsx` (`requete`), `app.config.ts` ; `.github/workflows/application.yml`.

## Tasks & Acceptance

**Execution, étape 1 (PR AWS) :**
- [ ] `deploy/aws/distant.yaml` -- sujet SNS, abonnements par courriel, alarme sur `Ping.Success + PublishIn.Success` à 0 pendant 15 minutes (AD-49).
- [ ] `deploy/aws/amorce.yaml`, `.github/workflows/hub.yml` -- droits `cloudwatch` et `sns` bornés à `nestor-ia-*` ; second courriel facultatif.
- [ ] documentation de déploiement.

**Execution, étape 2 (PR hub et application) :**
- [ ] `composants/hub/internal/notifications/` -- client Firebase, tri, envoi, `/donnees/notifications.json`, mesure et alerte (AD-41 à AD-46, AD-50), tests.
- [ ] `internal/api`, `openapi.yaml`, Bruno, intégration, Playwright -- trois routes `admin`, ouvertes à distance.
- [ ] `cmd/` -- variable `NESTOR_IA_NOTIFICATIONS_CLE`, faux Firebase dans `nestor-ia-sim`, pile e2e.
- [ ] `composants/app` -- permission après une carte, inscription, Réglages, appui qui ouvre l'alerte, `google-services.json` à la construction (AD-47).
- [ ] documentation, `architecture-hub`, `erd-modele`, `architecture-globale`, graphify.

**Acceptance Criteria:** les lignes de la table « Verification » de la fiche 5 vérifiables sans téléphone ni AWS.

## Implementation Notes

## Plan Change Log

## Review Triage Log

## Design Notes

- L'envoi est une réconciliation périodique entre le registre des alertes et ce qui a déjà été envoyé : redémarrage, rattrapage et reprise après échec sont le même chemin. La 3.3 n'aura qu'à ajouter le nombre de rappels à la clé.
- Un téléphone qui s'inscrit ne reçoit pas les alertes déjà ouvertes.

## Verification

**Commands:**
- `cd composants/hub && go vet ./... && go test ./...` -- vert
- `cd composants/cloud && go test ./...` -- vert
- `cd composants/app && npm run types && npm test && npm run web` -- vert
