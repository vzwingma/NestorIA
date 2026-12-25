---
title: "Ergonomie de l'epic E06 : application v1 (story 1 d'abord)"
template: ux-epic
status: accepted
created: "2026-12-23"
updated: "2026-12-23"
sources:
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md
  - https://github.com/vzwingma/domotique-mobile
---

# Ergonomie de l'epic E06 : application v1

> **Conception validée** (VinZ & Caro, 23/12/2026). Les écrans des stories 2 à 8 restent à concevoir avec elles.

## Table of Contents

- [Context and inherited system](#context-and-inherited-system)
- [Accueil retenu](#accueil-retenu)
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
- Méthode : modèle « Epic UX Design » et consignes de Sally, l'agent UX de BMAD ; choix faits avec VinZ & Caro dans leurs échanges et sur les maquettes, sans la séance guidée de l'agent. Relu le 23/12/2026 avec la grille UX de BMAD.
- Point de départ : votre application actuelle, `domotique-mobile` (cinq onglets, thème sombre, accent jaune, volet réglé par paliers). Elle fonctionne ; ce qui est bon est gardé.
- Maquettes cliquables : [premiers écrans de l'application](https://claude.ai/artifact/5VLitr2gLjTCAt8VnB4YJB). Les noms sont ceux de vos équipements ; les états et les températures sont inventés ; le plan suit celui de votre wiki domotique.

## Accueil retenu

Décision de VinZ & Caro, le 23/12/2026 : **le plan de la maison (C), avec les raccourcis « Tout éteindre » et « Fermer les volets » de B**. Les pièces gardent leur place dans l'appartement, sur deux rangées alignées, côté fenêtres en haut. Un contour autour du plan montre présents ou absents ; le texte « vous êtes là » disparaît.

Images : [soirée, présents](mockups/plan-presents.png), [journée, absents](mockups/plan-absents.png).

Le plan reprend la vue 3D `clamart.png` du [wiki domotique](https://github.com/vzwingma/domotique/wiki). Il est tourné de 180° et simplifié à leur demande :

| Rangée | De gauche à droite |
| --- | --- |
| Haut, côté fenêtres | Salon, Chambre Bébé, Chambre Nous |
| Bas | Cuisine, Entrée, Salle de bain |

Entrée et Salle de bain sont élargies pour occuper la place du couloir et des rangements.

Options comparées :

| Critère | A. Pièce par pièce | B. Raccourcis et onglets par type | **C. Plan de la maison (retenu, avec les raccourcis de B)** |
| --- | --- | --- | --- |
| Principe | Une page : les pièces à la suite, avec tout leur contenu | Les commandes les plus utilisées, puis un onglet par type | Un plan coloré ; toucher une pièce ouvre ses commandes |
| Voir toute la maison | Un défilement | Trois onglets à parcourir | Un coup d'œil |
| Allumer une lumière | 1 appui | 1 appui si c'est un raccourci, 2 sinon | 2 appuis |
| Proche de l'application actuelle | Moyen | Oui | Non |
| Place pour les scénarios et l'historique | Oui, 3 onglets seulement | Non, 5 onglets déjà pris | Oui |
| Ce qu'il faut de vous | Rien | Rien | Le vrai plan |
| Image | [accueil-pieces](mockups/accueil-pieces.png) | [accueil-raccourcis](mockups/accueil-raccourcis.png) | [accueil-plan](mockups/accueil-plan.png) |

Le coût du plan, un appui de plus pour une lumière d'une autre pièce, est réduit : la dernière pièce choisie reste ouverte et les raccourcis commandent toute la maison.

## Ambiance retenue

Décision de VinZ & Caro, le 23/12/2026 : **seul le bandeau suit la phase de la journée ; le reste garde le fond nuit, avec un accent jaune ou bleu selon la personne**.

| Partie | Règle |
| --- | --- |
| Bandeau | Cinq couleurs, une par phase, avec le nom de la phase en cours ; pas de fil des phases, car le hub les calcule et rien n'y est actionnable |
| Reste de l'écran | Fond nuit, identique toute la journée |
| Accent | Jaune ou bleu : lumières allumées, action principale, onglet actif |
| Volet ouvert | Gris-bleu pour tous, pour ne pas se confondre avec l'accent bleu |

Images : [accent jaune, en soirée](mockups/bandeau-accent-jaune.png), [accent bleu, en journée](mockups/bandeau-accent-bleu.png), sur l'ancien accueil en liste.

Options présentées et non retenues telles quelles : tout l'écran en [blanc et jaune](mockups/ambiance-claire.png), ou tout l'écran [selon la phase](mockups/ambiance-phase.png).

Décision de VinZ & Caro, le 23/12/2026 : la couleur est affectée dans la configuration du hub, associée au profil de la personne. L'application la reçoit et ne propose pas d'en changer.

## Screens and IA

Trois onglets : **Maison**, **Alertes**, **Réglages**. Détail dans [EXPERIENCE.md](EXPERIENCE.md#information-architecture).

| Écran | Accès | But | Exigences |
| --- | --- | --- | --- |
| Relier ce téléphone | Premier lancement, accès refusé | Scanner ou coller l'accès | E06-REQ-13, 14 |
| Maison | Ouverture de l'application | Voir et commander chaque pièce, ou toute la maison | E06-REQ-01 à 10, 40 |
| Réglage d'une lumière | Appui long sur une tuile de lumière | Allumer, éteindre, choisir l'intensité si possible | E06-REQ-04 |
| Réglage d'un volet | Appui long sur une tuile de volet | Choisir la position | E06-REQ-05 |
| Alertes | Onglet, avec le nombre d'alertes ouvertes | Lire et filtrer les alertes | E06-REQ-12, 43 |
| Réglages | Onglet | État de NestorIA, mode, Été, accès du téléphone, versions | E06-REQ-11, 13, 17, 44 |

Sans écran : E06-REQ-15, 16 et 18, portées par la [conception technique](../arch-epic-application-v1/arch-epic-application-v1.md).

## Flows and journeys

Cinq parcours, dont l'appairage de la story 4, décrits dans [EXPERIENCE.md](EXPERIENCE.md#key-flows) : relier un téléphone, éteindre une lumière oubliée, tout fermer le soir, ouvrir l'application hors de la maison.

## States and edge cases

Tous les états sont dans [EXPERIENCE.md](EXPERIENCE.md#state-patterns). Une règle les résume : **l'écran ne montre jamais un état que le hub n'a pas confirmé**.

## Component and visual deltas

Comportement des tuiles et des réglages : [EXPERIENCE.md](EXPERIENCE.md#component-patterns). Couleurs, tailles et formes : [DESIGN.md](DESIGN.md).

| Réglage | Image | Construit en |
| --- | --- | --- |
| Lumière à intensité variable | [reglage-lumiere](mockups/reglage-lumiere.png) | Story 1 |
| Lumière simple, sans curseur | [reglage-lumiere-simple](mockups/reglage-lumiere-simple.png) | Story 1 |
| Chauffage : cadran de l'application actuelle, consigne, mesure et hors gel | [reglage-chauffage](mockups/reglage-chauffage.png) | Story 6 |

## Microcopy and accessibility

Textes : [EXPERIENCE.md](EXPERIENCE.md#voice-and-tone). Lisibilité : [EXPERIENCE.md](EXPERIENCE.md#accessibility-floor).

## Mockups and visual references

| Image | Montre |
| --- | --- |
| [accueil-pieces](mockups/accueil-pieces.png) | Accueil A, non retenu |
| [accueil-raccourcis](mockups/accueil-raccourcis.png) | Accueil B, dont les deux raccourcis sont repris |
| [accueil-plan](mockups/accueil-plan.png) | Accueil C, premier dessin, plan inventé |
| [plan-presents](mockups/plan-presents.png), [plan-absents](mockups/plan-absents.png) | Accueil retenu |
| [confirmer-volets](mockups/confirmer-volets.png) | Confirmation avant « Fermer les volets » |
| [reglages](mockups/reglages.png) | Mode, Été, accès, versions |
| [bandeau-accent-jaune](mockups/bandeau-accent-jaune.png), [bandeau-accent-bleu](mockups/bandeau-accent-bleu.png) | Ambiance retenue, sur l'accueil A |

Les autres écrans (relier, volet, alertes, maison injoignable) sont dans les maquettes cliquables. En cas d'écart avec une image, [EXPERIENCE.md](EXPERIENCE.md) et [DESIGN.md](DESIGN.md) font foi. Écart connu : les images ne montrent pas les groupes à cheval sur plusieurs pièces, comme « volets des chambres ».

## System impact and deferred

- Tablette : elle servira notamment à afficher le QR code d'appairage (VinZ & Caro, 23/12/2026), en story 4. Elle n'aura pas l'APK mais la version web installée, en story 3 (VinZ & Caro, 23/12/2026) : plein écran, deux colonnes, à dessiner avec cette story.
- Synoptiques et cartes Zigbee : story 2, dessinés le 24/12/2026, ajustés le 25/12/2026 : téléphone, vue Maison seule ; écrans techniques sur le web et la tablette, en Wi-Fi ([EXPERIENCE.md](EXPERIENCE.md#onglet-état-story-2-proposé-le-24122026-à-valider), [maquettes](https://claude.ai/artifact/4qqDTq7y9zHxzMGSSf7LtU)). Synoptique des scénarios, des phases et des actions : story 8, sur le web d'abord. Chauffage : story 6. Graphes : story 7, dessinés le 25/12/2026, à valider ([EXPERIENCE.md](EXPERIENCE.md#historique-en-graphes-story-7)).
- Raccourcis triés par usage : non repris en story 1.
- Chaleur du blanc et couleur des lumières : au backlog de l'initiative (VinZ & Caro, 23/12/2026).

## Open questions

Aucune pour la story 1. L'écran de la tablette se dessine avec la story 3.
