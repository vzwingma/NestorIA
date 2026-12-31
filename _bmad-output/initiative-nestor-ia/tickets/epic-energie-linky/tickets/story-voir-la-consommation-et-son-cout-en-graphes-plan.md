---
title: 'Voir la consommation et son coût en graphes'
type: feature
ticket: '2'
created: '2026-12-31'
status: built
baseline_revision: 'e807d48a4ba3ae79418e8339534ab87f5350d144'
route: full
route_source: auto
risk: low
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-energie-linky/arch-epic-energie-linky/arch-epic-energie-linky.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-energie-linky/arch-epic-energie-linky/mockups/energie.png
  - docs/hub/api.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E08-REQ-10, E08-REQ-11, E08-REQ-12, INV-3, OKR-1

**Problem:** La consommation relevée (story 1) n'est visible nulle part.

**Approach:** Un choix « Électricité » dans l'écran « Historique » du web et de la tablette (AD-8), en barres de kWh, avec coût et comparaison à l'an dernier.

## Boundaries & Constraints

**Always:** INV-3 (identité obligatoire). Mêmes périodes, flèches, attente et panne que les graphes de la story 6.7. Heure de la maison.

**Never:** téléphone, invité, export, réglage du tarif, changement du hub ou de `openapi.yaml`, changement des graphes existants, alerte de journée inhabituelle (8.3).

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E08-REQ-10 | Périodes | jour, semaine, mois, année | 24 barres, 7, une par jour, 12 | |
| E08-REQ-10 | Mois terminé | tarif et abonnement connus | kWh, coût, abonnement, total | sans tarif : « inconnu » |
| E08-REQ-10 | Jour sans détail | total connu, heures nulles | total seul, « Pas de détail par heure » | |
| E08-REQ-10 | Téléphone ; invité | | aucun accès, aucune requête | |
| E08-REQ-10 | Panne | 503 ; 404 | phrase et « Réessayer » ; « Mettez à jour le hub » | |
| E08-REQ-11 | Comparaison | mois en cours | mêmes jours seulement, écart en % | jours inconnus d'un côté exclus |
| E08-REQ-11 | Jour, semaine | | comparaison non proposée | |
| E08-REQ-12 | Jours manquants | 2 jours sans total | zone hachurée, « Jours sans donnée : 2 » | |

</frozen-after-approval>

## Code Map

- `composants/app/src/ui/Historique.tsx` -- écran, sujets, périodes, `useDemande` (lectures en file).
- `composants/app/src/domaine/historique.ts` -- `debutDe`, `voisine`, `enCours`, `titreDe`, `jourDe`, `instantDe` : à réutiliser.
- `composants/app/src/ui/Graphe.tsx` -- hachures, pointage à la souris et au clavier : à imiter, sans le modifier.
- `composants/app/app/temperatures.tsx` -- `consultable` porte déjà « web, tablette, pas invité ».
- `composants/app/src/api/schema.d.ts` -- `Energie`, `TotalEnergie`.
- `tests/playwright/tests/application-historique.spec.ts` -- modèle des parcours, réponses fixes.

## Tasks & Acceptance

**Execution:**
- [x] `composants/app/src/domaine/energie.ts` -- chemin, emplacements d'une période, écriture kWh et euros, comparaison jour par jour -- calculs sans écran.
- [x] `composants/app/tests/energie.test.ts` -- cas de la matrice (E08-REQ-11, 12, changement d'heure, 29 février).
- [x] `composants/app/src/ui/Energie.tsx` -- barres, chiffres à côté, comparaison.
- [x] `composants/app/src/ui/Historique.tsx` -- sujet « Électricité » après le chauffage, ouvert sur le mois.
- [x] `composants/app/app/temperatures.tsx` -- ligne « Électricité, hier : 5,2 kWh » qui y mène.
- [x] `tests/playwright/tests/application-energie.spec.ts` -- parcours de la matrice.

**Acceptance Criteria:**
- E08-REQ-10: WHEN « Électricité » est choisi, l'application shall ouvrir le mois du dernier jour fini, en kWh et en euros.

## Implementation Notes

- La lecture en file de la story 6.7 passe dans `src/ui/lecture.ts`, partagée par les deux écrans.
- Parcours joués en local contre un hub sans simulateurs : énergie et historique verts ; les parcours du chauffage, qui demandent la maison simulée, restent à la CI.

## Plan Change Log

## Review Triage Log

Revue rapide : 0 high, 5 medium, 2 low.

| Constat | Verdict | Suite |
| --- | --- | --- |
| L'ancien graphe disparaît pendant la lecture | medium | corrigé (estompé) |
| Aucun jour connu : ni hachures ni « Jours sans donnée » | medium | corrigé |
| « Pas de mesure l'an dernier » à tort | low | corrigé (« Aucun jour à comparer ») |
| Barres grises avec des jours inconnus cette année | medium | corrigé (mêmes jours des deux côtés) |
| Comparaison en panne sans phrase | medium | corrigé |
| Lecteur d'écran : ni total ni durée sans donnée | medium | corrigé |
| Cas 404 non joué | low | corrigé (parcours ajouté) |

## Vérification de conception

Aucun fichier du hub, de `config/` ni du modèle touché : aucun écart de conception (contrôle Archify du hub sans objet).
Graphe mis à jour ; `useLire` de `Allumes.tsx` est un paramètre de même nom, sans rapport avec `lecture.ts`.

## Design Notes

- Hier est le dernier jour possible : la date lue est au plus hier (le 1er du mois ouvre donc le mois d'avant).
- Année comparée : les réponses par mois des deux années (au plus 24 lectures, en file), seules à connaître les jours (AD-8).
- Jours sans donnée : `total.jours - total.joursConnus`.
- La ligne « hier » n'apparaît pas tant qu'aucun relevé n'existe.

## Verification

**Commands:**
- `cd composants/app && npm run types && npm test && npm run web` -- expected: vert
- pile de bout en bout en CI -- expected: vert
