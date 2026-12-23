---
title: "Conception technique de l'epic E04 : bascule Zigbee2MQTT"
template: arch-epic
status: draft
created: "2026-12-23"
updated: "2026-12-23"
sources:
  - _bmad-output/initiative-nestor-ia/tickets/epic-bascule-zigbee2mqtt/epic-bascule-zigbee2mqtt.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md
  - docs/architecture/adr/0002-zigbee2mqtt-bascule-unique.md
  - docs/architecture/adr/0006-deconz-transitoire.md
  - composants/hub/internal/z2m/z2m.go
  - composants/hub/internal/supervision/supervision.go
  - composants/hub/cmd/nestor-ia-hub/main.go
  - config/equipements.yaml
  - deploy/pi/docker-compose.yml
  - https://www.zigbee2mqtt.io/guide/adapters/deconz.html
  - https://www.zigbee2mqtt.io/guide/usage/mqtt_topics_and_messages.html
  - https://github.com/Koenkk/zigbee2mqtt/discussions/10241
---

# Conception technique de l'epic E04 : bascule Zigbee2MQTT

**Proposée le 23/12/2026, à valider par VinZ & Caro. Aucun code écrit, rien d'essayé sur la vraie clé.** La story 1 (bascule) est détaillée ici. La story 2 (ajout d'un équipement) est seulement cadrée.

## Table of Contents

- [Context and inherited spine](#context-and-inherited-spine) : ce que la bascule change pour la maison
- [Codebase grounding](#codebase-grounding) : ce qui existe et ce qui manque
- [Constats sur Zigbee2MQTT et la ConBee III](#constats-sur-zigbee2mqtt-et-la-conbee-iii)
- [Story seam contracts](#story-seam-contracts) : messages MQTT, API, scénario du bouton
- [Data schema and migrations](#data-schema-and-migrations) : configuration, pile Docker, sauvegarde
- [Component and state flows](#component-and-state-flows)
- [Invariants and decisions](#invariants-and-decisions) : AD-1 à AD-12
- [Plan de bascule](#plan-de-bascule) : lots, répétition, jour J, fiches, retour arrière
- [Recette](#recette)
- [Stack](#stack)
- [Spine impact and deferred](#spine-impact-and-deferred)
- [Assumptions](#assumptions)
- [Open questions](#open-questions)

## Context and inherited spine

- Epic : [Le hub pilote les équipements Zigbee par Zigbee2MQTT](../epic-bascule-zigbee2mqtt.md). Story : [Basculer les équipements Zigbee](../tickets/story-basculer-les-equipements-zigbee-sur-zigbee2mqtt.md).
- Déjà décidé ([ADR-0002](../../../../../docs/architecture/adr/0002-zigbee2mqtt-bascule-unique.md)) : une seule clé, une seule bascule, tout est réappairé, retour possible à deCONZ.
- Repris du socle : adaptateur isolé (E01 AD-10), état de groupe calculé à la lecture (AD-19), envois simultanés (AD-20), secrets hors du dépôt (AD-26), une alerte par condition (AD-28), archive à liste fermée (AD-38), alerte sans cascade (AD-42).
- Condition mémoire levée le 23/12/2026 : 545 Mo disponibles au minimum (story 1.4).

### Ce qui change pour vous le jour J

| Sujet | Avant | Après |
| --- | --- | --- |
| Lumières, prises et capteurs | Hub et Domoticz | **Hub seulement.** Domoticz ne commande plus rien |
| Scénarios d'éclairage | Hub (story 3.2) | Inchangés |
| Volets et chauffage | Hub et Domoticz | Hub seulement, automatismes compris (story 3.4) |
| Bouton de la veilleuse | deCONZ | Hub, mêmes appuis. Hub arrêté, le bouton ne fait plus rien |
| Alertes d'ouverture de Domoticz | Notifications | Gardées, si Domoticz lit les capteurs dans Zigbee2MQTT (AD-12, à valider) |
| Historique des températures dans Domoticz | Alimenté | Ancien historique consultable ; suite gardée à la même condition |
| Consommation Linky dans Domoticz | Relevée chaque jour | Inchangée, Domoticz reste allumé |

Sans l'application 6.1, les lumières ne se piloteraient plus du téléphone que par l'API du hub. Le jour J attend donc cette application, et la story 3.4, qui retire à Domoticz les volets et le chauffage (VinZ & Caro, 23/12/2026).

## Codebase grounding

| Existant | État | Ce que la story en fait |
| --- | --- | --- |
| `internal/z2m` | Commandes, états et accusés, testés sur simulateur | Complété : santé, carte, hors inventaire, appuis |
| `z2m.Nouveau` et `demarrerPasserelles` | **Broker absent 10 s : le hub entier ne démarre pas**, volets compris | Corrigé (AD-4) |
| Message retenu | Daté de sa réception | Daté de `last_seen` (AD-5) |
| `internal/supervision` | Interroge les passerelles deCONZ et Tydom | Zigbee2MQTT ajouté à la liste, règles inchangées |
| `internal/scenarios` | Déclencheurs phase, heure, lever, présence ; actions marche et niveau | Déclencheur `bouton`, action `inverser` (AD-6) |
| `internal/deconz` | En service | Gardé et testé, sans équipement déclaré (repli) |
| `config/equipements.yaml` | 17 équipements `deconz`, adresse = MAC et endpoint | Protocole et adresse changés, UUID gardés (AD-2) |
| `deploy/pi/docker-compose.yml` | Hub seul | Mosquitto et Zigbee2MQTT ajoutés le jour J (AD-7) |

## Constats sur Zigbee2MQTT et la ConBee III

| Constat | Source | Conséquence |
| --- | --- | --- |
| Les 7 modèles de la maison, soit 17 équipements sur 17, sont pris en charge | Code de `zigbee-herdsman-converters` 26.139.0 | Étape 1 de l'ADR-0002 satisfaite |
| ConBee III : adaptateur `deconz`, 115200 bauds ; les équipements de deCONZ ne sont pas repris | [Documentation](https://www.zigbee2mqtt.io/guide/adapters/deconz.html) | Tout réappairer |
| Garder l'identité du réseau deCONZ : « impossible » pour le mainteneur ; des essais reprennent les lampes, pas les capteurs Aqara | [Discussion 10241](https://github.com/Koenkk/zigbee2mqtt/discussions/10241) | Écarté (AD-1) |
| Réinitialiser une lampe Hue par son numéro de série ou par Touchlink : refusé avec la ConBee | Code de `zigbee-herdsman` 11.3.0, adaptateur `deconz` | **Risque principal du jour J** : autre méthode à prouver avant |
| Sauvegarde du réseau : présente dans le code, mais « non prise en charge » d'après la [FAQ](https://www.zigbee2mqtt.io/guide/faq/) | Code et FAQ, contradictoires | Sauvegardée, sans compter dessus |
| Un équipement sur pile est `offline` après 25 h de silence, un équipement sur secteur après 10 min et un appel sans réponse | [Disponibilité](https://www.zigbee2mqtt.io/guide/configuration/device-availability.html) | Contacts et bouton signalés en 25 h au lieu de 7 jours |
| `GENERATE` donné par variable d'environnement serait relu à chaque démarrage, et produirait une nouvelle clé réseau | Code de Zigbee2MQTT 2.14.4 (`settings.js`, `zigbee.js`) | Ne jamais fixer la clé réseau par la pile (AD-7) |
| Le relevé de carte peut ralentir le réseau de 10 s à 2 min | [Documentation MQTT](https://www.zigbee2mqtt.io/guide/usage/mqtt_topics_and_messages.html) | Une fois par nuit |
| Aucun chiffre officiel de mémoire | Recherche sans résultat | Mesurer à la répétition. Même à 250 Mo, il resterait environ 375 Mo une fois deCONZ arrêté (545 + 82 - 250) |

## Story seam contracts

### Messages MQTT

`<ieee>` est l'adresse de l'équipement, par exemple `0x0017880109ae9a8c`.

| Topic | Sens | Usage |
| --- | --- | --- |
| `zigbee2mqtt/<ieee>` | Lu, retenu | État, mesures, `battery`, `last_seen`, `action` |
| `zigbee2mqtt/<ieee>/availability` | Lu, retenu | Disponibilité |
| `zigbee2mqtt/<ieee>/set` | Écrit | Commandes, comme aujourd'hui |
| `zigbee2mqtt/bridge/state` | Lu, retenu | Zigbee2MQTT en service ou non |
| `zigbee2mqtt/bridge/devices` | Lu, retenu | Équipements appairés, pour le hors inventaire |
| `zigbee2mqtt/bridge/request/networkmap` | Écrit | `{"type":"raw","routes":false}`, chaque nuit |
| `zigbee2mqtt/bridge/request/backup` | Écrit | Archive de Zigbee2MQTT, chaque nuit |

Le hub n'écrit sur aucun autre topic en story 1. L'ouverture de l'appairage viendra en story 2.

### API du hub

Aucune route ajoutée, aucune forme changée. Seules des valeurs s'ajoutent : mesures `mosquitto` et `zigbee2mqtt`, et une alerte pour chacune. `openapi.yaml`, Bruno, tests d'intégration et Playwright suivent au build.

### Scénarios du bouton

```yaml
  - alias: bouton-veilleuse
    nom: Bouton, appui simple
    quand:
      - { bouton: 01a29b0c-3c00-7b95-8c52-2f2ffe579791, appui: simple }
    actions:
      - { equipementId: 01a29939-22a8-78e8-8f4b-94ecc5b99574, inverser: true }  # Prise Veilleuse Bébé
  - alias: bouton-veilleuse-et-lampe
    nom: Bouton, appui double
    quand:
      - { bouton: 01a29b0c-3c00-7b95-8c52-2f2ffe579791, appui: double }
    actions:
      - { groupeId: 01a29a95-cd9b-736c-855c-e0f5ab36bfa5, inverser: true }      # Lumières Bébé
```

Chaque scénario recevra un UUID au build. Il apparaîtra avec les autres dans `GET /api/v1/scenarios` et pourra se désactiver à chaud.

## Data schema and migrations

### Configuration

Avant, puis après, pour la Lumière Salon :

```yaml
    protocole: deconz
    adresse: { uniqueid: "00:17:88:01:09:ae:9a:8c-0b" }
```

```yaml
    protocole: zigbee2mqtt
    adresse: { nom: "0x0017880109ae9a8c" }
```

L'adresse vient de la même MAC : la configuration entière s'écrit et se teste avant le jour J. Les seuils de `supervision.yaml` ne changent pas ; celui du lien faible (100) sera relu pendant l'observation, deCONZ et Zigbee2MQTT pouvant mesurer différemment.

### Pile Docker

| Service | Image | Réglages |
| --- | --- | --- |
| `mosquitto` | `eclipse-mosquitto`, celle des tests de bout en bout, épinglée par empreinte | Configuration dans le fichier compose, volume, **aucun port publié**, sauf si Domoticz lit les capteurs (AD-12) |
| `zigbee2mqtt` | `ghcr.io/koenkk/zigbee2mqtt` 2.14.4, épinglée par empreinte | Clé par son chemin `/dev/serial/by-id/…`, volume, sans privilège, groupe `dialout` |
| `hub` | Inchangée | Adresse du broker ; aucune dépendance bloquante vers les deux autres |

Réglages de Zigbee2MQTT, par variables d'environnement : adaptateur `deconz`, 115200 bauds, canal 15 comme aujourd'hui, `last_seen` en ISO 8601, états retenus, disponibilité active, recherche automatique de mises à jour des équipements coupée. La clé réseau est créée au premier démarrage, dans le volume.

### Sauvegarde

L'archive chiffrée du NAS reçoit `zigbee2mqtt.zip` : base des équipements, réseau et configuration, clé réseau comprise. Sans réponse de Zigbee2MQTT, le reste est sauvegardé et l'alerte `sauvegarde_en_echec` s'ouvre.

## Component and state flows

```mermaid
flowchart LR
  E[17 équipements Zigbee] <--> C[Clé ConBee III]
  C <--> Z[Zigbee2MQTT]
  Z <--> M[Mosquitto]
  M <--> H[Hub]
  H <--> T[Relais et box Tydom]
  D[deCONZ, arrêté] -. repli .- C
```

```mermaid
sequenceDiagram
  participant B as Bouton
  participant Z as Zigbee2MQTT
  participant H as Hub
  participant L as Lumières Bébé
  B->>Z: appui double
  Z->>H: action double, non retenue
  alt une lumière est allumée
    H->>L: éteindre les deux
  else toutes sont éteintes
    H->>L: allumer les deux
  end
  H->>H: journal, auteur scénario
```

| Panne | Équipements Zigbee | Volets, chauffage | Alerte après 5 min |
| --- | --- | --- | --- |
| Mosquitto arrêté | Injoignables | En service | `mosquitto` seule |
| Zigbee2MQTT arrêté ou clé débranchée | Injoignables | En service | `zigbee2mqtt` seule |
| Un équipement muet | Lui seul injoignable | En service | Celle de l'équipement, selon les règles actuelles |

## Invariants and decisions

### AD-1 — Réseau Zigbee neuf

- **Binds:** E04-REQ-01, ADR-0002
- **Prevents:** un réseau à moitié repris, dont les pannes seraient inexplicables.
- **Rule:** Zigbee2MQTT crée son propre réseau. Chaque équipement est réinitialisé et réappairé.
- **Why:** garder l'identité du réseau deCONZ n'est pas pris en charge et laisserait de côté les 10 équipements Aqara sur pile, les plus nombreux.

### AD-2 — L'adresse est l'IEEE, jamais un nom

- **Binds:** E04-REQ-01, 02
- **Prevents:** un renommage dans Zigbee2MQTT qui couperait un équipement.
- **Rule:** `adresse.nom` vaut l'adresse IEEE, nom que Zigbee2MQTT donne par défaut. Personne ne renomme un équipement dans Zigbee2MQTT ; les noms lisibles vivent dans `config/`.
- **Rule:** Les UUID ne changent pas : groupes, scénarios, niveaux mémorisés et application suivent sans migration.

### AD-3 — Une bascule = une PR

- **Binds:** E04-REQ-17, INV-7
- **Prevents:** une maison coupée entre deux passerelles, ou un retour arrière à reconstituer.
- **Rule:** Le code du hub est livré avant, sans effet visible. Une seule PR contient `equipements.yaml`, les scénarios du bouton et la pile. Elle est fusionnée le jour J ; son revert est le retour arrière.

### AD-4 — Le hub démarre sans broker

- **Binds:** E04-REQ-04, 05, INV-1
- **Prevents:** une panne de Mosquitto qui couperait aussi les volets et le chauffage.
- **Rule:** L'adaptateur se connecte en arrière-plan et réessaie sans fin. D'ici là, ses équipements sont injoignables et leurs commandes refusées.
- **Rule:** Un essai de connexion dure 5 s au plus, au lieu de 30 s par défaut. Constaté le 23/12/2026 : si le hub se reconnecte pendant que le broker s'arrête, il attend 30 s une réponse qui ne viendra pas.
- **Rule:** La pile n'impose aucun ordre bloquant au hub.

### AD-5 — Un message retenu n'est pas une preuve de vie

- **Binds:** E04-REQ-03, 08, 09
- **Prevents:** un capteur mort qui paraît vivant après chaque redémarrage, ou une lumière qui bascule toute seule.
- **Rule:** L'heure d'un état est `last_seen`, jamais celle de la réception.
- **Rule:** Un message retenu met à jour l'état, mais ne vaut ni accusé de commande, ni appui de bouton.

### AD-6 — Le bouton est un scénario

- **Binds:** E04-REQ-06 à 08, INV-6, ADR-0011
- **Prevents:** une règle cachée dans l'adaptateur, invisible au synoptique et au journal.
- **Rule:** Le vocabulaire des scénarios gagne le déclencheur `bouton` (`appui: simple` ou `double`) et l'action `inverser`. Les autres appuis sont ignorés.
- **Rule:** Inverser un groupe l'éteint si une seule lumière est allumée, sinon l'allume. Seules les lumières disponibles comptent.
- **Limite:** aujourd'hui, le bouton marche sans le hub. Après, il en dépend.

### AD-7 — Mosquitto et Zigbee2MQTT dans la pile du hub

- **Binds:** E04-REQ-14, 15, INV-2, INV-3, INV-7
- **Prevents:** des commandes hors de l'identité et du journal du hub.
- **Rule:** Mosquitto n'est joignable que sur le réseau Docker de la pile. Il n'a donc pas de mot de passe.
- **Rule:** Images épinglées par empreinte. La CI joue les parcours avec le vrai Mosquitto et le simulateur ; la vraie clé ne se teste que sur le Pi.
- **Rule:** La pile ne fixe jamais la clé réseau, ni en clair, ni par `GENERATE`.
- **Rule:** Les mises à jour de Zigbee2MQTT arrivent par Dependabot, **sans fusion automatique**, même mineures : elles touchent la radio de toute la maison.

### AD-8 — Interface de Zigbee2MQTT, provisoire

- **Binds:** E04-REQ-15, INV-3, INV-6
- **Prevents:** une seconde télécommande de la maison, sans journal.
- **Rule:** L'interface web de Zigbee2MQTT est ouverte sur le réseau de la maison, protégée par un jeton rangé dans Portainer, de la répétition à la fin de l'observation. Elle sert à ouvrir l'appairage et à suivre les équipements.
- **Rule:** Une PR la ferme ensuite. La story 2 prend le relais pour l'appairage.
- **Limite:** pendant ces semaines, une commande faite dans cette interface n'est pas au journal du hub, et le jeton circule en HTTP sur le réseau de la maison.

### AD-9 — Mêmes règles de supervision

- **Binds:** E04-REQ-09 à 13, OKR-5
- **Prevents:** des alertes à réapprendre, ou 17 alertes pour une seule panne.
- **Rule:** L'adaptateur fournit santé, carte et hors inventaire dans les formes actuelles. Les règles du socle ne changent pas.
- **Rule:** Mosquitto et Zigbee2MQTT ont chacun une mesure et une alerte. La panne de l'un suspend les alertes des équipements ; celle de Mosquitto suspend aussi celle de Zigbee2MQTT.
- **Rule:** La carte est relevée à 3 h UTC, comme aujourd'hui, avec 3 min d'attente au plus.

### AD-10 — La sauvegarde contient le réseau Zigbee

- **Binds:** E04-REQ-16, E01 AD-38
- **Prevents:** tout réappairer après la panne d'une carte SD.
- **Rule:** `zigbee2mqtt.zip` entre dans la liste fermée de l'archive, déjà chiffrée.
- **Limite:** la restauration du réseau sur une autre clé n'est pas garantie avec une ConBee. Avec la même clé, elle doit être essayée à la recette.

### AD-11 — deCONZ arrêté, pas supprimé

- **Binds:** E04-REQ-17, ADR-0002, OQ-9
- **Prevents:** un repli impossible, ou deux programmes sur la même clé.
- **Rule:** deCONZ et Zigbee2MQTT ne tournent jamais ensemble. Le conteneur, ses données et la variable `NESTOR_IA_DECONZ_CLE` restent en place jusqu'à l'arrêt de Domoticz (E12).

### AD-12 — Domoticz reste allumé pour trois usages, sans rien commander

- **Binds:** ADR-0002, étape 5
- **Prevents:** perdre les automatismes des volets et du chauffage, encore dans Domoticz jusqu'à la story 3.4.
- **Rule:** Le jour J attend la story 3.4 en service (VinZ & Caro, 23/12/2026). Domoticz reste allumé après le jour J pour le Linky, l'historique et les alertes d'ouverture (VinZ & Caro, 23/12/2026). Il ne commande plus aucun équipement. C'est un écart avec l'étape 5 de l'ADR-0002 ; il s'arrête quand NestorIA reprend ces trois usages.
- **Contrainte :** le Linky ne dépend pas du Zigbee. Les alertes d'ouverture et l'historique des températures, si : deCONZ arrêté, Domoticz ne reçoit plus les 9 capteurs.
- **À valider :** Domoticz lit ces 9 capteurs dans Mosquitto, par sa passerelle « MQTT Auto Discovery », avec un compte en lecture seule. Le port 1883 du Pi s'ouvre alors sur le réseau de la maison, et Zigbee2MQTT publie ses annonces de découverte. Les capteurs reprennent leur nom actuel : `Devices_Ouvertures.lua` les cherche par ce nom. À essayer à la répétition ; version de Domoticz à vérifier.
- **Sinon :** Domoticz ne garde que le Linky et l'ancien historique ; les alertes d'ouverture s'arrêtent jusqu'à la story 3.3 et aux notifications d'E06.
- **Proposé par la conception de la 3.4 (PR 105) :** une semaine d'observation de la 3.4 avant le jour J ; à confirmer.

## Plan de bascule

### Lots

| Lot | Contenu | Effet dans la maison |
| --- | --- | --- |
| 1. Hub prêt | AD-4 à AD-6, AD-9, AD-10, testés sur simulateur | Aucun |
| 2. Répétition | PR de bascule prête mais non fusionnée, pile d'essai, fiches complétées | 1 à 2 h sans Zigbee |
| 3. Jour J, après les stories 3.4 et 6.1 | Fusion, réappairage, recette, 2 semaines d'observation | Une demi-journée |

### Répétition, une semaine avant

Elle répond aux quatre inconnues : la réinitialisation d'une lampe Hue, le fonctionnement de la clé, la mémoire et le retour à deCONZ.

1. Sauvegarder deCONZ (Phoscon) et son dossier de données. Relever la version du firmware de la clé.
2. Arrêter deCONZ, démarrer la pile d'essai (Mosquitto et Zigbee2MQTT, volume jetable).
3. Appairer la prise TV D. et la Lumière TV G., puis mesurer la mémoire.
4. Arrêter la pile d'essai, redémarrer deCONZ, vérifier que les 15 autres équipements répondent.
5. Réappairer les deux équipements dans deCONZ.

**Risque :** la clé change de réseau pendant l'essai. Si deCONZ ne retrouve pas le sien, même en restaurant sa sauvegarde, il faut tout réappairer. Il vaut donc mieux garder l'après-midi libre et avoir le lot 1 déjà déployé : la répétition peut alors devenir le jour J.

### Jour J

| Étape | Action | On continue si |
| --- | --- | --- |
| 1 | Sauvegarder deCONZ, le hub et Domoticz ; piles neuves prêtes | Les trois fichiers existent |
| 2 | Désactiver la passerelle deCONZ de Domoticz, puis arrêter deCONZ | La clé est libre |
| 3 | Fusionner la PR de bascule ; Portainer met la pile à jour | Zigbee2MQTT est en ligne, les volets répondent |
| 4 | Appairer les 7 lumières et prises, de la plus proche de la clé à la plus lointaine | Chacune répond depuis le hub |
| 5 | Appairer les 10 équipements sur pile, à leur place dans la maison | Chacun remonte une mesure |
| 6 | Fermer l'appairage, faire la recette | Recette passée |

**Décision après l'étape 4 :** au moins 5 des 7 lumières et prises répondent 2 h après l'arrêt de deCONZ, sinon retour arrière. Pendant l'appairage, le hub ouvre une alerte par équipement encore absent : la liste des alertes sert de liste à cocher.

### Fiches des équipements

Méthodes : **Hue** = coupures de courant ou application Hue en Bluetooth, à prouver à la répétition ; repli par la suppression dans Phoscon *avant* d'arrêter deCONZ. **Prise** = bouton 5 s. **Aqara** = bouton 5 s jusqu'à la LED bleue, puis un appui court par seconde.

| Ordre | Équipement | Adresse | Modèle Zigbee2MQTT | Méthode |
| --- | --- | --- | --- | --- |
| 1 | Prise Lumière TV D. | `0x54ef441001179df0` | SP-EUC01 | Prise |
| 2 | Lumière TV G. | `0x001788010b22226a` | 9290024688 | Hue |
| 3 | Lumière Salon | `0x0017880109ae9a8c` | 9290022169 | Hue |
| 4 | Lumière Cuisine | `0x0017880109ad6a62` | 9290022169 | Hue, allumée au mur |
| 5 | Prise Veilleuse Bébé | `0x54ef441000212eb6` | SP-EUC01 | Prise |
| 6 | Lumière Bébé | `0x001788010b1d302f` | 9290024688 | Hue |
| 7 | Lumière Nous | `0x0017880109426670` | 929001821618 | Hue, allumée au mur |
| 8 | Temp+H Salon | `0x00158d00070503ec` | WSDCGQ11LM | Aqara |
| 9 | Temp+H Cuisine | `0x00158d0007089007` | WSDCGQ11LM | Aqara |
| 10 | Temp+H Chambre Nous | `0x00158d008c7a7ac1` | WSDCGQ11LM | Aqara |
| 11 | Temp+H Chambre Bébé | `0x00158d00070502c8` | WSDCGQ11LM | Aqara, pile neuve (38 %) |
| 12 | Temp+H Salle de bain | `0x00158d008c84d5b8` | WSDCGQ11LM | Aqara |
| 13 | Balcon D | `0x00158d0006c3c5a7` | MCCGQ11LM | Aqara |
| 14 | Balcon G | `0x00158d0006c3c52a` | MCCGQ11LM | Aqara |
| 15 | Fenêtre bébé | `0x00158d0006c3cb26` | MCCGQ11LM | Aqara |
| 16 | Porte | `0x00158d0006c3cba4` | MCCGQ11LM | Aqara |
| 17 | Interrupteur Veilleuse Bébé | `0x00158d0007b7f6fc` | WXKG11LM | Aqara |

L'ordre 1 à 7 suppose la clé au salon ; à ajuster à la répétition.

### Retour arrière

1. Faire le revert de la PR de bascule : le hub repasse à deCONZ, Mosquitto et Zigbee2MQTT quittent la pile.
2. Redémarrer deCONZ ; restaurer sa sauvegarde s'il ne retrouve pas son réseau.
3. Réappairer dans deCONZ chaque équipement déjà passé, puis réactiver la passerelle deCONZ de Domoticz.

Plus on avance dans le jour J, plus ce retour est long. C'est la raison du point de décision après les lampes.

## Recette

- [ ] Internet coupé, chacune des 7 lumières et prises s'allume et s'éteint ; « Toutes lumières » les éteint toutes.
- [ ] Les 5 climats et les 4 ouvertures remontent ; ouvrir puis fermer chaque ouverture se voit dans le hub.
- [ ] Bouton : un appui, puis deux.
- [ ] Le soir, les lampes s'allument et s'éteignent par leurs scénarios.
- [ ] Zigbee2MQTT arrêté 6 min : une seule alerte, un volet reste pilotable, tout revient seul.
- [ ] Hub redémarré : états présents, aucune lumière ne change.
- [ ] Le port 1883 du Pi est fermé (ou refuse toute écriture du compte de Domoticz, selon AD-12) ; l'appairage est fermé.
- [ ] Le lendemain : carte relevée, sauvegarde contenant `zigbee2mqtt.zip`, mémoire disponible d'au moins 150 Mo.
- [ ] Deux semaines sans régression, puis PR qui ferme l'interface de Zigbee2MQTT.

## Stack

| Nom | Version |
| --- | --- |
| `ghcr.io/koenkk/zigbee2mqtt` | 2.14.4 (01/12/2026), à relire au build |
| `eclipse-mosquitto` | 2.0.23, déjà utilisée par les tests |

## Spine impact and deferred

- Au build : `docs/hub/modele-donnees.md`, `docs/hub/api.md`, `docs/exploitation/deploiement.md`, `deploy/pi/README.md`, `openapi.yaml`, diagrammes Archify, et mode d'emploi du jour J dans le wiki.
- Vérification de conception : aucun module ajouté. Lien nouveau à déclarer : `sauvegarde` lit l'archive fournie par `z2m`. Contrôle Archify non lancé, aucun code n'étant modifié.
- Aucun ADR ajouté : la décision structurante est l'ADR-0002. Écart avec son étape 5 : Domoticz reste allumé pour trois usages (AD-12) ; à y noter au build.
- Obsolescence : `deploy/pi` à ajouter à Dependabot (AD-7).

### Story 2, cadrage

Un administrateur ouvre l'appairage depuis le hub pour 4 min au plus (Zigbee2MQTT accepte 254 s). L'équipement paraît hors inventaire avec un type proposé, et le hub donne les lignes à ajouter à `config/equipements.yaml`. L'ajout passe par une PR, comme tout changement de la maison : `config/` reste la seule source de vérité. L'écran viendra avec E06. Conception détaillée après la bascule.

## Assumptions

- Une lampe Hue se réinitialise sans pont ni télécommande Hue ; jamais essayé.
- deCONZ retrouve son réseau après l'essai de la clé avec Zigbee2MQTT ; jamais essayé.
- La mémoire de Zigbee2MQTT avec 17 équipements laisse au moins 150 Mo ; à mesurer.
- L'interface de Zigbee2MQTT fonctionne sur le Pi avec l'image arm64 et sans privilège ; à vérifier à la répétition.

## Open questions

Tranché par VinZ & Caro le 23/12/2026 : une répétition d'abord, puis le jour J une fois la story 3.4 en service et l'application 6.1 sur les téléphones.

1. **Ajout d'un équipement (story 2) ?** Recommandé : une PR de configuration, préparée par le hub.
2. **Capteurs Zigbee dans Domoticz (AD-12) ?** Recommandé : lecture seule par Mosquitto, pour garder les alertes d'ouverture et l'historique.
