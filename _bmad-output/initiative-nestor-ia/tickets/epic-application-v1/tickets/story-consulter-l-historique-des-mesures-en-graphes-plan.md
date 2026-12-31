---
title: "Consulter l'historique des mesures en graphes"
type: feature
ticket: '7'
created: '2026-12-31'
status: built
baseline_revision: '5a60c8fa9e9f5f56a4c1bc96068694ee229be106'
route: full
route_source: auto
risk: medium
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context: ['_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md', '_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md']
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E06-REQ-34, E06-REQ-101, E06-REQ-102, E06-REQ-103, E06-REQ-104, E06-REQ-105, E06-REQ-106, E06-REQ-107, E06-REQ-108, OKR-4, INV-3

**Problem:** Les mesures sont gardées (E05 story 6) mais aucun écran ne les montre.

**Approach:** Première des deux PR de la conception (AD-81 à AD-87), dans `composants/app` seul : courbes de température, humidité, chauffage et Raspberry Pi, sur le web et la tablette. Les bandes des lumières, volets et ouvertures et « Toute la maison » (AD-88, AD-89, E06-REQ-109, 110) sont la seconde PR.

## Boundaries & Constraints

**Always:** INV-3 ; la route `GET /api/v1/historique` telle qu'elle est ; dates à l'heure de Paris.

**Never:** hub, API, configuration, AWS ; rien sur téléphone, écran étroit ou invité ; bibliothèque de graphes.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E06-REQ-34 | Trou | `moy` à `null` | Courbe coupée, hachures | N/A |
| E06-REQ-101 | Ouvrir | Salon, écran large ; étroit ; invité | Graphes du jour ; rien ; rien | Aucune requête |
| E06-REQ-102 | Bornes | `premiere`, période en cours, 23 h | Flèches grisées, axe juste | N/A |
| E06-REQ-104 | Résumé | Période avec trou | Valeurs connues seules | N/A |
| E06-REQ-108 | Panne | 503, 404 | Phrase, « Réessayer » ou mise à jour du hub | Reste utilisable |

</frozen-after-approval>

## Code Map

- `composants/app/app/temperatures.tsx`, `src/ui/Plan.tsx` (mode `mesures`) -- ouverture depuis une pièce et sous le cadran
- `composants/app/app/etat.tsx`, `src/ui/Technique.tsx` -- ouverture depuis le détail du Raspberry Pi
- `composants/app/src/donnees/maison.tsx` -- `requete` impose le délai à distance ; admettre celui de l'appelant
- `src/ui/ecran.ts` (`ecranLarge`), `src/domaine/role.ts` (`suffit`), `src/theme.ts`
- `composants/hub/internal/historique/lecture.go` -- contrat lu ; une lecture à la fois, 6 s
- `tests/playwright/tests/application-temperatures.spec.ts` -- modèle des parcours

## Tasks & Acceptance

**Execution:**
- [x] `composants/app/src/domaine/historique.ts` + `tests/historique.test.ts` -- périodes, bornes, trous, regroupement, résumé, échelle
- [x] `composants/app/src/ui/Graphe.tsx` -- courbe, bande, hachures, curseur, lecteur d'écran et clavier
- [x] `composants/app/src/ui/Historique.tsx` -- puces, périodes, lecture, comparaison, pannes
- [x] `temperatures.tsx`, `Plan.tsx`, `etat.tsx`, `Technique.tsx`, `maison.tsx`, `theme.ts` -- branchements
- [x] `tests/playwright/tests/application-historique.spec.ts` -- parcours avec réponses fixes

**Acceptance Criteria:**
- E06-REQ-103: WHEN une personne pointe un graphe, the application shall écrire l'heure et la valeur sur les deux graphes.
- E06-REQ-105: WHEN la comparaison est active, the application shall tracer les autres pièces en gris.
- E06-REQ-106: WHEN le chauffage est choisi, the application shall tracer consigne et mesure sur un graphe.
- E06-REQ-107: WHERE les vues techniques sont proposées, the application shall offrir les quatre graphes du Raspberry Pi.

## Implementation Notes

Implémentation directe : un seul composant applicatif, contexte déjà chargé.

## Plan Change Log

## Review Triage Log

Passe 1 : 7 moyens, 3 mineurs, tous corrigés sauf mention.

- moyen, patch : une période lue en cours restait ensuite « finie » ; la mémoire dépend maintenant de l'heure de la lecture.
- moyen, patch : demandes en file envoyées avec un ancien accès ; elles prennent celui du moment.
- moyen, patch : les choix abandonnés restaient en file ; ils ne partent plus.
- moyen, patch : moyenne du mois fausse autour d'un trou ; pondérée par les heures connues (test).
- moyen, patch : hachures devant les autres courbes, et graphe vide si la pièce choisie n'a rien.
- moyen, patch : pas de relecture à la demande sur le web ; bouton « Actualiser » (écart à AD-86, « tirer vers le bas »).
- moyen, patch : un grand téléphone couché ouvrait l'historique ; refusé.
- mineur, patch : texte du lecteur d'écran sans la pièce ni la période.
- mineur, patch : parcours ajoutés (autre fuseau, autre pièce comparée, « précédent » grisé).
- mineur, rejeté : parcours « utilisateur sans graphes du Pi » ; il n'a pas la vue Technique, déjà couvert.

## Verification

**Commands:**
- `cd composants/app && npm run types && npm test && npm run web` -- expected: tout passe
- Playwright `application-historique` et `application-temperatures` -- expected: vert

## Vérification de conception

Aucun écart : `composants/hub`, `config/` et le schéma ne sont pas touchés (archify : 0 erreur). Aucune donnée nouvelle.
