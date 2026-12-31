---
title: 'Présence par les téléphones appairés et adresse Google (hub et accès distant)'
type: feature
ticket: '7'
created: '2026-12-31'
status: 'built'
baseline_revision: '5aa025622b7a570259262d3ed06cc2534e6519ba'
route: full
route_source: auto
risk: high
review: ''
review_source: ''
lenses_ran: []
review_loop_iteration: 0
context:
  - '_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md'
  - 'docs/architecture/adr/0027-presence-par-les-telephones-appaires.md'
  - 'composants/hub/README.md'
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E05-REQ-80, E05-REQ-81, E05-REQ-82, E05-REQ-83, INV-1, INV-3

**Problem:** La présence dépend d'une liste d'adresses MAC saisie dans Portainer, et la liste des téléphones ne montre que l'alias du profil.

**Approach:** Section « Story 7 » de l'arch-epic (AD-80 à AD-84), validée par VinZ & Caro le 28/12/2026. Ce plan ne couvre que la PR 1 : hub et API distante.

## Boundaries & Constraints

**Always:** INV-1, INV-3. Jamais une adresse MAC en clair dans un fichier, l'API, le journal ou les logs ; jamais un courriel dans le journal ou les logs. Une route = OpenAPI + Bruno + test d'intégration + Playwright.

**Never:** l'application (PR 2, nouvel APK) ; la révocation (story 5) ; le pare-feu ou la pile d'amorçage AWS ; un secours par variable.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E05-REQ-80 | Téléphone relié | Profil adulte | Compté dans la présence | Tablette, attendu, expiré, révoqué : non comptés |
| E05-REQ-81 | Échange, puis requête locale HTTPS d'un téléphone | IP connue de la Freebox | Empreinte HMAC gardée ; relue au plus une fois par jour, à chaque requête tant qu'aucune n'est connue (au plus une tentative par minute) | IP inconnue ou Freebox injoignable : l'échange réussit, ligne de log sans adresse |
| E05-REQ-82 | Un profil adulte sans téléphone reconnu | Aucun téléphone en Wi-Fi | « inconnue » | Un téléphone en Wi-Fi ou un invité présent : « présents » |
| E05-REQ-82 | Tous les adultes reconnus | Aucun en Wi-Fi, deux relevés | « absents » | — |
| E05-REQ-83 | PUT /api/v1/profil/courriel | Personne connectée, local ou distant | Gardé par personne ; rendu par GET /appareils et GET /profils à l'administrateur seulement | Invité refusé ; adresse mal formée ou plus de 254 caractères : 400 |

</frozen-after-approval>

## Code Map

- `composants/hub/internal/presence/presence.go` -- `Options.Telephones` (liste fixe), `presenter` : à remplacer par une source appelée à chaque relevé (empreintes comptées, et tous les adultes reconnus ou non).
- `composants/hub/cmd/nestor-ia-hub/surveillance.go` -- `lireTelephones`, `NESTOR_IA_TELEPHONES` à retirer ; la clé `fbx.cle` (NESTOR_IA_CHIFFREMENT_CLE) sert à dériver la clé HMAC.
- `composants/hub/cmd/nestor-ia-hub/appareils.go`, `internal/appareils/{appareils,comptes}.go` -- registre ; empreinte et date du relevé dans `appareils.json`, courriels par sujet dans `comptes.json` (les deux à sauvegarder : vérifier `sauvegarde/archive.go`).
- `composants/hub/internal/freebox/{client.go,faux/}` -- `lan/browser/pub/` : ajouter `l2ident` {id, type} et `l3connectivities` [{addr, af}] ; la fausse Freebox aussi.
- `composants/hub/internal/api/{api.go,appareils.go,distant.go,openapi.yaml}` -- routes ; `x-distante: true` pour la nouvelle route ; `tests/bruno/`, `composants/hub/README.md`.
- `composants/cloud/` (contrat distant, API distante), `deploy/pi/docker-compose.yml`, `docker-compose.e2e.yml`, `tests/playwright/` -- relais, variable à retirer.
- `docs/hub/api.md`, `docs/hub/modele-donnees.md`, `docs/exploitation/deploiement.md`.
- `config/profils.yaml` -- profil `tablette` (sujet « tablette ») ; les autres sont adultes.

## Tasks & Acceptance

**Execution:**
- [x] Freebox : adresses IP et MAC des hôtes, fausse Freebox comprise
- [x] Registre : empreinte, courriel, sauvegarde
- [x] Présence : téléphones tirés du registre, règle « inconnue » (AD-82)
- [x] API, contrat distant, Bruno, tests unitaires et d'intégration, Playwright
- [x] Retrait de la variable et documentation

**Acceptance Criteria:**
- E05-REQ-81: WHEN le hub écrit un fichier ou une ligne de log, the system shall n'y mettre aucune adresse MAC.
- E05-REQ-82: WHEN aucun téléphone n'est reconnu, the system shall garder la présence « inconnue ».

## Implementation Notes

- Registre : `internal/appareils/presence.go` (empreinte, relevé à part, téléphones comptés). Courriels : entrées `{sujet, courriel}` dans la liste de `comptes.json`, qui reste lisible par le hub précédent (retour arrière).
- `appareils.json` reste hors de la sauvegarde, comme depuis la story 4 (AD-51) : après une restauration, les téléphones s'appairent de nouveau.
- Tout appareil relié d'un adulte compte, hors tablette : le registre n'a pas de type d'appareil (AD-80).
- AD-81 prouvé le 31/12/2026 : le journal du Pi montre l'adresse Wi-Fi des deux téléphones, et non celle du pont Docker.
- Vérifié le 31/12/2026 : `go test ./...` et `go vet` (hub), `-race` sur les paquets touchés, tests `cloud`, `config verifier`, types et tests de l'application. Pile Docker e2e non lancée (pas de démon) ; parcours appairage et courriel rejoués contre un hub local, horloge simulée.

## Vérification de conception

- `archify code-analysis check` sur `architecture-hub` : 0 erreur, 0 arête non déclarée, 7 modules non cartographiés (`cmd/nestor-ia-hub`, faux et simulateur). La comparaison à la révision de base n'est pas exploitable (copie extraite sans correspondance des composants).
- Écart avec `docs/.archify/erd-modele/candidate.json` : `appareil.empreinte`, `appareil.releveLe` et le courriel par personne n'y figurent pas. Diagramme non modifié : REPLAN avec Sofia et validation de VinZ & Caro d'abord.

## Partie application (PR 2, AD-84)

- L'application connectée à Google déclare son adresse au hub (`src/donnees/maison.tsx`).
- La liste des téléphones et le choix du profil montrent l'adresse, sinon l'alias.
- Réglages, Téléphones : les adultes sans téléphone reconnu sont nommés (la tablette est reconnue à son alias `tablette`).
- Livrée par le nouvel APK et la version web ; rien à changer sur le hub.

## Plan Change Log

- Secours, écart temporaire avec AD-80 : `NESTOR_IA_TELEPHONES`, si elle est déclarée, remplace les téléphones appairés, le temps que ceux-ci soient reconnus.
- **Reste à faire :** une fois les téléphones reconnus, supprimer la variable de Portainer, puis retirer le code du secours (`surveillance.go`, son test, la pile, `deploiement.md`).

## Review Triage Log

Relecture indépendante du 31/12/2026.

- Adresse MAC prise sur une adresse passée : corrigé (adresse active seulement).
- Empreintes d'une ancienne clé encore comptées : corrigé (marque de clé).
- Tablette personnelle ou second appareil d'un adulte compté : accepté, noté ci-dessus.
- Diagramme ERD modifié avant REPLAN : modification retirée.
- Note fausse sur la sauvegarde : corrigée.

## Design Notes

L'adresse IP est prise dans `r.RemoteAddr` d'une requête HTTPS locale. Les noms Wi-Fi des téléphones connectés restent les seuls dans les logs. Clé HMAC : dérivée de la clé de chiffrement avec une étiquette propre, jamais la clé elle-même.

## Verification

**Commands:**
- `cd composants/hub && go test ./... && go vet ./... && go run ./cmd/nestor-ia-hub config verifier --config ../../config`
- `cd composants/cloud && go test ./...`
