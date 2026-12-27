---
title: 'Appairer son téléphone depuis l’application'
type: feature
ticket: '4'
created: '2026-12-26'
status: built
baseline_revision: '94723ef799fb7b6b2d327687110230f5eabcd334'
route: full
route_source: auto
risk: high
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context:
  - '_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md'
  - '_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md'
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E06-REQ-26, E06-REQ-36, E06-REQ-37, E06-REQ-27 (liste seulement), INV-1, INV-3

**Problem:** Le hub sait appairer un téléphone et associer un compte Google (story 5.4), mais l'application n'a aucun écran pour le faire et parle toujours en HTTP avec un accès provisoire.

**Approach:** Écran « Ajouter un téléphone » (web et tablette, administrateur), scan et échange du code en HTTPS dans l'APK avec l'autorité de la maison embarquée, renouvellement quotidien, puis proposition d'associer Google.

Demande de VinZ & Caro (2026-12-26, « oui ») : construire les écrans et la nouvelle application.

## Boundaries & Constraints

**Always:** INV-1, INV-3. L'autorité n'est admise que pour l'adresse du hub (AD-53). Le jeton du téléphone ne part qu'en HTTPS (AD-51). L'accès provisoire et le HTTP continuent de marcher (AD-54). L'APK se construit sans `NESTOR_IA_AUTORITE`, sans appairage.

**Never:** révoquer un téléphone (story 5.5) ; fermer le port 8080 (étape 4) ; appairer la tablette ou le site en HTTPS (E06 story 3, étape C) ; changer l'API du hub ou AWS.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E06-REQ-36 | Ajouter un téléphone | Administrateur, web, choisit un profil | QR « nestor-ia:2:<code> » et temps restant ; « Téléphone ajouté » quand il est relié | Code expiré : « Nouveau code » |
| E06-REQ-26 | Scan du code 2 | APK avec autorité, Wi-Fi | Échange en HTTPS, jeton gardé, maison pilotée en HTTPS | Code refusé, hors Wi-Fi, certificat refusé : phrase |
| E06-REQ-26 | Code 2 sans autorité | APK sans `NESTOR_IA_AUTORITE` | Rien n'est envoyé | Phrase : application à reconstruire |
| INV-3 | Jeton refusé | 401 en HTTPS | Accès effacé, retour à « Relier » | — |
| E06-REQ-37 | Associer Google | Téléphone appairé, sur le Wi-Fi | Ticket, connexion Google, ticket présenté par AWS, jeton renouvelé ; « Plus tard » possible | Refus : l'accès à la maison reste |
| E06-REQ-27 | Liste | Administrateur, web | Téléphones reliés et attendus, sans code | — |

</frozen-after-approval>

## Code Map

- `composants/app/src/domaine/acces.ts` -- `lireCode` (préfixe 1), `estLeHub`, `choisirVoie` ; y ajouter préfixe 2 et lecture du type de jeton (`typ: telephone`).
- `composants/app/src/donnees/{maison.tsx,reseau.ts}` -- base locale (`HUB`), `relier`, `requete` ; base HTTPS pour un jeton de téléphone.
- `composants/app/plugins/reseau-hub.js`, `.github/workflows/application.yml` -- autorité dans la configuration réseau d'Android.
- `composants/app/src/ui/{Connexion,Invites}.tsx`, `app/reglages.tsx` -- scan, QR code (`QRCode` à partager), réglages.
- `composants/hub/internal/api/openapi.yaml` -- routes déjà livrées, à ne pas changer.
- `tests/playwright/tests/` -- parcours de la version web.

## Tasks & Acceptance

**Execution:**
- [x] `composants/app/plugins/reseau-hub.js`, `application.yml` -- autorité de `NESTOR_IA_AUTORITE` admise pour le seul hub ; `EXPO_PUBLIC_HUB_HTTPS_URL` (port 8443) si elle est là.
- [x] `src/domaine/appairage.ts` + tests -- préfixes 1 et 2, type de jeton, temps restant, phrases.
- [x] `src/donnees/{reseau,maison}` -- base selon le type de jeton, échange, renouvellement une fois par jour, association.
- [x] `src/ui/QRCode.tsx`, `src/ui/Telephones.tsx`, `app/reglages.tsx` -- ajouter un téléphone, liste, associer Google.
- [x] `src/ui/Connexion.tsx` -- scan du code 2, proposition Google avec « Plus tard ».
- [x] `tests/playwright/tests/application-telephones.spec.ts` -- ajouter un téléphone de bout en bout.
- [ ] Documentation : README de l'application, `tickets.toml` (périmètre), wiki.

**Acceptance Criteria:**
- E06-REQ-26: WHEN le code est échangé, l'application shall n'envoyer le jeton du téléphone qu'en HTTPS.
- E06-REQ-36: WHEN un utilisateur non administrateur ouvre Réglages, l'application shall ne pas proposer d'ajouter un téléphone.
- INV-1: WHERE l'application est sans autorité, l'application shall garder l'accès provisoire inchangé.

## Implementation Notes

- Reste : le wiki (à préparer et pousser par VinZ), puis la preuve sur un vrai téléphone avec l'APK de la PR (autorité admise pour une adresse IP, association Google, groupe présent dans le jeton renouvelé).
- Ajout au plan : « Appairer ce téléphone » dans Réglages, sans quoi un téléphone déjà à l'accès provisoire ne pourrait pas scanner de code.
- Le renouvellement quotidien et l'association ne sont joués par aucun parcours : ils demandent l'APK.
- La demande automatique d'un code pour soi (E05 AD-50, téléphone déjà connecté avec Google) n'est pas construite : hors de ce plan.

## Plan Change Log

## Review Triage Log

Passe 1 (quick, ecart-conception) : 0 haut, 2 moyens, 1 bas, 0 faux.

- moyen, patch : notifications inscrites sous un UUID aléatoire ; l'identifiant au registre est repris (AD-60).
- moyen, patch : « compte déjà rattaché » gardait la session d'une autre personne ; gardée seulement pour la même personne (AD-55).
- bas, patch : la ligne S4 de l'epic ne suivait pas le périmètre réduit ; S11 ajoutée.

## Vérification de conception

Aucun écart de conception : aucun fichier de `composants/hub/`, `config/` ou `deploy/` n'est modifié, les diagrammes du hub et du modèle restent exacts.

## Design Notes

Le type de jeton se lit dans le jeton lui-même (`typ`), sans réglage de plus. La liste est en lecture seule tant que la 5.5 n'est pas construite (périmètre réduit du ticket 4). À prouver sur un vrai téléphone, avec l'APK de la PR : Android admet l'autorité privée pour une adresse IP (AD-53).

## Verification

**Commands:**
- `cd composants/app && npm run types && npm test && npm run web` -- tout passe
- CI de la PR : APK construit, parcours Playwright au vert
