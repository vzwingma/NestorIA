---
title: "NestorIA : cahier des besoins (PRD)"
template: prd
status: draft
stakes: usage personnel / familial
created: "2026-12-19"
updated: "2026-12-19"
sources:
  - docs/architecture.md
  - docs/adr/0001-langage-go.md
  - docs/adr/0002-zigbee2mqtt-bascule-unique.md
  - docs/adr/0003-signal-bidirectionnel-signal-cli.md
  - docs/adr/0004-hub-local-et-plan-de-controle-aws.md
  - https://github.com/vzwingma/domotique (existant, source de vérité)
---

# NestorIA : cahier des besoins (PRD)

> Brouillon en cours de cadrage avec VinZ & Caro. Les éléments marqués `[HYPOTHÈSE : ...]` ne sont pas encore validés.

## Table des matières

- [Problème et utilisateurs](#problème-et-utilisateurs)
- [OKR](#okr)
- [Périmètre et non-objectifs](#périmètre-et-non-objectifs)
- [Invariants](#invariants)
- [Noms partagés et interfaces](#noms-partagés-et-interfaces)
- [Parcours](#parcours)
- [Matrice des capacités](#matrice-des-capacités)
- [Carte des epics](#carte-des-epics)
- [Décisions reportées et risques](#décisions-reportées-et-risques)

## Problème et utilisateurs
<!-- open -->

**Lecteurs** : la famille (décisions produit), les agents BMAD (architecte, PO, développeurs) qui découperont ce document en epics et stories. Il s'appuie sur l'[architecture cible](../../../docs/architecture.md) et ses [ADR](../../../docs/adr/README.md), et sur l'existant documenté dans [vzwingma/domotique](https://github.com/vzwingma/domotique).

**Problème** : la maison est pilotée par Domoticz et 5 briques sur 3 machines (~20 équipements, 56 métriques, 32 scripts dzVents). C'est trop de composants, une ergonomie médiocre sur mobile, des scripts Lua difficiles à maintenir, des groupes simulés par des dispositifs virtuels, un port ouvert sur la Freebox, et aucune IA.

**Ce qu'est NestorIA** : l'application domotique familiale qui remplace Domoticz : un hub local en Go, un plan de contrôle AWS, une application Android et web, une IA (Claude) et Signal. Projet personnel, open source par commodité, pas un produit.

**Pour qui** :

| Qui | Ce qu'il fait avec NestorIA |
|---|---|
| 2 adultes, administrateurs (Android chacun) | Piloter, être alertés, régler scénarios et règles, parler à l'IA, inviter |
| Invité (pass temporaire, lien ou QR code) | Piloter un périmètre choisi, sans compte ni installation ; compte comme présent |
| Enfant | Aucune interaction pour l'instant ; rôle prévu, inactif |

**Non-utilisateurs** : personne hors du foyer et de ses invités ; pas de multi-logement.

## OKR
<!-- open -->

**Critère de réussite (vos mots)** : « que je ne regrette pas la bascule » : les mêmes fonctionnalités utilisées dans Domoticz, tous les équipements pilotés avec les mêmes règles ; en plus, une nouvelle ergonomie limitée aux fonctions strictement nécessaires, augmentée par l'IA. **Juges** : vous deux et l'usage au quotidien.

Les seuils ci-dessous sont **mes propositions**, à réagir et corriger. Passable = seuil minimal pour basculer (en dessous, on garde Domoticz) ; Bien = cible de cette livraison ; Excellent = horizon long, qui montre où laisser de la place.

**Objectif 1 : basculer sans regret.**

| OKR | Mesure | Aujourd'hui | Passable | Bien | Excellent | Comment, quand | Epics |
|---|---|---|---|---|---|---|---|
| **OKR-1 — Parité fonctionnelle** | Part des équipements, groupes et règles Domoticz utilisés, reproduits et testés dans le hub | 0 % | 100 % des équipements et des règles des 9 familles | Passable + aucune régression signalée pendant les 2 semaines d'observation | Bien + scénarios simplifiés après analyse de l'usage par l'IA | Liste d'inventaire cochée ; relue à la bascule Zigbee puis à l'arrêt de Domoticz | E01 à E04 |
| **OKR-2 — Fiabilité des automatisations** | Part des déclenchements de règles et scénarios exécutés à l'heure prévue, sans erreur | Inconnu | ≥ 99 % | ≥ 99,5 % | ≥ 99,9 % | Journal du hub, bilan hebdomadaire | E03, E12 |
| **OKR-3 — Réactivité** | Délai entre l'appui et l'action (95e centile), en local / à distance | Non mesuré | < 500 ms / < 2 s | < 300 ms / < 1 s | < 150 ms / < 500 ms | Horodatage commande → accusé de l'équipement, relevé mensuel | E01, E05, E06 |

**Objectif 2 : une maison plus lisible au quotidien.**

| OKR | Mesure | Aujourd'hui | Passable | Bien | Excellent | Comment, quand | Epics |
|---|---|---|---|---|---|---|---|
| **OKR-4 — Adoption** | Nombre de fois où vous rouvrez Domoticz après la bascule | — | ≤ 2 fois en 2 semaines | 0 fois | Domoticz supprimé du NAS 1 mois après la bascule | Constat de la famille à la fin de l'observation | E06, E12 |
| **OKR-5 — Supervision des équipements** | Délai de signalement d'un équipement muet, injoignable, à pile faible ou à lien faible | Contrôles dzVents (Zigbee_health, 1 fois par jour) | 100 % signalés sous 24 h | 100 % signalés sous 1 h | Pile faible annoncée avant 20 % ; lien faible signalé avant la perte | Pannes provoquées en test, puis journal des alertes | E01, E04, E06 |

**Objectif 3 : une maison augmentée par l'IA.**

| OKR | Mesure | Aujourd'hui | Passable | Bien | Excellent | Comment, quand | Epics |
|---|---|---|---|---|---|---|---|
| **OKR-6 — Commandes en langage naturel** | Part des demandes comprises et exécutées sans reformulation | — | ≥ 85 % | ≥ 95 % | ≥ 98 % | Journal des échanges IA, relu chaque mois | E09, E11 |
| **OKR-7 — Suggestions utiles** | Suggestions de règles acceptées par mois | — | ≥ 1 acceptée sur les 3 premiers mois | ≥ 1 par mois | Anticipation (préchauffage, volets) active et jamais annulée à la main sur un mois | Registre des suggestions | E10 |

**Contre-mesures** (pour garder les OKR honnêtes) :
- **Coût mensuel AWS + IA** ≤ 5 € (garde OKR-3, OKR-6) ; relevé sur la facture.
- **Bruit des notifications** ≤ 3 notifications non sollicitées par jour en moyenne (garde OKR-5, OKR-7).
- **Actions IA annulées à la main** ≤ 5 % (garde OKR-6).

`[HYPOTHÈSE : tous les seuils ci-dessus sont des propositions non validées]`

## Périmètre et non-objectifs
<!-- open -->

**Dans le périmètre** :
- Les types d'équipements actuels, sans extension : volets, lumières, thermostats, capteurs de température et d'humidité, capteurs d'ouverture.
- Tous les scénarios actuels continuent de vivre ; ils pourront être adaptés, voire modifiés, après analyse de l'usage par l'IA.
- Supervision renforcée des équipements « techniques » et de l'état des capteurs eux-mêmes (disponibilité, pile, qualité de lien), à partir de la carte Zigbee par pièce et de la carte Zigbee technique (maillage) actuelles, et de l'écran des mesures.
- Tableau de bord amélioré et rendu par pièce.
- Puis application, accès distant, pass invité, Linky, IA et Signal, selon la [feuille de route](../../../docs/architecture.md#10-feuille-de-route).

**Plus tard** : nouveaux types d'équipements (ce qui les fera entrer : un besoin concret après la bascule) ; rôle enfant actif ; iOS.

**Jamais** `[HYPOTHÈSE : à confirmer]` : produit pour d'autres foyers ou multi-logement ; plateforme domotique généraliste.

**Ce qui change par rapport à Domoticz** :

| Reste | Change | Arrive | Ne doit pas changer |
|---|---|---|---|
| Équipements Zigbee, box Tydom, Freebox, Linky (Conso API) | deCONZ → Zigbee2MQTT ; scripts Lua → règles déclarées ; groupes virtuels → groupes natifs ; CallMeBot → Signal ; carte Zigbee par pièce et carte technique → supervision intégrée | Application Android/web avec tableau de bord par pièce, IA, pass invité, accès distant sans port ouvert | Les fonctionnalités utilisées et les règles de pilotage de tous les équipements |

## Invariants
<!-- open -->

_À définir avec vous : ce qui doit toujours, ou jamais, se produire._

## Noms partagés et interfaces
<!-- open -->

_À rédiger après le cadrage du périmètre._

## Parcours
<!-- open -->

_À recueillir avec vous : les quelques scénarios de bout en bout de la vie de la maison._

## Matrice des capacités
<!-- open -->

_Construite une fois la carte des epics validée._

## Carte des epics
<!-- open -->

Découpage jugé correct « pour l'instant » par VinZ & Caro (19/12/2026), à finaliser après les invariants et les parcours.

| Epic | Ce qu'on peut voir marcher à la fin |
|---|---|
| E01 : Socle du hub | Le hub pilote en local quelques équipements simulés et la Freebox, avec le modèle d'équipement unifié et des groupes natifs |
| E02 : Tydom natif | Volets et thermostats pilotés par le hub, sans le bridge Node.js |
| E03 : Scénarios, mode et présence | Les phases de la journée, le mode du domicile et la présence reproduisent les scripts dzVents, avec tests |
| E04 : Bascule Zigbee2MQTT | Tous les équipements Zigbee réappairés et pilotés par le hub (jour J) |
| E05 : Accès distant sécurisé | Commande depuis l'extérieur via AWS, sans port ouvert, avec comptes et journal |
| E06 : Application v1 | Tableau de bord, commandes, scénarios et notifications push sur Android et web |
| E07 : Pass invité | Un invité pilote un périmètre choisi via un lien ou un QR code, et compte comme présent |
| E08 : Énergie Linky | Historique de consommation et production consultable dans l'application |
| E09 : Assistant IA | Commandes et questions en langage naturel, avec confirmation des actions sensibles |
| E10 : Suggestions et anticipation | L'IA propose des règles à partir des habitudes ; l'humain valide |
| E11 : Signal | Notifications, commandes et conversation IA par Signal |
| E12 : Exploitation et arrêt de Domoticz | Déploiement signé, sauvegardes, supervision ; Domoticz arrêté |

**Gardé pour plus tard dans les epics** :
- E04 / E06 : « renforcer la supervision des équipements techniques et du statut des capteurs eux-mêmes (cf. la Zigbee map et la Zigbee map technique) et l'écran mesure ».
- E06 : « améliorer le tableau de bord et le rendu par pièces ».
- E03 / E10 : « les scénarios doivent continuer à vivre (peut-être à adapter, voire à modifier après analyse de l'usage par l'IA) ».

## Décisions reportées et risques
<!-- open -->

| Id | Question | Qui tranche | Pour quand |
|---|---|---|---|
| OQ-1 | **Numéro Signal** : numéro dédié au compte maison | VinZ & Caro | Avant E11 |
| OQ-2 | **Paramètres des scénarios** : niveaux de volets, consignes, horaires, dispositifs virtuels | Epic E03 (inventaire) | Avant E03 |
