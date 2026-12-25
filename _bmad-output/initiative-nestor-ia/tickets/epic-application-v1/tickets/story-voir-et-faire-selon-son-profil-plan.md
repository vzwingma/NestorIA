---
title: 'Trois profils : administrateur, utilisateur, invité'
type: feature
ticket: '9'
created: '2026-12-25'
status: built
baseline_revision: '13b0a45'
route: full
route_source: auto
risk: medium
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context: [_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md, docs/architecture/adr/0021-role-porte-par-le-profil.md, docs/hub/api.md, docs/hub/modele-donnees.md]
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E06-REQ-87 à E06-REQ-94 ; INV-3, INV-6 ; OKR-4. Conception validée par VinZ & Caro (carte du 25/12/2026, PR 143).

**Problem:** toute personne admise est administrateur, à la maison comme à distance.

**Approach:** le rôle vient de `config/profils.yaml` ; le hub l'applique à chaque requête, route par route ; l'application ne montre que ce que le rôle permet.

## Boundaries & Constraints

**Always:** E06 AD-61 à AD-66. Rôle appliqué : le plus bas du jeton et du profil ; sans profil, invité. Rôle minimal déclaré dans la table des routes et dans `openapi.yaml`.

**Never:** toucher à AWS ou aux accès déjà installés ; changer la liste des routes ouvertes à distance ; lien temporaire d'invité (E07) ; changer un rôle depuis l'application.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E06-REQ-87 | Rôle appliqué | Jeton `admin`, profil `utilisateur` ; jeton `invite`, profil `administrateur` | Utilisateur ; invité | |
| E06-REQ-88 | Sans profil | Sujet absent du fichier | Invité, `GET /profil` ne rend que `role` | |
| E06-REQ-89, 92 | Route réservée | Rôle plus bas, en local et à distance | Rien n'est exécuté | 403 `role_insuffisant` ; écriture au journal, lecture dans les logs |
| E06-REQ-93 | Alertes d'un invité | Alerte ouverte ; téléphone inscrit avant de devenir invité | `alertes` vide dans `/maison` ; aucun envoi | |
| E06-REQ-94 | Rôle pas encore lu ou inconnu | Première ouverture, hub ancien | Écrans d'un invité | |
| AD-61 | Fichier faux | Absent, rôle absent ou inconnu, aucun administrateur | Le hub ne démarre pas | Fichier et ligne |

</frozen-after-approval>

## Code Map

- `composants/hub/internal/modele/modele.go` -- `Role`, `PlusBas`, `Profils.De`.
- `composants/hub/internal/api/api.go` -- table des routes, `RoleApplique`, `reserver` ; `distant.go`, `maison.go`.
- `composants/hub/internal/config/profils.go` -- lecture et contrôle du rôle.
- `composants/hub/internal/{distant,notifications}` -- rôle au journal ; téléphones admis.
- `composants/app/src/domaine/role.ts` -- règles d'affichage ; `src/donnees/maison.tsx` -- rôle lu et gardé.

## Tasks & Acceptance

**Execution:**
- [x] `composants/hub/internal/{modele,config,jeton,api,distant,notifications}`, `cmd/nestor-ia-hub` -- rôle du profil, contrôle unique, `openapi.yaml`.
- [x] `config/profils.yaml`, `tests/config/profils.yaml` -- rôles.
- [x] `composants/app/` -- écrans selon le rôle ; une seule lecture `/maison` sur les deux voies.
- [x] `tests/` -- trois accès dans `parcours.sh`, `application-profils.spec.ts`, Bruno.
- [x] `docs/hub/`, `docs/exploitation/deploiement.md`, README, `erd-modele/candidate.json`, exigences E03 et PRD, graphe.

**Acceptance Criteria:**
- E06-REQ-94: WHEN un invité ouvre l'application, the application shall n'envoyer aucune requête que le hub refuse.

## Implementation Notes

En local, l'accueil lisait cinq routes, dont `/alertes`, et la carte Zigbee toutes les 30 s pour trouver les lampes coupées au mur. Ces deux routes sont fermées à l'invité : l'application lit maintenant `/maison`, comme à distance.

## Plan Change Log

## Review Triage Log

| Constat | Verdict | Preuve et suite |
|---|---|---|
| Un téléphone inscrit avant de devenir invité recevait encore les alertes | medium | filtre à l'envoi, `TestInviteNeRecoitRien` |
| Un rôle gardé survivait à un changement de compte | medium | effacé avec l'accès ou à la déconnexion |
| Ancien APK d'un utilisateur : lampe coupée au mur dite injoignable, lectures Zigbee refusées dans les logs | low | accepté jusqu'au nouvel APK |

## Vérification de conception

Graphe reconstruit. Archify, comparé à `13b0a45` : 0 erreur, aucune arête nouvelle entre modules, 7 écarts hors diagramme identiques avant et après : aucun écart de conception nouveau. Une remarque d'information de plus : complexité de `chargerProfils`.
Modèle de données : attribut `role` du profil reporté dans `erd-modele/candidate.json` et `docs/hub/modele-donnees.md`, comme prévu par la conception.

## Verification

**Commands:**
- `cd composants/hub && go test -race ./...` -- tout passe
- `cd composants/hub && go run ./cmd/nestor-ia-hub config verifier --config ../../config` -- valide
- `cd composants/app && npm run api && npm run types && npm test && npm run web` -- sans erreur
- Pile de bout en bout sans internet (`docs/exploitation/deploiement.md`) -- intégration, Bruno et Playwright passent

**Manual checks:**
- Sur le Pi : configuration lue sur la tablette par l'administrateur ; accès d'invité essayé sur un téléphone.
