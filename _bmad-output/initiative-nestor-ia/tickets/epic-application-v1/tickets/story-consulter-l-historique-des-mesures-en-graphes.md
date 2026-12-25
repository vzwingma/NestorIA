---
id: 7
type: story
title: "Consulter l'historique des mesures en graphes"
parent: epic-application-v1
covers: [E06-REQ-34, E06-REQ-101, E06-REQ-102, E06-REQ-103, E06-REQ-104, E06-REQ-105, E06-REQ-106, E06-REQ-107, E06-REQ-108]
okrs: [OKR-4]
invariants: [INV-3]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/DESIGN.md, docs/hub/api.md]
after: [3, 6, 9, "5.6"]
refined: true
hitl: false
risk: low
---

# Consulter l'historique des mesures en graphes

> **Conception proposée le 25/12/2026, à valider par VinZ & Caro.** Aucun code avant leur accord. Elle suppose le contrat de lecture de la story 5.6, à valider aussi.

## Description

Sur le web et la tablette, dans l'onglet « Températures », un appui sur une pièce ouvre ses graphes de température et d'humidité, sur un jour, une semaine, un mois ou une année. Le chauffage montre la consigne et la température mesurée. L'administrateur a aussi les graphes du Raspberry Pi.

## Requirements

- **E06-REQ-34 — Graphes :** WHEN un administrateur choisit une mesure et une période, l'application shall afficher son historique et signaler les périodes sans donnée.
- **E06-REQ-101 — Ouvrir l'historique :** WHERE l'écran est large et en paysage, WHEN un administrateur ou un utilisateur appuie sur une pièce mesurée de l'onglet « Températures », l'application shall ouvrir ses graphes du jour.
- **E06-REQ-102 — Remonter le temps :** WHEN une personne choisit « précédent », l'application shall afficher la période d'avant, jusqu'à la première mesure conservée.
- **E06-REQ-103 — Lire une valeur :** WHEN une personne touche un graphe, l'application shall écrire l'heure et la valeur de ce point.
- **E06-REQ-104 — Résumé :** L'application shall écrire sous chaque graphe le minimum, la moyenne et le maximum de la période.
- **E06-REQ-105 — Comparer :** WHEN une personne active la comparaison, l'application shall ajouter en gris les courbes des autres pièces.
- **E06-REQ-106 — Chauffage :** WHEN une personne choisit le chauffage, l'application shall afficher la consigne et la température mesurée sur le même graphe.
- **E06-REQ-107 — Raspberry Pi :** WHERE les écrans techniques sont proposés, l'application shall donner à l'administrateur les graphes de température, processeur, mémoire et disque du Raspberry Pi.
- **E06-REQ-108 — Historique injoignable :** IF l'historique ne peut pas être lu, THEN l'application shall le dire à la place du graphe et garder le reste de l'écran utilisable.

## Invariants & Boundaries

- Binding invariants : `INV-3` (identité obligatoire)
- Must not change : l'onglet « Températures » du téléphone et de l'invité, le cadran, le hub, AWS, `openapi.yaml`.
- Non-goal : historique sur le téléphone ; graphes des lumières, volets et ouvertures ; Linky (E08) ; anciennes mesures de Domoticz ; export ; zoom libre.
- Touch point : route `GET /historique`, mesures gardées et durée ; owner: story 6 d'E05.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E06-REQ-34 | Semaine avec 12 h sans mesure | Courbe coupée, zone hachurée « Pas de donnée » | Playwright |
| E06-REQ-34 | Température restée identique 6 h | Ligne continue, aucun trou | Test unitaire |
| E06-REQ-101 | Appui sur le Salon ; même appui sur écran étroit, puis par un invité | Graphes du jour ; rien dans les deux autres cas, aucune requête | Playwright |
| E06-REQ-102 | « Précédent » jusqu'à la première mesure | Bouton grisé ensuite ; « suivant » grisé sur la période en cours | Test unitaire, Playwright |
| E06-REQ-102 | Jour du passage à l'heure d'été | 23 heures sur l'axe, aucun trou inventé | Test unitaire |
| E06-REQ-103 | Doigt sur 12:30 | « 12:30, 21,5° » sur les deux graphes | Playwright |
| E06-REQ-104 | Période avec un trou | Moyenne des seules valeurs connues | Test unitaire |
| E06-REQ-105 | Comparaison active, puis autre pièce choisie | La pièce choisie passe en couleur, les autres en gris | Playwright |
| E06-REQ-106 | Consigne passée de 19° à 21° | Marche sur la consigne, courbe de la mesure | Playwright |
| E06-REQ-107 | Administrateur, écran large ; utilisateur | Quatre graphes ; aucun accès pour l'utilisateur | Playwright |
| E06-REQ-108 | Le hub répond 503 `historique_injoignable` | Phrase et « Réessayer », cadran utilisable | Playwright |

Verify: la température du salon sur une semaine s'affiche, et une période sans donnée se voit comme un trou.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, section Requirements
- conception — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, section Story 7 (AD-81 à AD-87)
- maquettes — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/mockups/historique-jour-et-mois.png
- besoin — _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md, CAP-8 et OQ-7

## Notes

- Decision: 2026-12-25 (VinZ & Caro) — historique lu sur le web et la tablette seulement, pas sur le téléphone, rien pour l'invité ; toutes les mesures gardées, dans MongoDB Atlas (story 5.6) ; pas de reprise de Domoticz.
- Question: mesures affichées. Proposé : températures, humidité, chauffage et Raspberry Pi. L'inventaire de parité (OQ-7) cite les 56 métriques de Domoticz, lumières, volets et ouvertures compris ; ils sont gardés par la story 5.6 et pourraient suivre dans une autre story.
- Assumption: contrat de lecture tel que proposé par la story 5.6 le 25/12/2026 ; s'il change, cette fiche suit.
