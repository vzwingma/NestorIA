---
title: "Ergonomie de l'epic E06 : application v1 (story 1 d'abord)"
template: ux-epic
status: draft
created: "2026-12-23"
updated: "2026-12-23"
sources:
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md
  - https://github.com/vzwingma/domotique-mobile
---

# Ergonomie de l'epic E06 : application v1

> **Proposé, à valider par VinZ & Caro.** L'accueil et l'ambiance sont au choix ; ce document suit les options recommandées et changera si vous en prenez d'autres.

## Table of Contents

- [Context and inherited system](#context-and-inherited-system)
- [Accueil : trois options](#accueil--trois-options)
- [Ambiance : trois options](#ambiance--trois-options)
- [Screens and IA](#screens-and-ia)
- [Flows and journeys](#flows-and-journeys)
- [States and edge cases](#states-and-edge-cases)
- [Component and visual deltas](#component-and-visual-deltas)
- [Microcopy and accessibility](#microcopy-and-accessibility)
- [Mockups and visual references](#mockups-and-visual-references)
- [System impact and deferred](#system-impact-and-deferred)
- [Open questions](#open-questions)

## Context and inherited system

- Epic : [La famille voit et pilote la maison](../epic-application-v1.md). Écrans détaillés ici : ceux de la [story 1](../tickets/story-voir-et-piloter-la-maison-sur-le-wifi.md).
- Il n'existe pas encore de système visuel NestorIA. [DESIGN.md](DESIGN.md) le crée ; les stories suivantes en héritent.
- Point de départ : votre application actuelle, `domotique-mobile` (cinq onglets, thème sombre, accent jaune, volet réglé par paliers). Elle fonctionne ; ce qui est bon est gardé.
- Maquettes cliquables : [premiers écrans de l'application](https://claude.ai/artifact/5VLitr2gLjTCAt8VnB4YJB). Les noms sont ceux de vos équipements ; les états, les températures et le plan de la maison sont inventés.

## Accueil : trois options

| Critère | **A. Pièce par pièce (recommandé)** | B. Raccourcis et onglets par type | C. Plan de la maison |
| --- | --- | --- | --- |
| Principe | Une page : les pièces à la suite, avec tout leur contenu | Les commandes les plus utilisées, puis un onglet par type | Un plan coloré ; toucher une pièce ouvre ses commandes |
| Voir toute la maison | Un défilement | Trois onglets à parcourir | Un coup d'œil |
| Allumer une lumière | 1 appui | 1 appui si c'est un raccourci, 2 sinon | 2 appuis |
| Proche de l'application actuelle | Moyen | Oui | Non |
| Place pour les scénarios et l'historique | Oui, 3 onglets seulement | Non, 5 onglets déjà pris | Oui |
| Ce qu'il faut de vous | Rien | Rien | Le vrai plan |
| Image | [accueil-pieces](mockups/accueil-pieces.png) | [accueil-raccourcis](mockups/accueil-raccourcis.png) | [accueil-plan](mockups/accueil-plan.png) |

A est recommandé car il montre et commande tout au même endroit. Le plan (C) garde de l'intérêt comme synoptique « maison » de la story 2.

## Ambiance : trois options

| Critère | **1. Fond nuit, accent jaune (recommandé)** | 2. Fond blanc, bandeau jaune | 3. Couleurs selon la phase |
| --- | --- | --- | --- |
| Le soir | Confortable | Éblouit | Confortable |
| En plein jour | Correct | Très lisible | Variable |
| Travail | Une palette | Une palette, plus une sombre pour le soir | Cinq palettes |
| Repère des états | Toujours les mêmes couleurs | Toujours les mêmes couleurs | Les couleurs changent dans la journée |
| Image | [accueil-pieces](mockups/accueil-pieces.png) | [ambiance-claire](mockups/ambiance-claire.png) | [ambiance-phase](mockups/ambiance-phase.png) |

## Screens and IA

Trois onglets : **Maison**, **Alertes**, **Réglages**. Détail dans [EXPERIENCE.md](EXPERIENCE.md#information-architecture).

| Écran | Accès | But | Exigences |
| --- | --- | --- | --- |
| Relier ce téléphone | Premier lancement, accès refusé | Scanner ou coller l'accès | E06-REQ-13, 14 |
| Maison | Ouverture de l'application | Voir et commander chaque pièce | E06-REQ-01 à 10 |
| Réglage d'une lumière | Appui long sur une tuile de lumière | Choisir l'intensité | E06-REQ-04 |
| Réglage d'un volet | Appui long sur une tuile de volet | Choisir la position | E06-REQ-05 |
| Alertes | Onglet, avec le nombre d'alertes ouvertes | Lire les alertes | E06-REQ-12 |
| Réglages | Onglet | Mode, Été, accès du téléphone, version | E06-REQ-11, 13, 17 |

Sans écran : E06-REQ-15, 16 et 18, portées par la [conception technique](../arch-epic-application-v1/arch-epic-application-v1.md).

## Flows and journeys

Quatre parcours, décrits dans [EXPERIENCE.md](EXPERIENCE.md#key-flows) : relier un téléphone, éteindre une lumière oubliée, tout fermer le soir, ouvrir l'application hors de la maison.

## States and edge cases

Tous les états sont dans [EXPERIENCE.md](EXPERIENCE.md#state-patterns). Une règle les résume : **l'écran ne montre jamais un état que le hub n'a pas confirmé**.

## Component and visual deltas

Comportement des tuiles et des réglages : [EXPERIENCE.md](EXPERIENCE.md#component-patterns). Couleurs, tailles et formes : [DESIGN.md](DESIGN.md).

## Microcopy and accessibility

Textes : [EXPERIENCE.md](EXPERIENCE.md#voice-and-tone). Lisibilité : [EXPERIENCE.md](EXPERIENCE.md#accessibility-floor).

## Mockups and visual references

| Image | Montre |
| --- | --- |
| [accueil-pieces](mockups/accueil-pieces.png) | Accueil A dans l'ambiance 1, les deux options recommandées |
| [accueil-raccourcis](mockups/accueil-raccourcis.png) | Accueil B |
| [accueil-plan](mockups/accueil-plan.png) | Accueil C, plan inventé |
| [ambiance-claire](mockups/ambiance-claire.png), [ambiance-phase](mockups/ambiance-phase.png) | Ambiances 2 et 3 |

Les autres écrans (relier, volet, alertes, maison injoignable) sont dans les maquettes cliquables. En cas d'écart avec une image, [EXPERIENCE.md](EXPERIENCE.md) et [DESIGN.md](DESIGN.md) font foi. Écart connu : les images ne montrent pas la section « Groupes ».

## System impact and deferred

- Tablette en paysage (deux colonnes, comme l'application actuelle) : reportée. En story 1, la même page s'affiche, avec plus de tuiles par ligne.
- Synoptiques et cartes Zigbee : story 2. Scénarios et chauffage : story 6. Graphes : story 7.
- Raccourcis triés par usage : non repris en story 1. À rajouter en haut de l'accueil si le défilement gêne à l'usage.

## Open questions

| Question | Retenu en attendant |
| --- | --- |
| Quel accueil ? | A, pièce par pièce |
| Quelle ambiance ? | 1, fond nuit et accent jaune |
| « Fermer les volets » doit-il demander confirmation ? Quelqu'un peut être sur le balcon. | Oui, une confirmation ; « Tout éteindre » part sans question |
| Utilisez-vous encore la tablette pour la domotique ? | Pas d'écran dédié en story 1 |
