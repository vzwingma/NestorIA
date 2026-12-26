---
title: 'Voir et piloter la maison depuis son téléphone, sur le Wi-Fi'
type: feature
ticket: '1'
created: '2026-12-23'
status: done
baseline_revision: '37f376ee286ee9abc1f3e49c443ccab2f69a2947'
route: 'full'
route_source: 'auto'
risk: 'medium'
review: 'none'
review_source: ''
lenses_ran: []
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/tickets/story-voir-et-piloter-la-maison-sur-le-wifi.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/DESIGN.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E06-REQ-01 à E06-REQ-18, E06-REQ-35, E06-REQ-40, E06-REQ-43 à E06-REQ-45, INV-1, INV-3, INV-6, OKR-3, OKR-4

**Problem:** La maison ne se pilote que par l'application actuelle, liée à Domoticz.

**Approach:** Construire la conception validée (fiche 6.1, AD-1 à AD-14, ADR-0014), en deux lots et deux PR : le hub d'abord, l'application ensuite.

## Boundaries & Constraints

**Always:** INV-1, INV-3, INV-6. Les exigences, cas de vérification et décisions de la fiche et de l'arch-epic s'appliquent tels quels. Dépôt public : ni nom ni courriel dans `config/profils.yaml`.

**Never:** changer les routes et réponses actuelles (ajouts seulement) ; accès distant, version web publiée, appairage, notifications, chauffage, scénarios (stories 3 à 8).

</frozen-after-approval>

## Code Map

- `composants/hub/internal/config/config.go` -- chargement ; `lire` refuse les champs inconnus ; `supervision.go` en modèle de fichier à part.
- `composants/hub/internal/modele/modele.go` -- `Piece`.
- `composants/hub/internal/api/{api,surveillance}.go`, `openapi.yaml` -- routes ; `internal/integration/contrat_test.go` exige OpenAPI et Bruno par route.
- `composants/hub/cmd/nestor-ia-hub/main.go` -- `emettreJeton`, `api.Serveur`.

## Tasks & Acceptance

**Execution:**
- [x] `composants/hub` -- lot 1 : `jeton emettre --qr`, `plan` des pièces, `profils.yaml` et `GET /api/v1/profil`, `gravite`, `GET /api/v1/hub`, contrat, Bruno, tests -- AD-5, AD-10 à AD-13.
- [x] `config/`, `tests/config/`, `docs/hub/`, `erd-modele` -- lot 1 : valeurs et documentation.
- [x] `composants/app/` -- lot 2 : application Expo, tests unitaires et Playwright, CI, APK par EAS -- AD-1 à AD-9, AD-14.

**Acceptance Criteria:**
- Les lignes du tableau « Verification » de la fiche 6.1.

## Implementation Notes

- 23/12/2026 : APK construit par Gradle dans GitHub Actions au lieu d'EAS (AD-9 révisé, demande de VinZ & Caro).
- Lot 1 (hub), 23/12/2026 : bibliothèque QR `rsc.io/qr` 0.2.0, sans dépendance. `profils.yaml` livré avec `adulte-v` (jaune) et `adulte-c` (bleu) : le `--sujet` du jeton doit reprendre ces valeurs. `profils.yaml` est lu avant `phases.yaml`.

- Lot 2 (application), 23/12/2026 : dans la même PR que le lot 1. Vérifié : `tsc`, tests de la logique, export web, 8 parcours Playwright contre la maison simulée, `expo prebuild` (manifeste et configuration réseau relus).
- Écarts mineurs : icônes par `@expo/vector-icons` (pas `react-native-svg`) ; pas de tuile de thermostat (story 6).
- Pas encore vérifié : APK jamais construit, donc ni scan, ni Keystore, ni accès au réseau local, ni changement d'icône sur les Samsung (AD-14, prévu « au début du build »), ni délai OKR-3. Les relecteurs de `bmad-build` (sous-agents) n'ont pas été lancés.

## Plan Change Log

- 2026-12-26 : passée à « done » par VinZ & Caro après leurs essais sur téléphone, tablette et ordinateur. Les mesures chiffrées de recette (E06-REQ-18, 100 commandes) n'ont pas été relevées.

## Review Triage Log

## Vérification de conception

- Lot 1 : Archify sur `architecture-hub`, avant et après : 0 erreur, 2 avertissements, 33 constats ; mêmes arêtes non déclarées et mêmes 6 modules non cartographiés, aucun écart nouveau.
- Modèle de données : `erd-modele` complété avec `plan`, `profil` et `gravite`, comme validé par l'arch-epic.

## Verification

**Commands:**
- `cd composants/hub && go test ./... && go vet ./...` -- expected: vert
- `cd composants/hub && go run ./cmd/nestor-ia-hub config verifier --config ../../config` -- expected: valide
