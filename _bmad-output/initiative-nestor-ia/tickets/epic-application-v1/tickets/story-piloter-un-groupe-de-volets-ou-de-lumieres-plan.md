---
title: 'Piloter un groupe de volets ou de lumières'
type: feature
ticket: '12'
created: '2026-12-31'
status: built
baseline_revision: '2a11db7f7a5c3bccbeb0c746d062f3180500a896'
route: full
route_source: auto
risk: low
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context: ['_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md']
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E06-REQ-111, E06-REQ-112, E06-REQ-113, E06-REQ-114, E06-REQ-115, E06-REQ-116, OKR-4, INV-3, INV-6

**Problem:** Une tuile de groupe ne montre qu'une icône, ne dit pas qu'il est mixte et ne se règle pas.

**Approach:** Dans `composants/app` seul : une icône par volet, « Mixte » écrit, un panneau de groupe (conception AD-92 à 95).

## Boundaries & Constraints

**Always:** INV-3, INV-6 : les commandes passent par `commanderGroupe`, la route de groupe du hub.

**Never:** hub, API, configuration ; deviner l'action d'un groupe mixte ; confirmation sur un groupe ; changer « Tout éteindre » et « Fermer les volets ».

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E06-REQ-112 | Volets, un ouvert, un fermé | `ouvert.mixte` | « Mixte : 1 ouvert sur 2 » | N/A |
| E06-REQ-112 | Volets ouverts à 90 et 10 % | `position.mixte` | « Mixte : de 10 à 90 % » | N/A |
| E06-REQ-112 | Lumières 1 sur 3 | `marche.mixte` | « Mixte : 1 allumée sur 3 » | N/A |
| E06-REQ-112 | Aucun membre disponible | état absent | « Inconnu », non mixte | N/A |
| E06-REQ-114 | Membre coupé au mur | dans `indisponibles` | Listé, non compté | N/A |
| E06-REQ-116 | Appui simple sur mixte | groupe mixte | Panneau, aucune commande | N/A |

</frozen-after-approval>

## Code Map

- `composants/app/src/domaine/affichage.ts` -- `etatGroupe`, `estVolets` ; y ajouter `joignables`, `estMixte`
- `composants/app/app/index.tsx` -- `tuileGroupe`, état `reglage` (id d'équipement, à réutiliser pour un groupe)
- `composants/app/src/ui/Tuile.tsx` -- tuile ; accepter plusieurs volets
- `composants/app/src/ui/Reglage.tsx`, `VoletATirer.tsx`, `AmpouleARegler.tsx` -- panneaux existants à réutiliser
- `composants/app/tests/domaine.test.ts`, `tests/playwright/tests/application-web.spec.ts`, `tests/config/groupes.yaml`

## Tasks & Acceptance

**Execution:**
- [x] `composants/app/src/domaine/affichage.ts` -- `joignables`, `estMixte`, textes « Mixte »
- [x] `composants/app/src/ui/Tuile.tsx` -- une icône par volet
- [x] `composants/app/src/ui/Reglage.tsx` -- `ReglageGroupe`, valeur « Mixte » dans les deux dessins
- [x] `composants/app/app/index.tsx` -- appui, appui long, panneau
- [x] tests unitaires et Playwright

**Acceptance Criteria:**
- E06-REQ-111: WHERE une tuile est un groupe de volets, the application shall montrer une icône par volet.
- E06-REQ-113: WHEN une valeur est choisie dans le panneau, the application shall envoyer une commande au groupe.
- E06-REQ-115: The panneau shall proposer les boutons d'AD-94.

## Implementation Notes

Implémentation directe, sans sous-agent : la maquette de la conception couvre les mêmes fichiers.

## Plan Change Log

## Review Triage Log

Passe 1 : 3 moyens, 2 mineurs, tous corrigés.

- moyen, patch : parcours Playwright sans appui long ni volets ; ajouté. Deux volets mixtes restent couverts par le test unitaire (la maison simulée n'a qu'un volet dans la chambre).
- moyen, patch : le panneau ignorait la cible d'un volet en mouvement ; il la prend.
- moyen, patch : panneau trop haut avec quatre membres ; la liste défile au-delà de 150 px.
- mineur, patch : une valeur jamais reçue comptait pour 0 dans la moyenne.
- mineur, patch : une lumière injoignable paraissait allumée.

## Vérification de conception

Aucun écart de conception : `composants/hub` n'est pas touché (archify : 0 erreur, 0 arête non déclarée) ; aucune donnée nouvelle.
`graphify callers` : `etatGroupe`, `Tuile`, `VoletATirer`, `AmpouleARegler` n'ont pas d'appelant hors du diff à revoir.

## Verification

**Commands:**
- `cd composants/app && npm run types && npm test && npm run web` -- expected: tout passe
- CI « Pile Docker sans internet » -- expected: Playwright vert
