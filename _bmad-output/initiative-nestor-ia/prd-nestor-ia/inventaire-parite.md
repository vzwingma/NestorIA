---
title: "NestorIA : inventaire de parité Domoticz (OQ-7)"
status: validé
created: "2026-12-19"
sources:
  - https://github.com/vzwingma/domotique (domoticz/scripts/dzVents/global_data.lua, docs/ARCHITECTURE.md, docs/RETROCONCEPTION_dzVents.md)
---

# Inventaire de parité Domoticz

Reconstruit le 19/12/2026 depuis le dépôt `vzwingma/domotique`. **Validé par VinZ le 19/12/2026**, avec les trois catégories ci-dessous. Sert de liste à cocher pour OKR-1 : chaque ligne doit être reproduite et testée dans le hub avant l'arrêt de Domoticz. Le PRD parlait de « 9 familles » sans les nommer ; ce découpage en est la proposition.

## Trois catégories

Domoticz mélange tout dans des dispositifs ; le hub les sépare :

- **Équipements de domotique** : volets, lumières, prises, thermostat, capteurs.
- **Mesures techniques** : température, CPU et mémoire du Raspberry Pi ; connexion de la Freebox, de la TV, de la box Tydom et du NAS.
- **Statuts** : présence, mode, phase, nombre d'équipements connectés. Dispositifs dans Domoticz par limitation de l'outil.

Les mesures de température et d'humidité d'une pièce sont déduites de mesures Zigbee distinctes d'un même capteur, que le hub regroupe (comme le font les scripts Lua). La pression des capteurs Aqara n'est pas reprise (décision du 19/12/2026).

## Équipements (22)

| Famille | Équipements | Via | Epic |
|---|---|---|---|
| 1. Volets (4) | Salon G, Salon D, Bébé, Nous | Tydom | E02 |
| 2. Chauffage (1) | Thermostat + température Tydom | Tydom | E02 |
| 3. Lumières et prises (7) | Lumière TV G., Prise Lumière TV D., Lumière Salon, Lumière Cuisine, Lumière Bébé, Prise Veilleuse Bébé, Lumière Nous | Zigbee | E04 |
| 4. Capteurs température et humidité (5) | Chambre Nous, Chambre Bébé, Cuisine, Salle de bain, Salon (chacun : température et humidité) | Zigbee | E04 |
| 5. Capteurs d'ouverture (4) | Balcon D, Balcon G, Fenêtre bébé, Porte | Zigbee | E04 |
| 6. Interrupteur (1) | Interrupteur veilleuse bébé (supervisé dès E01 ; appui simple : veilleuse, appui double : veilleuse et lampe bébé, gérés par deCONZ jusqu'à E04) | Zigbee | E04 |

Les lumières Cuisine et Salon peuvent être coupées à l'interrupteur mural : « hors réseau » n'est pas une alerte pour elles (à conserver).

## Groupes (5)

Tous volets, Volets chambres, Volets salon, Lumières salon, Toutes lumières. Natifs dans le hub (E01), à la place des dispositifs virtuels.

## État et supervision

| Famille | Contenu | Epic |
|---|---|---|
| 7. Présence et mode | Présence (téléphones via Freebox), Mode (Normal / Vacances / Été), phase courante | E01, E03 |
| 8. Supervision | Freebox, TV, NAS, box Tydom, « Domotique », équipements personnels ; santé Zigbee (injoignable, muet, pile, lien) ; cartes Zigbee par pièce et technique | E01, E04, E06 |
| 9. Énergie | Linky (Conso API) | E08 |

## Règles et scénarios à reproduire (32 scripts dzVents)

| Bloc | Scripts | Epic |
|---|---|---|
| Phases de la journée | Préparation chauffage, Réveil, Journée (Normal / Été / Vacances), Soirée, Nuit (+ Nuit 2) | E03 |
| Présence et mode | Device_Presence_Domicile, Device_Mode_Domicile, Devices_Telephones, Device_Label_Scene_Phase | E03 |
| Éclairage | Devices_Lampes, Devices_Lampes_Groupe, Groupes_Lampes | E03 |
| Volets | Groupes_Volets, Tydom_volets_get/setPosition | E02 |
| Chauffage | Tydom_heat_getTemp / setPoint, Tydom_refresh_values | E02 |
| Capteurs | Devices_TempHumidity, Devices_Ouvertures (alertes croissantes) | E03, E04 |
| Freebox et calendrier | Freebox_login / statut / LAN_statuts, JoursFeries_API | E01, E03 |
| Supervision | Config_check, Health_check_dzVents, Zigbee_health, Zigbee_map | E01, E04, E06 |
| Socle | global_data, global_HTTP_response | E01 |

Paramètres à reprendre (OQ-2) : températures matin et soir, niveaux de volets réveil, matin et soir, niveau de la lampe du salon le soir ; chaque paramètre existe en variantes normal, absent, vacances et été.

## Hors équipements

- **Historique et graphes des 56 métriques** : conservés, graphes consultables comme dans Domoticz. Stockage dans E05, affichage dans E06 (Linky : E08).
- **Interface web Domoticz** (menu Custom, cartes) : remplacée par l'application (E06).
- **CallMeBot** : remplacé par Signal (E11).

## Paramètres actuels des scénarios

**Exemples uniquement** : relevés dans les variables utilisateur de Domoticz le 19/12/2026, à redéfinir pour NestorIA (OQ-2). Suffixes : aucun = présents en mode Normal, `_abs` = absents, `_vacs` = vacances, `_ete` = été.

| Paramètre | Normal | Absents | Vacances | Été | Été + absents |
|---|---|---|---|---|---|
| Consigne chauffage matin | 21 °C | 17 °C | — | — | — |
| Consigne chauffage soir | 19 °C | 17 °C | — | — | — |
| Volet, niveau réveil | 5 % | — | — | — | — |
| Volet, niveau matin | 100 % | 100 % | 20 % | 10 % | 10 % |
| Volet, niveau soir | 0 % | — | — | 10 % | — |
| Lampe salon, niveau soir | 20 % | — | — | — | — |

Les cases « — » n'existent pas dans Domoticz : le script retombe sur la valeur sans suffixe. Chaque cas sera décidé lors de la passe de définition (OQ-2).

Variables de connexion (hôtes, jetons, clés) : à ne pas recopier ici ; elles iront dans la configuration secrète du hub.
