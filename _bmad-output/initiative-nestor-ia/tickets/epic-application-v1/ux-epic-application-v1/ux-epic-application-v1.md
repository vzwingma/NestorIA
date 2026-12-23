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

> **Proposé, à valider par VinZ & Caro.** L'ambiance est décidée. L'accueil ne l'est pas : ce document suit la liste des pièces, à titre de proposition.

## Table of Contents

- [Context and inherited system](#context-and-inherited-system)
- [Accueil : trois options](#accueil--trois-options)
- [Ambiance retenue](#ambiance-retenue)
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

## Ambiance retenue

Décision de VinZ & Caro, le 23/12/2026 : **seul le bandeau suit la phase de la journée ; le reste garde le fond nuit, avec un accent jaune ou bleu selon la personne**.

| Partie | Règle |
| --- | --- |
| Bandeau | Cinq couleurs, une par phase, avec une frise qui situe la phase en cours |
| Reste de l'écran | Fond nuit, identique toute la journée |
| Accent | Jaune ou bleu : lumières allumées, action principale, onglet actif |
| Volet ouvert | Gris-bleu pour tous, pour ne pas se confondre avec l'accent bleu |

Images : [accent jaune, en soirée](mockups/bandeau-accent-jaune.png), [accent bleu, en journée](mockups/bandeau-accent-bleu.png).

Options présentées et non retenues telles quelles : tout l'écran en [blanc et jaune](mockups/ambiance-claire.png), ou tout l'écran [selon la phase](mockups/ambiance-phase.png).

Proposition à valider : chaque personne choisit sa couleur en reliant son téléphone, puis peut la changer dans Réglages. Un téléphone sert à une seule personne, donc l'accent suit la personne sans que l'application ait besoin de son nom.

## Screens and IA

Trois onglets : **Maison**, **Alertes**, **Réglages**. Détail dans [EXPERIENCE.md](EXPERIENCE.md#information-architecture).

| Écran | Accès | But | Exigences |
| --- | --- | --- | --- |
| Relier ce téléphone | Premier lancement, accès refusé | Scanner ou coller l'accès | E06-REQ-13, 14 |
| Maison | Ouverture de l'application | Voir et commander chaque pièce | E06-REQ-01 à 10 |
| Réglage d'une lumière | Appui long sur une tuile de lumière | Choisir l'intensité | E06-REQ-04 |
| Réglage d'un volet | Appui long sur une tuile de volet | Choisir la position | E06-REQ-05 |
| Alertes | Onglet, avec le nombre d'alertes ouvertes | Lire les alertes | E06-REQ-12 |
| Réglages | Onglet | Mode, Été, couleur, accès du téléphone, version | E06-REQ-11, 13, 17, 35 |

Sans écran : E06-REQ-15, 16 et 18, portées par la [conception technique](../arch-epic-application-v1/arch-epic-application-v1.md).

## Flows and journeys

Cinq parcours, dont l'appairage de la story 4, décrits dans [EXPERIENCE.md](EXPERIENCE.md#key-flows) : relier un téléphone, éteindre une lumière oubliée, tout fermer le soir, ouvrir l'application hors de la maison.

## States and edge cases

Tous les états sont dans [EXPERIENCE.md](EXPERIENCE.md#state-patterns). Une règle les résume : **l'écran ne montre jamais un état que le hub n'a pas confirmé**.

## Component and visual deltas

Comportement des tuiles et des réglages : [EXPERIENCE.md](EXPERIENCE.md#component-patterns). Couleurs, tailles et formes : [DESIGN.md](DESIGN.md).

## Microcopy and accessibility

Textes : [EXPERIENCE.md](EXPERIENCE.md#voice-and-tone). Lisibilité : [EXPERIENCE.md](EXPERIENCE.md#accessibility-floor).

## Mockups and visual references

| Image | Montre |
| --- | --- |
| [accueil-pieces](mockups/accueil-pieces.png) | Accueil A, avant le choix du bandeau selon la phase |
| [accueil-raccourcis](mockups/accueil-raccourcis.png) | Accueil B |
| [accueil-plan](mockups/accueil-plan.png) | Accueil C, plan inventé |
| [bandeau-accent-jaune](mockups/bandeau-accent-jaune.png), [bandeau-accent-bleu](mockups/bandeau-accent-bleu.png) | Ambiance retenue, sur l'accueil A |

Les autres écrans (relier, volet, alertes, maison injoignable) sont dans les maquettes cliquables. En cas d'écart avec une image, [EXPERIENCE.md](EXPERIENCE.md) et [DESIGN.md](DESIGN.md) font foi. Écart connu : les images ne montrent pas la section « Groupes ».

## System impact and deferred

- Tablette : elle servira notamment à afficher le QR code d'appairage (VinZ & Caro, 23/12/2026), en story 4. En story 1, la même page s'y affiche, avec plus de tuiles par ligne ; les deux colonnes de l'application actuelle viennent plus tard.
- Synoptiques et cartes Zigbee : story 2. Synoptique des scénarios, des phases et des actions : story 8, sur le web d'abord. Chauffage : story 6. Graphes : story 7.
- Raccourcis triés par usage : non repris en story 1. À rajouter en haut de l'accueil si le défilement gêne à l'usage.

## Open questions

| Question | Retenu en attendant |
| --- | --- |
| Quel accueil ? | A, pièce par pièce |
| « Fermer les volets » doit-il demander confirmation ? Quelqu'un peut être sur le balcon. | Oui, une confirmation ; « Tout éteindre » part sans question |
