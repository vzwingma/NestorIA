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

_À définir avec vous : ce que la livraison doit prouver, et comment on le mesure._

## Périmètre et non-objectifs
<!-- open -->

**Dans le périmètre (proposé)** : remplacement complet de Domoticz, à fonctionnalités au moins égales (les 9 familles de scripts), puis l'application, l'accès distant, l'IA et Signal, selon la feuille de route en 4 phases de l'[architecture](../../../docs/architecture.md#10-feuille-de-route).

**Plus tard** : _à préciser_.

**Jamais** : _à préciser_.

**Ce qui change par rapport à Domoticz** :

| Reste | Change | Arrive | Ne doit pas changer |
|---|---|---|---|
| Équipements Zigbee, box Tydom, Freebox, Linky (Conso API) | deCONZ → Zigbee2MQTT ; scripts Lua → règles déclarées ; groupes virtuels → groupes natifs ; CallMeBot → Signal | Application Android/web, IA, pass invité, accès distant sans port ouvert | _à préciser : ce que la famille utilise aujourd'hui sans l'avoir écrit_ |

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

Découpage **provisoire** proposé, à confirmer ou remanier :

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

## Décisions reportées et risques
<!-- open -->

| Id | Question | Qui tranche | Pour quand |
|---|---|---|---|
| OQ-1 | **Numéro Signal** : numéro dédié au compte maison | VinZ & Caro | Avant E11 |
| OQ-2 | **Paramètres des scénarios** : niveaux de volets, consignes, horaires, dispositifs virtuels | Epic E03 (inventaire) | Avant E03 |
