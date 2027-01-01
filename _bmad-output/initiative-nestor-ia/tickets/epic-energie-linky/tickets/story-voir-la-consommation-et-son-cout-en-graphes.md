---
id: 2
type: story
title: "Voir la consommation et son coût en graphes"
parent: epic-energie-linky
covers: [E08-REQ-10, E08-REQ-11, E08-REQ-12]
okrs: [OKR-1]
invariants: [INV-3]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-energie-linky/epic-energie-linky.md, _bmad-output/initiative-nestor-ia/tickets/epic-energie-linky/arch-epic-energie-linky/arch-epic-energie-linky.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/DESIGN.md, docs/hub/api.md]
after: [1, "6.7"]
refined: true
hitl: false
risk: low
---

# Voir la consommation et son coût en graphes

> **Conception validée par VinZ & Caro le 31/12/2026.**

## Description

Sur le web et la tablette, l'écran « Historique » gagne un choix « Électricité ». Il montre les kWh en barres, par heure, jour ou mois, et à côté le total, le coût et l'écart avec l'an dernier.

## Requirements

E08-REQ-10 à 12, dans la [fiche de l'epic](../epic-energie-linky.md#requirements).

## Invariants & Boundaries

- Binding invariants : `INV-3` (identité obligatoire)
- REPLAN 01/01/2027 (VinZ & Caro) : la ligne « Électricité, hier » passe de l'onglet « Températures » à la fiche du Linky (vue Technique) ; E06 AD-103.
- Must not change : les graphes de la story 7 d'E06, l'onglet « Températures » du téléphone et de l'invité, le hub.
- Non-goal : téléphone, export, réglage du tarif dans l'application.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E08-REQ-10 | Jour, semaine, mois, année | 24 barres, 7, une par jour, 12 | Playwright |
| E08-REQ-10 | Mois terminé | kWh, coût, abonnement et total | Playwright |
| E08-REQ-10 | Téléphone ; invité | Aucun accès, aucune requête | Playwright |
| E08-REQ-10 | Jour repris du passé, sans détail | Total seul, « Pas de détail par heure » | Playwright |
| E08-REQ-11 | Comparaison active sur un mois en cours | Mêmes jours seulement, écart en % | Test unitaire, Playwright |
| E08-REQ-11 | Jour ou semaine | Pas de comparaison proposée | Playwright |
| E08-REQ-12 | Deux jours sans donnée | Zone hachurée, « Jours sans donnée : 2 », exclus des deux années | Test unitaire, Playwright |
| E08-REQ-10 | Le hub répond 503 | Phrase et « Réessayer » | Playwright |

Verify: novembre s'affiche en kWh et en euros, avec novembre de l'an dernier en gris.

## References

- conception — _bmad-output/initiative-nestor-ia/tickets/epic-energie-linky/arch-epic-energie-linky/arch-epic-energie-linky.md, AD-8
- maquette — _bmad-output/initiative-nestor-ia/tickets/epic-energie-linky/arch-epic-energie-linky/mockups/energie.png

## Ajout du 31/12/2026

Demande de VinZ & Caro, livrée à part : dans la vue « Technique », le compteur Linky sous la box Tydom, relié au hub, avec l'icône fournie (sans son contour blanc). La mesure `linky` du hub existe depuis la story 1 (AD-7) ; seule l'application change.
