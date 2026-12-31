---
title: 'Voir la configuration du hub en images'
type: feature
ticket: '13'
created: '2026-12-31'
status: built
baseline_revision: '110899a506fda7a9cca91cf77ace9bb72b915dd0'
route: full
route_source: auto
risk: low
review: quick
review_source: auto
lenses_ran: []
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/tickets/story-voir-la-configuration-du-hub-en-images.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E06-REQ-121, E06-REQ-122, E06-REQ-123, E06-REQ-124, E06-REQ-125, INV-3, OKR-4

**Problem:** L'écran « Configuration du hub » montre des fichiers YAML bruts.

**Approach:** L'application lit le YAML reçu et dessine chaque élément (E06 AD-99 à AD-102) ; « Fichier » garde le texte.

## Boundaries & Constraints

**Always:** INV-3 ; noms, jamais d'UUID à l'écran ; aucun réglage caché sans message ; commentaires YAML jamais interprétés.

**Never:** modifier hub, API ou `config/` ; modifier la configuration ; montrer l'état actuel des équipements ; changer qui voit l'écran.

</frozen-after-approval>

## Code Map

- `composants/app/src/ui/Configuration.tsx` -- écran actuel (liste et texte), à étendre
- `composants/app/src/domaine/scenarios.ts` -- phrases de conditions et de phases, à réutiliser
- `composants/app/src/ui/Plan.tsx` -- `Disposition`, plan de l'appartement, à réutiliser
- `composants/app/src/theme.ts` -- couleurs `c`, `phases`, `accents`
- `tests/playwright/tests/application-web.spec.ts` -- parcours « configuration » (deux tests)

## Tasks & Acceptance

**Execution:**
- [x] `composants/app/package.json` -- ajouter `yaml`
- [x] `composants/app/src/domaine/configuration.ts` -- lecture, contrôle des champs, textes
- [x] `composants/app/src/ui/configuration/` -- les neuf dessins
- [x] `composants/app/src/ui/Configuration.tsx` -- « Visuel / Fichier », messages
- [x] `composants/app/tests/configuration.test.ts` -- fichiers réels, inconnus, cassés, masqués
- [x] `tests/playwright/tests/application-web.spec.ts` -- neuf éléments et « Fichier »

**Acceptance Criteria:** ceux de la fiche (tableau Verification).

## Implementation Notes

- Construit sans sous-agent. Plan approuvé par VinZ & Caro avec la conception (carte « Valider et construire » du 31/12).
- `tickets.py find` échoue sur un doublon de plans de la story 2, antérieur : plan posé à la main.

## Plan Change Log

- 2026-12-31 : AD-100 et AD-101 précisées, sans effet sur les écrans validés : les places `plan` des équipements ne sont pas dessinées ; le tarif utilise `react-native-svg` et non le composant `Graphe`.

## Review Triage Log

- 2026-12-31, relecture par l'auteur (aucun relecteur séparé). 2 défauts moyens corrigés : `rejeu` des scénarios non dessiné ; condition « pendant telle phase » cachée dans la grille.

## Verification

- 2026-12-31 : `npm run types`, `npm test` et `npm run web` réussis ; deux parcours Playwright de la configuration réussis contre un hub local ; les neuf écrans relus sur captures. Le reste des parcours : CI.

**Commands:**
- `cd composants/app && npm run types && npm test && npm run web` -- expected: sans erreur

## Vérification de conception

Application seule : aucun fichier du hub modifié, `architecture-hub` et `erd-modele` inchangés. Graphe mis à jour.
