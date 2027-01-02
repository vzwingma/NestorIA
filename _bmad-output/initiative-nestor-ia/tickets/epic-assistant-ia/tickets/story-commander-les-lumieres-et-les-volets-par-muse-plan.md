---
title: 'Commander les lumières et les volets par Muse'
type: feature
ticket: '5'
created: '2027-01-02'
status: done
baseline_revision: 'b610ed6'
route: 'full'
route_source: 'auto'
risk: 'high'
review: 'quick'
review_source: 'auto'
lenses_ran: ['quick', 'ecart-conception']
review_loop_iteration: 0
context:
  - '_bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/tickets/story-commander-les-lumieres-et-les-volets-par-muse.md'
  - '_bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/arch-epic-commandes-muse/arch-epic-commandes-muse.md'
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E09-REQ-21 à E09-REQ-27, INV-3, INV-4, INV-5, INV-6, OKR-6

**Problem:** Muse lit la maison, mais VinZ & Caro doivent ouvrir NestorIA pour agir.

**Approach:** Un droit par famille. Les lumières partent tout de suite ; les volets attendent un code notifié sur le téléphone et tapé dans Muse (conception E09 AD-25 à AD-32, validée le 02/01/2027).

## Boundaries & Constraints

**Always:** le hub vérifie la cible et le droit ; il passe par `commandes` ; chaque cas est au journal et chaque action est annoncée aux deux adultes.

**Never:** le code dans une réponse, le journal ou les logs ; prise, chauffage, mode, scénario ou invité ; APK.

</frozen-after-approval>

## Code Map

- `composants/hub/internal/api/assistant.go` -- droits, rythme, demandes de volets, code, annonces
- `composants/hub/internal/api/distant.go` -- routes ouvertes à l'assistant, canal et nature `ia`
- `composants/hub/internal/distant/` -- champ `droits`, admis par le seul sujet de l'assistant
- `composants/hub/internal/notifications/notifications.go` -- `Annoncer`, envoi immédiat hors alertes
- `composants/cloud/internal/muse/commandes.go` -- outils de commande selon les droits du jeton
- `deploy/aws/distant.yaml`, `.github/workflows/hub.yml` -- scopes et interrupteur

## Tasks & Acceptance

**Execution:**
- [x] Hub : droits, lumières, volets avec code, annonces, tests
- [x] OpenAPI, Bruno, intégration, Playwright, `docs/hub/api.md`
- [x] Version du hub vérifiée sur le Pi avant la fusion AWS
- [x] AWS : droits Cognito, outils de Muse, interrupteur `NESTOR_IA_MUSE_COMMANDES`
- [x] Activation par VinZ & Caro, puis essai réel

## Implementation Notes

- La demande garde la valeur reçue et repasse par `Controler` à l'exécution : un journal plein entre-temps arrête la commande.
- Une demande de volets compte dans les 20 commandes par 10 minutes ; sa confirmation, non.
- Le code et le résultat ont la même étiquette : sur le téléphone, le second remplace le premier.

## Vérification de conception

- Archify sur `composants/hub` : 0 arête non déclarée, aucun module ajouté (8 modules non cartographiés, tous antérieurs).
- `erd-modele` : inchangé, les demandes ne sont pas enregistrées.
- `docs/graphify/` mis à jour.

## Verification

- `go vet ./...`, `go test ./...` et `go test -race` (api, distant, intégration, notifications) dans `composants/hub`.
- `npm run types` et `npm test` dans `composants/app`.
- En réel, le 02/01/2027 : VinZ & Caro confirment que les volets bougent avec le code reçu sur le téléphone (PR 230 et 232).
