---
title: 'Accueillir un invité avec un QR code'
type: feature
ticket: '1'
created: '2026-12-25'
status: done
baseline_revision: 'd73d5d1'
route: full
route_source: auto
risk: high
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context: [_bmad-output/initiative-nestor-ia/tickets/epic-pass-invite/arch-epic-pass-invite/arch-epic-pass-invite.md, docs/architecture/adr/0022-pass-invite-verifie-par-le-cloud-et-le-hub.md, docs/hub/api.md, docs/hub/modele-donnees.md]
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E07-REQ-01 à E07-REQ-11 ; INV-2, INV-3, INV-6, INV-10 ; OKR-4. Conception validée par VinZ & Caro (carte du 25/12/2026, PR 148).

**Problem:** un invité ne peut rien faire sans application ni compte.

**Approach:** un code signé par le hub, affiché en QR code, s'échange une fois contre un pass ; AWS contrôle la signature, le hub décide.

## Boundaries & Constraints

**Always:** E07 AD-1 à AD-7. Le code et le pass ne sont ni gardés par AWS, ni journalisés.

**Never:** compte Google de l'invité (story 2) ; toucher aux accès de la famille, à Cognito ou au portier ; créer un invité depuis l'APK.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E07-REQ-03, 04 | Code | Valable ; réutilisé, périmé, falsifié, remplacé | Pass ; aucun pass | 401 `code_invalide` |
| E07-REQ-05 | Pass | Sur chaque route ; comme jeton d'appareil | Droits du rôle `invite` ; refus | 403, 401 |
| E07-REQ-06, 07 | Fin ou retrait | Requête suivante | Refus, page effacée | 401 `pass_termine` |
| E07-REQ-09 | Signature fausse | Par AWS | Aucun message au hub | 401 |
| E07-REQ-11 | Dernier téléphone parti | Invité présent, puis retiré | Présents, puis Absents | |
| AD-2 | Hub pas à l'heure | Création, code, échange | Rien n'est émis | 503 `horloge_non_synchronisee` |

</frozen-after-approval>

## Code Map

- `composants/hub/internal/invites` -- liste, codes, pass, invité présent ; `internal/jeton` -- types `invitation` et `invite`.
- `composants/hub/internal/api/{invites,distant}.go` -- routes, contrôle du pass ; `internal/distant` -- champ `pass` ; `internal/presence` -- INV-10.
- `composants/cloud/internal/api/invite.go` -- contrôle de signature, clé du hub ; `deploy/aws/distant.yaml` -- routes `/invite/api/v1/`.
- `composants/app/src/{domaine/invites.ts,ui/Invites.tsx,ui/Connexion.tsx,donnees/maison.tsx}` -- QR code, arrivée de l'invité, une colonne.

## Tasks & Acceptance

**Execution:**
- [x] Hub : registre, routes, contrat, présence, sauvegarde.
- [x] API distante et modèle AWS.
- [x] Application web.
- [x] Tests : unitaires, intégration, Bruno, Playwright.
- [x] Documentation, PRD, diagrammes, graphe.

**Acceptance Criteria:**
- E07-REQ-01, 03: WHEN un téléphone inconnu ouvre le lien du QR code, the page shall montrer la maison et commander une lampe.

## Implementation Notes

- L'état n'est pas écrit dans `invites.json` : il se déduit des dates, donc ne peut pas les contredire.
- Sur le Wi-Fi, l'échange demande un jeton d'appareil, comme toute route (INV-3) ; à distance, le code suffit. L'invité passe toujours par AWS.
- Le relais des parcours Playwright transmet le pass sans le contrôler : le contrôle d'AWS est couvert par les tests de `composants/cloud`, celui du hub par le parcours.
- Une dépendance ajoutée à l'application, `qrcode-generator` (MIT, sans dépendance) ; `golang-jwt`, déjà utilisé par le hub, à l'API distante.

## Plan Change Log

## Review Triage Log

Relecture rapide du diff complet, le 25/12/2026.

| Constat | Suite |
|---|---|
| Un ancien invité qui quitte la liste pendant un nouveau code, un échange ou un retrait décalait la réponse vers un autre invité | Corrigé, test `TestOubliNeDecalePas` |
| Un pass réutilisé comme jeton d'appareil, un code comme pass, un ancien code après un nouveau | Refusés, couverts par les tests |

## Vérification de conception

Le 25/12/2026, contre `d73d5d1` : `code-analysis check` sans erreur, 0 cycle, mêmes 7 modules non cartographiés qu'avant (`cmd` et faux services). Module nouveau `invites`, prévu par la conception (AD-1, AD-4), rangé avec les jetons dans `architecture-hub` ; son arête vers `secrets` (écriture atomique) est déclarée. Entité `invite` ajoutée à `erd-modele`. Aucun écart avec la conception validée.

Recette : livrée (PR 151, retouches PR 157), « c'est correct » (VinZ & Caro, 25/12/2026, 22 h 14). L'essai sur iPhone n'est pas confirmé.

## Verification

**Commands:**
- `cd composants/hub && go test -race ./...` et `cd composants/cloud && go test -race ./...` -- tout passe
- `cd composants/app && npm run api && npm run types && npm test && npm run web` -- sans erreur
- Pile de bout en bout sans internet (`docs/exploitation/deploiement.md`) -- intégration, Bruno et Playwright passent

**Manual checks:**
- Sur la vraie maison : un Android et un iPhone scannent chacun leur code et allument une lampe ; le même code, rescanné, est refusé.
- iPhone : l'accès tient-il après 7 jours sans visite ?
