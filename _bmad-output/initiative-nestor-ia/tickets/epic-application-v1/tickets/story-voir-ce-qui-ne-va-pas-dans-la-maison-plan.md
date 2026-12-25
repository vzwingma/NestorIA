---
title: 'Onglet État, lot 1 : la vue Maison'
type: feature
ticket: '2'
created: '2026-12-25'
status: built
baseline_revision: '684e47faa54b0531466f5760849fa25c30bc35af'
route: full
route_source: auto
risk: low
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context: [_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md]
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E06-REQ-19, E06-REQ-47, E06-REQ-48, E06-REQ-50 ; INV-3 ; OKR-5

**Problem:** l'application ne dit pas d'un coup d'œil où se trouve une panne ni ce qui marche encore.

**Approach:** un onglet « État » avec la vue Maison seule, sur tous les appareils : bilan, plan coloré par l'état de chaque pièce, « Ce qui ne va pas » ou le détail de la pièce touchée, Player Freebox. Application seulement (lot 1 d'AD-28).

## Boundaries & Constraints

**Always:** INV-3 ; état d'un équipement dans l'ordre d'AD-22 ; messages et heures des alertes du hub, aucun seuil dans l'application ; une passerelle injoignable compte une fois (AD-23) ; aucune commande de la maison.

**Never:** vues Technique, Zigbee, Configuration ni boutons de vue (lot 2) ; hub, `openapi.yaml`, `config/` ou AWS modifiés ; renommage « Bébé » → « A » (autre PR) ; changement de l'accueil.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E06-REQ-47 | Bilan | 1 alerte erreur, 1 alerte « alerte » | « 1 panne, 1 point à surveiller » ; sinon « Tout va bien » | Alerte sans cible ou sur NAS/Pi : non comptée ici |
| E06-REQ-19 | Sans alerte | prise `injoignable` | « Injoignable, pas encore d'alerte », panne | — |
| E06-REQ-19 | Coupée au mur | lumière coupée, injoignable | « Coupée au mur », non comptée | — |
| E06-REQ-19 | Jamais lu | disponibilité `inconnue` | « Pas encore de nouvelles » | — |
| E06-REQ-19 | Player | `normale` / `injoignable` / sans `etat` | « Répond » / « Éteint ou en veille » / « Pas encore de nouvelles » | Freebox injoignable : « Sans nouvelles » |
| E06-REQ-48 | deCONZ arrêté | mesure `deconz` injoignable | Une panne, équipements « Sans nouvelles », volets normaux | Mosquitto injoignable : de même pour zigbee2mqtt |
| E06-REQ-19 | Cible inconnue | alerte sur un équipement absent | Listée dans « Ce qui ne va pas », comptée | — |
| E06-REQ-19 | Mesures illisibles | `/mesures-techniques` en échec | Plan et alertes affichés ; Player « Pas encore lu » | Pas de message d'erreur |

</frozen-after-approval>

## Code Map

- `composants/app/src/domaine/affichage.ts` -- `pluriel`, `jourEtHeure`, `estLumiere` à réutiliser.
- `composants/app/src/domaine/types.ts` -- types tirés de `schema.d.ts` ; ajouter `MesureTechnique`.
- `composants/app/src/donnees/maison.tsx` -- `useMaison` : `maison`, `coupees`, `injoignable`, `voie`, `periode`, `lireResolues` (modèle d'une lecture exposée), `relire`.
- `composants/app/app/alertes.tsx` -- lecture à l'écran seulement (`useIsFocused` + `useQuery`).
- `composants/app/app/index.tsx` -- `PanneauInjoignable` et voile à partager ; disposition large `gauche`/`panneau`.
- `composants/app/src/ui/Plan.tsx` -- disposition des pièces et contour ; accueil inchangé.
- `composants/app/app/_layout.tsx` -- `ONGLETS` : « État » après Alertes (AD-57).
- `tests/playwright/tests/application-web.spec.ts` -- `relier`, `onglet`, `page.route`.

## Tasks & Acceptance

**Execution:**
- [x] `composants/app/src/domaine/etat.ts` -- état par équipement et par pièce, regroupement par passerelle, bilan, Player -- logique sans React
- [x] `composants/app/tests/etat.test.ts` -- cas de la matrice
- [x] `composants/app/src/donnees/maison.tsx` -- `lireMesures`
- [x] `composants/app/src/ui/Plan.tsx` -- disposition réutilisable
- [x] `composants/app/src/ui/Injoignable.tsx` -- panneau sorti de l'accueil
- [x] `composants/app/app/etat.tsx`, `_layout.tsx` -- l'écran et l'onglet ; mesures toutes les 30 s au moins, à l'écran seulement
- [x] `tests/playwright/tests/application-web.spec.ts` -- parcours État
- [x] `composants/app/README.md`, `docs/graphify/` -- à jour

**Acceptance Criteria:**
- E06-REQ-19: WHEN l'administrateur touche une pièce du plan, l'application shall lister ses équipements avec leur état.
- E06-REQ-50: l'application shall ne montrer aucun bouton de vue et n'appeler ni `/supervision/zigbee/maillage` ni `/configuration`.
- INV-3: WHILE la maison est injoignable, l'application shall griser la vue et écrire la raison, comme l'accueil.

## Implementation Notes

## Plan Change Log

## Review Triage Log

Revue « quick » du 25/12/2026 : 0 high, 3 medium, 1 low, 0 false, 0 maybe-false.

| Constat | Verdict | Suite |
| --- | --- | --- |
| Mosquitto arrêté compté deux fois, le hub publiant aussi `zigbee2mqtt` injoignable | medium | Corrigé, test complété |
| Mesures perdues quand la maison devient injoignable (clé de lecture par voie) | medium | Corrigé : une seule clé |
| « Coupée au mur » absent du détail quand une alerte est ouverte | low | Corrigé, testé |
| Pièce sans aucune nouvelle annoncée « Tout va bien » | medium | Corrigé, testé |

## Vérification de conception

- Diff sans `composants/hub` ni `config/` : aucune arête ni aucun module nouveau, aucun écart avec le modèle de données ; contrôle Archify du hub sans objet.
- Graphe : `Disposition` appelé par `Plan` et `EcranEtat`, `PanneauInjoignable` par les deux écrans ; aucun autre appelant.
- aucun écart de conception.

## Verification

**Commands:**
- `cd composants/app && npm run types && npm test && npm run web` -- expected: sans erreur
- CI : pile Docker sans internet (Playwright) -- expected: verte

**Manual checks:**
- Captures de la version web (téléphone et écran large) comparées aux maquettes.
