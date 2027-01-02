---
title: "Conception technique de l'epic E01 : socle du hub (story deCONZ d'abord)"
template: arch-epic
status: draft
created: "2026-12-19"
updated: "2027-01-02"
sources:
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-les-vrais-equipements-zigbee-par-deconz.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub.md
  - _bmad-output/initiative-nestor-ia/plan-1-5-corrections-revue.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-des-groupes-natifs.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-connaitre-la-presence-et-la-connexion-par-la-freebox.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-superviser-les-equipements-la-carte-zigbee-et-le-raspberry-pi.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-lire-les-logs-du-hub-a-l-oeil.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-integrer-deconz-a-la-pile-nestor-ia.md
  - https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Zigbee_health.lua
  - https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Zigbee_map.lua
  - https://github.com/vzwingma/deCONZ-rest-plugin/blob/deploy/rest_topology.cpp
  - https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Freebox_LAN_statuts.lua
  - https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Devices_Telephones.lua
  - https://dev.freebox.fr/sdk/os/login
  - https://dev.freebox.fr/sdk/os/wifi
  - https://github.com/davlgd/freebox-openapi
  - https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Groupes_Lampes.lua
  - https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Devices_Lampes_Groupe.lua
  - _bmad-output/initiative-nestor-ia/initiative-nestor-ia.md
  - docs/hub/api.md
  - docs/hub/modele-donnees.md
  - docs/exploitation/deploiement.md
  - docs/architecture/adr/0006-deconz-transitoire.md
  - composants/hub/internal/api/api.go
  - composants/hub/internal/deconz/deconz.go
  - composants/hub/internal/z2m/z2m.go
  - composants/hub/internal/config/config.go
  - deploy/pi/docker-compose.yml
  - https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/global_data.lua
  - https://github.com/vzwingma/domotique/blob/master/_docker/envs/pi/domotique-compose.yml
---

# Conception technique de l'epic E01 : socle du hub

## Table of Contents

- [Context and inherited spine](#context-and-inherited-spine) : epic, story, OKR, invariants
- [Codebase grounding](#codebase-grounding) : modules Go livrés en story 1.1
- [Story seam contracts](#story-seam-contracts) : interface `Pilote`, routes, adresse `deconz`
- [Data schema and migrations](#data-schema-and-migrations) : YAML, inventaire réel
- [Component and state flows](#component-and-state-flows) : démarrage, commande, flux coupé, état incertain
- [Invariants and decisions](#invariants-and-decisions) : AD-1 à AD-10
- [Story 6 : fiabiliser le pilotage local](#story-6--fiabiliser-le-pilotage-local) : arrêt, broker, journal, jetons, API, AD-11 à AD-17
- [Story 2 : piloter des groupes](#story-2--piloter-des-groupes) : modèle, API, journal, AD-18 à AD-22
- [Story 3 : présence, Freebox et alertes](#story-3--présence-freebox-et-alertes) : relevé, modèle, API, déploiement, AD-23 à AD-31
- [Story 4 : supervision, cartes Zigbee, Raspberry Pi et NAS](#story-4--supervision-cartes-zigbee-raspberry-pi-et-nas) : règles d'alerte, API, sauvegarde, AD-32 à AD-42
- [Story 10 : deCONZ dans la pile du Pi](#story-10--deconz-dans-la-pile-du-pi) : service, bascule, sauvegarde, AD-49 à AD-53
- [Stack](#stack) : dépendance WebSocket
- [Spine impact and deferred](#spine-impact-and-deferred) : ce qui reste aux autres stories
- [Assumptions](#assumptions)
- [Open questions](#open-questions)

## Context and inherited spine

- Epic : [Le hub pilote en local des équipements simulés et la Freebox](../epic-socle-du-hub.md) (E01).
- Story détaillée ici : [Piloter les vrais équipements Zigbee par deCONZ](../tickets/story-piloter-les-vrais-equipements-zigbee-par-deconz.md), exigences E01-REQ-35, 36, 38, 39, 51, 52. Les stories de fiabilisation et des groupes ont leur section ([story 6](#story-6--fiabiliser-le-pilotage-local), [story 2](#story-2--piloter-des-groupes)), comme celle de la Freebox ([story 3](#story-3--présence-freebox-et-alertes)). La story de supervision a la sienne ([story 4](#story-4--supervision-cartes-zigbee-raspberry-pi-et-nas)).
- OKR : délai local (OKR-3), Passable < 500 ms, Bien ≤ 160 ms au p95 ; parité Domoticz (OKR-1).
- Invariants : local d'abord (INV-1), identité obligatoire (INV-3), journal complet (INV-6), déploiement industrialisé (INV-7).
- Pas d'`arch-spine` parent : l'architecture de référence est [docs/architecture/architecture.md](../../../../../docs/architecture/architecture.md) et les ADR. Décision liée : pilotage transitoire par deCONZ ([ADR-0006](../../../../../docs/architecture/adr/0006-deconz-transitoire.md)). Les `AD-n` de ce document commencent donc à AD-1.

## Codebase grounding

| Module livré | Rôle aujourd'hui | Ce que l'epic en fait |
| --- | --- | --- |
| `composants/hub/internal/api` | Routes `/api/v1`, interface `Pilote` (`Etat`, `Commander`), erreurs RFC 9457 | Même interface pour deCONZ ; 2 routes ajoutées |
| `composants/hub/internal/z2m` | Adaptateur MQTT : état, disponibilité, accusé par message d'état, remplacement (409) | Modèle à suivre pour `deconz` ; ses erreurs passent dans `modele` |
| `composants/hub/internal/modele` | Types, capacités, `Etat`, `Instantane`, règle du niveau mémorisé | Inchangé, sauf erreurs de pilotage partagées |
| `composants/hub/internal/config` | YAML `pieces`, `equipements`, protocole `zigbee2mqtt` seul, adresse `nom` | Protocole `deconz`, adresse `uniqueid` |
| `composants/hub/internal/simulateur`, `cmd/nestor-ia-sim` | Équipements `sim_` sur MQTT | Mode faux deCONZ (REST + WebSocket) |
| `composants/hub/internal/journal`, `jeton` | Journal des commandes, JWT EdDSA | Inchangés |
| `tests/bruno`, `tests/playwright`, `composants/hub/internal/integration` | Une requête, un test d'intégration, un parcours par route | Même règle pour les routes ajoutées |
| `deploy/pi/docker-compose.yml` | hub + Mosquitto + simulateur sur le Pi | Hub seul sur le Pi |

Existant à côté : deCONZ tourne sur le Pi dans le conteneur `deconz`, REST sur `192.168.1.83:9102`, WebSocket sur `9143` ([domotique-compose.yml](https://github.com/vzwingma/domotique/blob/master/_docker/envs/pi/domotique-compose.yml)).

## Story seam contracts

**Interface de pilotage.** `api.Pilote` reste le contrat entre l'API et les passerelles. Un aiguilleur `pilotage.Multi` choisit l'adaptateur par le `protocole` de l'équipement. Les erreurs `ErrInjoignable`, `ErrSansAccuse`, `ErrRemplacee` passent de `z2m` à `modele` ; chaque adaptateur renvoie ces mêmes erreurs.

**Hors inventaire.** Chaque adaptateur expose `HorsInventaire() []modele.Inconnu`. `Inconnu` contient `protocole`, `uniqueid`, `nomPasserelle`, `modele`, `fabricant`, `vuLe`.

**Routes ajoutées** (le détail entre dans `openapi.yaml` et [docs/hub/api.md](../../../../../docs/hub/api.md)) :

| Méthode | Route | Contrat | Réponses |
| --- | --- | --- | --- |
| GET | `/api/v1/pieces` | Champ `mesure` ajouté si la pièce a un `capteur_climat` : `{equipementId, temperature, humidite, misAJour}` | 200, 401 |
| GET | `/api/v1/equipements/hors-inventaire` | `{elements: [Inconnu]}` ; aucune commande possible | 200, 401 |

Les routes équipements et commandes ne changent pas ; `protocole` peut valoir `deconz`. Pas de `contract.yaml` : `openapi.yaml` est déjà le contrat machine.

**Contrat avec deCONZ** (lecture et état seulement) :

| Appel | Usage |
| --- | --- |
| `GET /api/<clé>/config` | lire `websocketport` |
| `GET /api/<clé>/lights`, `GET /api/<clé>/sensors` | correspondance `uniqueid` → id, état initial, hors inventaire |
| `PUT /api/<clé>/lights/<id>/state` | `{on}` ou `{on, bri}` |
| WebSocket `ws://<hôte>:<websocketport>` | événements `changed` et `added` |

## Data schema and migrations

Pas de base de données : les YAML de `config/` restent la source de vérité ([modele-donnees.md](../../../../../docs/hub/modele-donnees.md)).

| Champ | Valeurs possibles | Règle |
| --- | --- | --- |
| `protocole` | `zigbee2mqtt`, `deconz` | `deconz` reste le repli après E04 (OQ-9) |
| `adresse.uniqueid` | `^([0-9a-f]{2}:){7}[0-9a-f]{2}-[0-9a-f]{2}$` | MAC + endpoint, sans cluster, unique |

Correspondance des valeurs :

| Capacité | Ressource deCONZ | Conversion |
| --- | --- | --- |
| `marche` | `/lights` `state.on` | identique |
| `niveau` | `/lights` `state.bri` 1 à 254 | % = arrondi(bri × 100 / 254), minimum 1 ; bri = arrondi(% × 254 / 100) |
| `temperature` | ZHATemperature `state.temperature` | centièmes de °C ÷ 100 |
| `humidite` | ZHAHumidity `state.humidity` | centièmes de % ÷ 100 |
| `ouvert` | ZHAOpenClose `state.open` | identique, lecture seule |
| (pression) | ZHAPressure | ignorée (E01-REQ-52) |
| disponibilité | `state.reachable` (lumières), `config.reachable` (capteurs) | `true` disponible, `false` injoignable |

**Inventaire réel**, repris de `ZIGBEE_DEVICES` et `ZIGBEE_LUMIERES_MURALES` ([global_data.lua](https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/global_data.lua)) : 6 pièces (Salon, Cuisine, Chambre Nous, Chambre Bébé, Salle de bain, Entrée) et 16 équipements, tous pilotés par la story (décidé par VinZ & Caro le 19/12/2026).

| Type | Équipements |
| --- | --- |
| `lumiere` | Lumière Salon (murale), Lumière TV G., Lumière Cuisine (murale), Lumière Nous, Lumière Bébé |
| `prise` | Prise Lumière TV D., Prise Veilleuse Bébé |
| `capteur_climat` | Temp+H Salon, Cuisine, Chambre Nous, Chambre Bébé, Salle de bain |
| `capteur_ouverture` | Balcon D, Balcon G, Fenêtre bébé, Porte |

Le bouton « Interrupteur Veilleuse Bébé » (cluster Multistate Input) reste hors inventaire : il n'a pas d'état pilotable. Il y revient avec la story 4 (AD-43).

**Migration.** Les 5 équipements `sim_` et leurs 2 pièces passent de `config/` à `tests/config/`. `config/` reçoit l'inventaire réel avec de nouveaux UUID v7. Retour arrière : revert du commit, sans donnée à migrer.

## Component and state flows

```mermaid
sequenceDiagram
  participant C as Client (Bruno, appli)
  participant A as API du hub
  participant D as Adaptateur deCONZ
  participant Z as deCONZ (REST + WebSocket)
  C->>A: POST /equipements/{id}/commandes
  A->>D: Commander(id, capacité, valeur)
  D->>Z: PUT /lights/<n>/state {on, bri}
  Z-->>D: 200 success
  Z-->>D: WebSocket changed {state}
  D-->>A: état confirmé
  A-->>C: 200 {equipement, delaiMs}
  Note over D: sans preuve à l'échéance : 504 sans_accuse
```

```mermaid
stateDiagram-v2
  [*] --> Connexion
  Connexion --> Relecture: WebSocket ouvert
  Relecture --> Connecte: GET /lights et /sensors lus
  Connecte --> Coupe: WebSocket fermé
  Coupe --> Connexion: attente 1 s, 2 s, 4 s... 30 s
  note right of Coupe: équipements deconz injoignables
```

Un événement `added` relance la relecture. Une erreur REST (ressource absente, `reachable: false`) donne `503 injoignable`.

### État incertain après une commande deCONZ

L'incertitude est interne à l'adaptateur, par équipement. Elle rend le dernier état connu impropre à confirmer une commande ; elle ne rend pas à elle seule l'équipement injoignable et n'ajoute aucun champ public.

| Situation | Effet sur la confiance et sur la commande |
| --- | --- |
| Commande remplacée ou expirée avant le début du `PUT` | Rien n'a été envoyé ; la confiance ne change pas. Le résultat reste `409 remplacee` ou `504 sans_accuse`. |
| Commande remplacée ou expirée après le début du `PUT`, sans confirmation acquise | L'état devient incertain avant que l'envoi suivant puisse utiliser le cache. Un `200 success` REST, même tardif, ne lève pas cette incertitude. |
| Nouvelle commande émise sur un état incertain | Le cache ne déclenche pas le raccourci « déjà atteint » et ne complète pas les valeurs nécessaires à l'accusé. Il faut un `PUT` réussi et des événements WebSocket reçus après le début de cet envoi, couvrant ensemble toutes les valeurs attendues. Sinon, à l'échéance, `504 sans_accuse`. |
| Observation WebSocket fraîche de la même ressource, reçue après la mise en incertitude et la fin locale des envois en cause | Elle rétablit la confiance dès qu'elle couvre, seule ou avec d'autres observations fraîches, toutes les valeurs que les `PUT` non confirmés ont pu modifier. Un événement reçu pendant un ancien envoi, partiel ou de seule disponibilité ne suffit pas. |
| Relecture REST fraîche de la même ressource | Une lecture lancée après la mise en incertitude et la fin des envois locaux en cause peut rétablir la confiance si elle fournit toutes ces valeurs. Elle ne confirme aucune commande en cours ni passée. |

La reprise ne prend en compte que des observations retenues par les règles de fraîcheur de l'adaptateur. Une relecture déjà lancée ou un événement déjà reçu avant la fin locale de l'ancien envoi ne peut pas rétablir la confiance, pas plus qu'une preuve devenue antérieure à une nouvelle mise en incertitude. Une commande partie sur un état incertain garde ses règles d'accusé jusqu'à sa fin : le flux peut toujours l'accuser pendant son propre `PUT`, sous réserve du succès REST (AD-13). Si le flux est coupé, AD-4 reste prioritaire : la disponibilité ne revient qu'après la reconnexion et la relecture prévues.

**Cas de revue.** Le cache indique « éteint ». Un allumage est envoyé, puis remplacé avant tout accusé ; l'extinction suivante reçoit `200 success` de deCONZ. Le hub rend `409 remplacee` pour l'allumage et ne confirme pas l'extinction sur ce seul retour REST. Un événement `changed` frais portant `on=false` peut la confirmer ; une relecture portant la même valeur peut rétablir la confiance, mais sans cet événement l'extinction finit en `504 sans_accuse`. Voir la [revue des corrections de la story deCONZ](../../../plan-1-5-corrections-revue.md#review-triage-log).

## Invariants and decisions

### AD-1 — Une passerelle, un adaptateur
- **Binds:** E01-REQ-35, E01-REQ-36, OQ-9
- **Prevents:** un code d'API qui dépend de deCONZ ou de Zigbee2MQTT.
- **Rule:** Le paquet `deconz` implémente `api.Pilote`. L'aiguilleur `pilotage.Multi` route chaque commande par le `protocole`. Le hub démarre un adaptateur seulement si un équipement déclaré utilise son protocole.

### AD-2 — Adresse deCONZ sans cluster
- **Binds:** E01-REQ-39, E01-REQ-51
- **Prevents:** trois entrées YAML pour un seul capteur climat.
- **Rule:** `adresse.uniqueid` contient la MAC et l'endpoint. L'adaptateur rattache chaque ressource dont le `uniqueid` vaut cette valeur ou commence par cette valeur suivie de `-`.

### AD-3 — Accusé par le flux d'événements
- **Binds:** E01-REQ-35, OKR-3
- **Prevents:** une confirmation donnée avant que l'ampoule change d'état.
- **Rule:** L'adaptateur confirme une commande après un `PUT` réussi et une observation WebSocket des valeurs demandées. Si un état fiable au début de l'envoi satisfait déjà toutes ces valeurs, le `PUT` réussi suffit tant qu'aucune observation contraire n'invalide ce raccourci. Voir [les règles de reprise](#état-incertain-après-une-commande-deconz).
- **Rule:** Le délai d'accusé (2 s par défaut) couvre le `PUT` et l'attente de confirmation. La voie nominale n'ajoute aucune lecture REST. Le contrat de `delaiMs`, de la réception de la commande à son accusé, ne change pas.
- **Why:** la réponse `success` du `PUT` dit seulement que deCONZ a accepté la requête. Reprendre un état observé ne garantit pas qu'un `PUT` expiré ne sera pas traité plus tard : deCONZ ne confirme pas son annulation. [ASSUMPTION: l'événement arrive sous 160 ms au p95 sur le Pi ; à mesurer.]

### AD-4 — Flux coupé, équipements injoignables
- **Binds:** E01-REQ-36
- **Prevents:** une commande confirmée sur un état périmé.
- **Rule:** IF le WebSocket se ferme, THEN l'adaptateur marque chaque équipement `deconz` injoignable. L'adaptateur se reconnecte avec une attente de 1 s doublée jusqu'à 30 s. Après reconnexion, l'adaptateur relit `/lights` et `/sensors` avant de rétablir la disponibilité.

### AD-5 — deCONZ en lecture et état seulement
- **Binds:** E01-REQ-38
- **Prevents:** une modification de la configuration, des appairages ou des groupes de deCONZ.
- **Rule:** Le client deCONZ expose uniquement `GET` et `PUT .../lights/<id>/state`. Un test d'intégration vérifie le journal des requêtes du faux deCONZ en fin de session.

### AD-6 — Clé deCONZ jamais visible
- **Binds:** story, limite « clé jamais au journal », INV-6
- **Prevents:** une fuite de la clé par un message d'erreur Go qui recopie l'URL.
- **Rule:** Le client remplace la clé par `***` dans chaque erreur et chaque log. La clé vient de `NESTOR_IA_DECONZ_CLE`, définie dans Portainer, jamais dans le dépôt.

### AD-7 — Une image de production, une image de test [ADOPTED]
- **Binds:** INV-7, E01-REQ-39
- **Prevents:** des équipements `sim_` injoignables sur le Pi, des données de test dans l'image de production, ou des équipements réels dans la CI.
- **Rule:** L'image publiée `nestor-ia-hub` (cible `hub`) contient seulement `config/` (la maison). L'image de test `nestor-ia-hub-tests` (cible `hub-tests`) reprend les couches de `hub` et ajoute `tests/config/` en `/config-tests`, choisie par `NESTOR_IA_CONFIG` ; la CI la construit pour la pile e2e et ne la publie jamais. Revu par VinZ & Caro le 21/12/2026 (revue de la PR 35) : remplace « deux configurations dans la même image ».

### AD-8 — Pile du Pi réduite au hub [ADOPTED]
- **Binds:** INV-1, INV-2
- **Prevents:** des conteneurs inutiles sur un Pi 3 à 1 Go.
- **Remplacement validé:** AD-49 (story 10, 02/01/2027), effectif à la bascule de la pile.
- **Rule:** Jusqu'à E04, la pile `nestor-ia` du Pi contient seulement le hub (validé par VinZ & Caro le 19/12/2026). Mosquitto et le simulateur restent dans la surcharge e2e. Le hub joint deCONZ par `NESTOR_IA_DECONZ_URL`, valeur par défaut `http://192.168.1.83:9102`.

### AD-9 — Faux deCONZ dans le simulateur [ADOPTED]
- **Binds:** E01-REQ-46 à 48, vérifications de la story
- **Prevents:** des tests qui dépendent du vrai deCONZ.
- **Rule:** `nestor-ia-sim deconz` sert l'API REST et le WebSocket de deCONZ avec des données fixes, écrites d'après la documentation deCONZ puis calées sur un relevé `GET /lights` et `/sensors` du Pi. Le faux deCONZ journalise chaque requête reçue. Les tests d'intégration démarrent le même code en mémoire.

### AD-10 — Adaptateur deCONZ isolé, retirable d'un bloc [ADOPTED]
- **Binds:** ADR-0006, OQ-9, exigence de VinZ & Caro du 19/12/2026
- **Prevents:** du code deCONZ dispersé dans l'API, la configuration ou le modèle, difficile à retirer après la bascule Zigbee2MQTT.
- **Rule:** Tout le code propre à deCONZ vit dans `composants/hub/internal/deconz/` et `composants/hub/internal/deconz/faux/`.
- **Rule:** Aucun autre paquet n'importe `deconz`, sauf `cmd/nestor-ia-hub` et `cmd/nestor-ia-sim` pour l'enregistrement.
- **Rule:** Le paquet `deconz` enregistre son protocole et la validation de son adresse auprès de `config` ; `config` ne connaît pas le format `uniqueid`.
- **Rule:** Les requêtes Bruno et parcours propres à deCONZ sont dans des sous-dossiers `deconz/`.
- **Why:** retirer deCONZ revient à supprimer ces dossiers, une ligne d'enregistrement par commande et les entrées `deconz` des YAML. Un test d'architecture (`go list -deps`) vérifie la règle d'import. Le retrait a lieu à l'arrêt de deCONZ, un mois après la bascule (OQ-9), pas à la bascule elle-même.

Vérification : AD-3 seul touche OKR-3. Le hub mesuré en story 1.1 ajoute 6,6 ms au p95 ; le reste dépend de deCONZ, mesuré à 161 ms par Domoticz. Bien (≤ 160 ms) n'est donc pas garanti et se mesure sur le Pi, sur la Prise Veilleuse Bébé, l'équipement de la mesure Domoticz (dit par VinZ & Caro le 19/12/2026) ; Passable (< 500 ms) est tenu. Aucun AD n'ouvre de port entrant ni n'exige internet.

## Story 6 : fiabiliser le pilotage local

Story : [Fiabiliser le pilotage local du hub](../tickets/story-fiabiliser-le-pilotage-local-du-hub.md), exigences E01-REQ-57 à 76. Conception validée par VinZ & Caro le 21/12/2026, avec le format du journal inchangé (AD-14). Elle passe avant les groupes (décision du 20/12/2026).

### Constats dans le code livré

Relevé au commit `89573c8`, après la story deCONZ. Les 20 exigences restent à faire.

| Exigence | Ce que fait le code aujourd'hui |
| --- | --- |
| Arrêt propre (57) | `servir` rend la main dès l'appel à `Shutdown` : les passerelles et le journal se ferment pendant qu'une commande attend son accusé ; son résultat est perdu. Touche aussi le Pi (deCONZ) |
| Retour du broker (58) | Après une coupure, seul un message de disponibilité rétablit un équipement ; un message d'état ne suffit pas |
| Broker absent (59) | En reconnexion, la bibliothèque MQTT abandonne le message sans erreur : la commande finit en 504 au lieu de 503 |
| Abonnement (60) | Un délai dépassé n'est pas consigné ; le hub se dit connecté alors qu'il n'entend rien |
| Accusé daté (61) | L'attente est ouverte avant l'envoi : un état plus ancien peut confirmer la commande |
| Horloge (62) | Aucune tolérance : un Pi en retard d'une seconde refuse un jeton neuf |
| Journal borné (63) | Chemin et motif écrits en entier |
| Journal tronqué (64) | La ligne coupée est ignorée à la lecture, mais l'entrée suivante s'écrit à sa suite et devient illisible |
| Journal avant commande (65) | Écriture après la commande ; un échec est seulement consigné |
| Clé atomique (66) | Une écriture interrompue laisse un fichier partiel qui bloque chaque démarrage suivant |
| Délai d'accusé (67) | Une valeur illisible est remplacée en silence par 2 s |
| Validité négative (68) | Le hub émet un jeton déjà expiré |
| 405, 413, reste du corps (69 à 71) | 404, 400, et commande exécutée malgré le reste |
| Équipements invalides (72) | Une liste vide et deux noms identiques sont acceptés |
| Contrat unique (73) | Deux copies identiques : `composants/hub/internal/api/openapi.yaml` et `docs/hub/openapi.yaml` |
| Actions épinglées (74) | Une seule manque : `actions/upload-artifact@v7` dans `hub.yml` |
| Simulateur (75), aide (76) | Second arrêt : panique ; `-h` : code de sortie 1 |

### API

Aucune route ajoutée. Réponses ajoutées à `openapi.yaml` et à [docs/hub/api.md](../../../../../docs/hub/api.md) :

| Statut | `motif` | Cas | Journalisé |
| --- | --- | --- | --- |
| 405 + en-tête `Allow` | `methode_non_prevue` | Route existante, méthode non prévue, jeton valide. Sans jeton : 401 | Non (401 : oui) |
| 413 | `corps_trop_grand` | Corps de commande de plus de 4 096 octets | Oui, refus |
| 400 | `requete_invalide` (existant) | Données après l'objet JSON | Oui, refus |
| 503 | `journal_indisponible` | Le contrôle du journal échoue avant l'envoi ; rien n'est envoyé à l'équipement | Non, par nature ; consigné dans les logs du conteneur |

Les motifs existants ne changent pas. `GET /api/v1/journal` rend toujours une entrée par commande.

### Modèle de données

Journal (`journal.jsonl`) : format, champs et valeurs inchangés, une ligne par commande.

Configuration : `equipements.yaml` déclare au moins un équipement ; le `nom` d'un équipement devient unique dans toute la maison. `config/` et `tests/config/` respectent déjà ces deux règles.

### Déploiement

| Réglage | Valeur | Raison |
| --- | --- | --- |
| `NESTOR_IA_DELAI_ACCUSE` | Plus de 0 s et moins de 15 s ; 2 s par défaut | Refus de démarrer sinon, variable nommée |
| `stop_grace_period` du service `hub` | 20 s (Docker : 10 s par défaut) | Laisse finir une commande avec le délai d'accusé maximal |

Pas de nouvelle image, de nouveau port ni de variable à ajouter dans Portainer. Le contrat unique reste `composants/hub/internal/api/openapi.yaml`, embarqué dans le hub ; `docs/hub/openapi.yaml` est supprimé. La CI vérifie qu'il n'y a qu'un `openapi.yaml` et que chaque action est épinglée par empreinte.

### Commande et arrêt

```mermaid
sequenceDiagram
  participant C as Client
  participant A as API du hub
  participant J as Journal
  participant P as Passerelle
  C->>A: POST commande (valide)
  A->>J: contrôle préalable (AD-14)
  alt journal indisponible
    A-->>C: 503 journal_indisponible, rien n'est envoyé
  else journal prêt
    A->>P: Commander
    Note over A,P: SIGTERM ici : nouvelles requêtes refusées, celle-ci continue
    P-->>A: accusé, ou erreur
    A->>J: ligne de résultat
    A-->>C: réponse
  end
  Note over A,P: arrêt : API, puis passerelles, puis journal
```

### Décisions

#### AD-11 — Arrêt dans l'ordre, commandes comprises
- **Binds:** E01-REQ-57, INV-6
- **Prevents:** un résultat perdu et un journal fermé pendant une commande.
- **Rule:** `servir` attend la fin de `Shutdown` avant de fermer les passerelles, puis le journal. L'attente maximale vaut le délai d'accusé plus 3 s.

#### AD-12 — Connexion MQTT : même règle que deCONZ (AD-4)
- **Binds:** E01-REQ-58, 59, 60
- **Prevents:** un équipement bloqué injoignable, ou un hub sourd qui se dit connecté.
- **Rule:** L'adaptateur `z2m` est connecté seulement quand la liaison est ouverte et l'abonnement confirmé. Sinon, chaque équipement est injoignable, et une commande reçoit 503 sans publication.
- **Rule:** À la coupure, une commande en attente reçoit 503. Au retour, chaque disponibilité repart à `inconnue`, puis suit le premier message reçu.
- **Rule:** IF l'abonnement n'est pas confirmé en 5 s, THEN l'adaptateur consigne une erreur et recommence toutes les 5 s. Le nouvel essai va plus loin que E01-REQ-60 : sans lui, le hub resterait sourd jusqu'à la coupure suivante.

#### AD-13 — Accusé postérieur à l'envoi
- **Binds:** E01-REQ-61
- **Prevents:** une commande confirmée par un état antérieur.
- **Rule:** Un état confirme une commande seulement s'il est reçu après le début de l'envoi (publication MQTT, `PUT` deCONZ). Un message MQTT retenu ne confirme jamais.
- **Why:** le début de l'envoi, pas sa fin : l'accusé peut arriver avant que l'envoi rende la main. Pour deCONZ, le raccourci « déjà atteint » reste réservé à un état fiable au début de l'envoi (AD-3).
- **Limite:** un état émis avant la commande mais reçu juste après l'envoi reste indiscernable ; ni Zigbee2MQTT ni deCONZ ne donnent de numéro de commande.

#### AD-14 — Journal contrôlé avant la commande [ADOPTED]
- **Binds:** E01-REQ-65, INV-6
- **Prevents:** des commandes exécutées sans trace tant que le journal est en panne.
- **Rule:** Avant l'envoi, le hub vérifie que le fichier du journal s'ouvre en écriture et que son volume a au moins 1 Mio libre. Sinon, il refuse la commande (503 `journal_indisponible`).
- **Rule:** IF l'écriture d'une entrée échoue, THEN le hub garde cette entrée et la réécrit avant toute autre. Tant qu'elle ne passe pas, il refuse les commandes.
- **Limite acceptée:** une panne qui survient entre le contrôle et l'écriture laisse passer une commande ; son entrée est gardée en mémoire, et perdue seulement si le hub redémarre avant la réparation. E01-REQ-65 est donc tenue en partie.
- **Why:** choix de VinZ & Caro le 21/12/2026, contre deux lignes par commande (`en_cours`, puis résultat) : la fiche interdit de changer le format du journal. L'identifiant qui rattache les membres à la commande d'un groupe est laissé à la story groupes.

#### AD-15 — Journal borné et réparé à l'ouverture
- **Binds:** E01-REQ-63, 64
- **Prevents:** un journal gonflé par un client, ou une entrée collée à une ligne coupée.
- **Rule:** `journal.Ecrire` tronque à 200 caractères `action` et `motif`, et aussi `equipementId`, `capacite` et une `valeur` textuelle, qui viennent du client. Ces trois champs vont plus loin que E01-REQ-63.
- **Rule:** IF le fichier ne finit pas par un saut de ligne, à l'ouverture ou après une écriture ratée, THEN le journal en écrit un avant l'entrée suivante.

#### AD-16 — Tolérance d'horloge sur l'émission seulement
- **Binds:** E01-REQ-62, ADR-0005
- **Prevents:** un jeton expiré accepté 5 minutes de plus.
- **Rule:** Le hub accepte un jeton émis au plus 5 minutes dans le futur. L'expiration reste stricte : l'option `WithLeeway` de la bibliothèque JWT, qui assouplit les deux, n'est pas utilisée.

#### AD-17 — Clé des jetons écrite puis mise en place
- **Binds:** E01-REQ-66
- **Prevents:** une clé partielle, ou une clé existante écrasée.
- **Rule:** `jeton.Generer` écrit un fichier temporaire (0600) dans le même dossier, le synchronise, puis le met en place par un lien qui échoue si la clé existe. Le fichier temporaire est toujours supprimé.

### Sans décision à prendre

Appliquées comme écrites dans la fiche : délai d'accusé, validité négative, corps, configuration, actions, simulateur et aide (67, 68, 70 à 72, 74 à 76). Piège relevé pour 405 : déclarer une route sans méthode à côté de `GET /equipements/{id}` fait paniquer le routeur Go au démarrage (essayé avec `hors-inventaire`) ; la réponse 405 se calcule donc depuis la table des routes.

### Vérification de conception

- Graphify (appelants) : `Ecrire` n'est appelé que par `api.journaliser`, `Verifier` que par `api.authentifier`, `Generer` par `executer` et `chargerOuCreerCle`. Les changements restent dans `api`, `journal`, `jeton`, `config`, `z2m`, `deconz`, `simulateur` et les deux commandes.
- Archify (état de base) : 0 erreur, 7 liens non déclarés, 3 modules non cartographiés. La conception n'ajoute ni module ni lien, donc aucun changement de diagramme.

## Story 2 : piloter des groupes

Story : [Piloter des groupes natifs](../tickets/story-piloter-des-groupes-natifs.md), exigences E01-REQ-12 à 15. **Validée par VinZ & Caro le 21/12/2026**, avant tout code. Le modèle et les routes ont été validés dans leurs grandes lignes le 19/12/2026 ([modele-donnees.md](../../../../../docs/hub/modele-donnees.md#groupes-groupesyaml-story-12), [api.md](../../../../../docs/hub/api.md#routes)). Cette section les complète et signale chaque écart.

### Constats dans l'existant

| Constat | Source | Conséquence |
| --- | --- | --- |
| « Lumières Salon » contient une prise (Lumière TV D.) et la Lumière Cuisine ; « Toutes lumières » contient deux prises | `Groupes_Lampes.lua` | Ces deux prises alimentent des lumières : elles prennent le type `lumiere_switch` (AD-18) |
| Niveau envoyé à un groupe : la prise TV s'allume au-dessus de 0 %, s'éteint à 0 % | `Groupes_Lampes.lua` | Même règle dans le hub pour toute lumière sans variation (AD-20) |
| Un groupe Domoticz se réaligne seulement si tous ses membres ont le même niveau, sinon il garde une valeur périmée | `verifyGroupeFromItem` | La fiche attribue à ce script la règle « allumé si un membre l'est » : le script ne fait pas cela (AD-19) |
| Les lumières Cuisine, Salon et Nous sont `murale` : coupées au mur, elles sont injoignables, et c'est normal | `config/equipements.yaml`, E01-REQ-43 | Sans règle, « tout éteindre » serait en échec presque chaque soir (AD-21) |
| deCONZ garde le dernier `on` d'une lumière devenue injoignable | adaptateur `deconz` : la disponibilité ne modifie pas l'état | Une lumière coupée au mur compterait comme allumée (AD-19) |
| Une requête abandonnée par le client annule la commande en cours | `deconz.Commander`, `z2m.Commander` | Un téléphone qui perd le Wi-Fi arrêterait « tout éteindre » en route (AD-20) |
| deCONZ accepte 20 tâches en attente, puis répond « occupé » | `de_web_plugin.cpp`, `MaxTasks = 20` (dépôt amont, lu le 21/12/2026) | 7 lumières, 2 tâches au plus chacune : 14 tâches, l'envoi simultané passe |

### Modèle de données

`config/groupes.yaml`, troisième fichier obligatoire, éventuellement avec une liste vide (`groupes: []`). Il entre dans l'empreinte et dans `GET /api/v1/configuration`.

| Champ | Type | Obligatoire | Valeurs possibles |
| --- | --- | --- | --- |
| `id` | UUID | oui | unique parmi pièces, équipements et groupes |
| `alias` | texte | non | unique parmi tous les objets |
| `nom` | texte | oui | 1 à 64 caractères, **unique parmi les groupes** (ajout) |
| `famille` | énumération | oui | `lumieres`, `prises` ; `volets` arrive avec le type `volet` en E02 et reste refusé d'ici là |
| `pieceId` | UUID | non | pièce déclarée ; absent si le groupe couvre plusieurs pièces |
| `membres` | liste d'UUID | oui | au moins 1, sans doublon ; équipements admis par la famille, ou groupes de la même famille |

| Famille | Types admis | Capacités du groupe |
| --- | --- | --- |
| `lumieres` | `lumiere`, `lumiere_switch` | `marche` ; `niveau` si au moins un équipement final l'a |
| `prises` | `prise` | `marche` |

Refus au démarrage, avec fichier et ligne : membre inconnu, membre d'une autre famille, doublon, groupe circulaire. Le cycle est nommé en entier : `groupe circulaire : Toutes → Salon → Toutes`.

**`config/equipements.yaml`** : « Prise Lumière TV D. » et « Prise Veilleuse Bébé » passent du type `prise` à `lumiere_switch` (AD-18). Leur `id`, leur nom, leur adresse et leur pilotage ne changent pas ; seul le champ `type` renvoyé par l'API change.

**Contenu pour la maison** : deux groupes repris de Domoticz, et « Lumières Bébé » demandé par VinZ & Caro. Les groupes de volets attendent E02.

```yaml
groupes:
  - id: 01a29a8d-317c-7e5c-aeff-548f0d79282c
    alias: lumieres-salon
    nom: Lumières Salon
    famille: lumieres            # pas de pieceId : la cuisine en fait partie
    membres:
      - 01a29939-1fb5-70e7-9123-6dc433b1ca2f # Lumière TV G.
      - 01a29939-2004-7478-96f6-7f44d47eda0f # Prise Lumière TV D.
      - 01a29939-1f6a-75dd-a64a-0e4ad3174b00 # Lumière Salon
      - 01a29939-2132-7bd4-9152-0b5e7a0411bf # Lumière Cuisine
  - id: 01a29a95-cd9b-736c-855c-e0f5ab36bfa5
    alias: lumieres-bebe
    nom: Lumières Bébé
    famille: lumieres
    pieceId: 01a29939-1e9a-78f4-b6d0-ffd1e4e6ea57 # Chambre Bébé
    membres:
      - 01a29939-2257-7d83-92fc-0b7c59303399 # Lumière Bébé
      - 01a29939-22a8-78e8-8f4b-94ecc5b99574 # Prise Veilleuse Bébé
  - id: 01a29a8d-3214-7493-a25f-c2b0016f1578
    alias: toutes-lumieres
    nom: Toutes lumières
    famille: lumieres
    membres:
      - 01a29a8d-317c-7e5c-aeff-548f0d79282c # groupe Lumières Salon
      - 01a29a95-cd9b-736c-855c-e0f5ab36bfa5 # groupe Lumières Bébé
      - 01a29939-21c3-7bda-bcb8-d6098f2eb3f4 # Lumière Nous
```

`tests/config/groupes.yaml` : « Lumières du salon » (une lumière Zigbee2MQTT et une lumière deCONZ) et « Toutes les lumières » (ce groupe et le plafonnier) : les 3 lumières simulées de la fiche, sur les deux passerelles.

### API

| Méthode | Route | Réponses |
| --- | --- | --- |
| GET | `/api/v1/groupes` | 200 `{groupes: [Groupe]}`, 401 |
| GET | `/api/v1/groupes/{id}` | 200 `Groupe`, 401, 404 |
| POST | `/api/v1/groupes/{id}/commandes` | 200, 207, 400, 401, 404, **413**, 422, **503** |

En gras, ce qui s'ajoute au tableau du 19/12 : 413 (`corps_trop_grand`) et 503 (`journal_indisponible`, rien n'est envoyé) viennent de la story 6. Le corps de la commande est celui d'un équipement. Les routes équipements ne changent pas.

**`Groupe`** :

```json
{
  "id": "01a29a8d-317c-7e5c-aeff-548f0d79282c",
  "alias": "lumieres-salon",
  "nom": "Lumières Salon",
  "famille": "lumieres",
  "membres": ["01a29939-1fb5-…", "01a29939-2004-…", "01a29939-1f6a-…", "01a29939-2132-…"],
  "equipementIds": ["01a29939-1fb5-…", "01a29939-2004-…", "01a29939-1f6a-…", "01a29939-2132-…"],
  "capacites": ["marche", "niveau"],
  "etat": {
    "marche": { "valeur": true, "mixte": true },
    "niveau": { "mixte": true, "min": 20, "max": 80 }
  },
  "indisponibles": ["01a29939-2132-…"]
}
```

- `membres` reprend le YAML ; `equipementIds` donne les équipements finals, sans doublon.
- `marche.valeur` : `true` si au moins un équipement est allumé. `mixte` : `true` s'ils diffèrent.
- `niveau` : `{mixte: false, valeur}` si tous ont le même niveau mémorisé, sinon `{mixte: true, min, max}`.
- Une capacité sans aucune valeur connue est absente de `etat`.

**Réponse d'une commande** (207 ici, car la Lumière TV D. n'a pas confirmé) :

```json
{
  "commandeId": "01a29a90-…",
  "groupe": { "…": "état après la commande" },
  "resultats": [
    { "equipementId": "01a29939-1fb5-…", "resultat": "succes", "delaiMs": 41.2 },
    { "equipementId": "01a29939-2004-…", "resultat": "echec", "motif": "sans_accuse" },
    { "equipementId": "01a29939-1f6a-…", "resultat": "succes", "delaiMs": 63.0 },
    { "equipementId": "01a29939-2132-…", "resultat": "refus", "motif": "coupee_au_mur" }
  ],
  "delaiMs": 2003.5
}
```

| Statut | Cas |
| --- | --- |
| 200 | Chaque équipement a confirmé, ou est une lumière murale coupée au mur |
| 207 | Au moins un équipement en échec, même si tous le sont ; `resultats` dit lesquels |

Motifs par membre : `injoignable`, `sans_accuse`, `remplacee` (existants), `coupee_au_mur` (nouveau). `delaiMs` du groupe va de la réception à la fin du dernier membre.

### Journal

Deux champs facultatifs s'ajoutent, `commandeId` et `groupeId`. Une commande unitaire ne les porte pas : ses lignes ne changent pas. Exemple, « Toutes les lumières » éteintes sur 3 équipements, 1 + 3 lignes :

| `action` | `groupeId` | `equipementId` | `commandeId` | `resultat` | `motif` |
| --- | --- | --- | --- | --- | --- |
| `commande` | — | lumière | C1 | `succes` | |
| `commande` | — | lumière deCONZ | C1 | `succes` | |
| `commande` | — | plafonnier | C1 | `echec` | `sans_accuse` |
| `commande_groupe` | Toutes les lumières | — | C1 | `echec` | `membres_en_echec` |

Une commande de groupe refusée avant l'envoi (404, 400, 413, 422) donne une seule ligne `commande_groupe`, sans `commandeId`. Un ancien journal se relit tel quel ; un hub revenu en arrière ignore les deux champs.

### Déploiement

Aucune variable, aucun port, aucune image ni étape Portainer en plus : `config/groupes.yaml` est copié dans l'image avec le reste de `config/`. Retour arrière : revert du commit. Après la fusion, la recette se fait sur le Pi avec « Lumières Salon » ; elle allume et éteint de vraies lumières, donc à une heure choisie par VinZ & Caro. Le mode d'emploi va dans la page Exploitation du wiki.

### Commande d'un groupe

```mermaid
sequenceDiagram
  participant C as Client
  participant A as API du hub
  participant J as Journal
  participant P as Pilotage
  participant E as Équipements finals
  C->>A: POST /groupes/{id}/commandes
  A->>J: contrôle préalable (AD-14)
  A->>P: commander le groupe
  par chaque équipement final, une seule fois
    P->>E: sa commande
    E-->>P: accusé, ou échec après 2 s
  end
  P-->>A: un résultat par équipement
  A->>J: N lignes de membre, puis la ligne du groupe
  A-->>C: 200 ou 207
```

### Décisions

#### AD-18 — Une prise qui alimente une lumière est une `lumiere_switch` [ADOPTED]
- **Binds:** E01-REQ-12, OKR-1
- **Prevents:** des groupes Domoticz impossibles à reproduire, ou une prise quelconque admise dans un groupe de lumières.
- **Rule:** Un groupe `lumieres` n'admet que `lumiere` et `lumiere_switch`, un groupe `prises` que `prise`. « Prise Lumière TV D. » et « Prise Veilleuse Bébé » deviennent `lumiere_switch`.
- **Why:** VinZ & Caro, 21/12/2026 : « Toutes lumières » allume aussi les interrupteurs qui pilotent une lumière, et « TV D. » en est un. Le modèle du 19/12 définit déjà `lumiere_switch` ainsi ; sa règle « même famille » reste donc intacte.

#### AD-19 — État calculé à la lecture, sur les équipements disponibles
- **Binds:** E01-REQ-14
- **Prevents:** un état de groupe périmé, ou une commande émise par un recalcul.
- **Rule:** Le hub ne stocke pas l'état d'un groupe. Il le calcule à chaque lecture, à partir des équipements finals `disponible`. Les autres sont listés dans `indisponibles`.
- **Rule:** `marche.valeur` vaut `true` si au moins un équipement disponible est allumé ; `mixte` signale la différence.
- **Why:** cela réunit la fiche (« allumé si un membre l'est ») et le modèle du 19/12 (« mixte, minimum et maximum »). Un bouton unique sait ainsi quoi proposer : éteindre si quelque chose est allumé.

#### AD-20 — Une commande par équipement final, toutes en même temps
- **Binds:** E01-REQ-12, E01-REQ-15, INV-1
- **Prevents:** une lumière commandée deux fois, un membre muet qui retarde les autres, ou un « tout éteindre » interrompu.
- **Rule:** `pilotage` développe le groupe, retire les doublons et commande tous les équipements en parallèle. Chacun garde son délai d'accusé : la réponse arrive en 2 s environ au plus.
- **Rule:** `marche: true` ramène chaque lumière à son propre niveau mémorisé (« Allumer »). `niveau: n` donne le même niveau à chaque lumière variable (« Définir un niveau ») ; un équipement sans `niveau` reçoit `marche: true` si n > 0, `marche: false` si n = 0. Règles confirmées par VinZ & Caro le 21/12/2026. Le journal du membre porte la commande réellement envoyée.
- **Rule:** Une commande de groupe partie va à son terme, même si le client abandonne la requête. L'arrêt du hub l'attend (AD-11).
- **Rule:** Une commande plus récente sur un membre remplace la sienne (`remplacee`) ; les autres membres continuent.
- **Limite:** les lumières changent l'une après l'autre, à quelques dizaines de millisecondes près [ASSUMPTION : à mesurer sur le Pi]. Les groupes propres à deCONZ, plus synchrones, restent exclus par AD-5.

#### AD-21 — Lumière coupée au mur : signalée, pas en échec [ADOPTED]
- **Binds:** E01-REQ-15, E01-REQ-43
- **Prevents:** un « tout éteindre » en échec chaque soir, qui habituerait à ignorer les vrais échecs.
- **Rule:** IF un équipement `murale` est injoignable, THEN son résultat est `refus`, motif `coupee_au_mur`, et le groupe peut répondre 200. Tout autre membre injoignable compte comme un échec.
- **Rule:** Une lumière murale qui accepte la commande mais ne confirme pas (`sans_accuse`) reste un échec. Une commande unitaire garde `503 injoignable`.
- **Limite:** le hub ne distingue pas une ampoule murale en panne d'une ampoule coupée au mur. Si toute la passerelle tombe, les membres non muraux signalent l'échec.

#### AD-22 — `commandeId` rattache les membres au groupe
- **Binds:** E01-REQ-12, INV-6
- **Prevents:** des lignes impossibles à rattacher quand deux commandes du même groupe se suivent.
- **Rule:** Le hub crée un UUID v7 par commande de groupe exécutée, l'écrit sur ses 1 + N lignes et le renvoie au client.
- **Rule:** Les lignes sont écrites à la fin, celles des membres dans l'ordre du groupe, puis celle du groupe. Une seule vérification du journal précède l'envoi (AD-14).
- **Why:** `groupeId` et l'heure ne suffisent pas à distinguer deux commandes rapprochées. Les scénarios (E03) et l'IA pourront reprendre le même champ.
- **Limite:** comme pour AD-14, un hub tué brutalement pendant les 2 s perd ces lignes.

### Vérification de conception

- Graphify : le code touché est dans `modele` (famille, état), `config` (validation), `pilotage` (envoi aux membres), `api` (routes, journalisation) et `journal` (deux champs). `deconz` et `z2m` ne changent pas.
- Archify : aucun module ni lien ajouté, donc `architecture-hub` ne change pas. Dans `erd-modele`, `groupe.nom` devient unique ; mise à jour après validation. Contrôle d'écart non relancé ici, aucun code n'étant modifié.
- Fiche : après validation, REPLAN avec Sofia pour les cas de vérification 207, `coupee_au_mur` et `commandeId`, et pour retirer l'hypothèse sur l'état.

## Story 3 : présence, Freebox et alertes

Story : [Connaître la présence et la connexion par la Freebox](../tickets/story-connaitre-la-presence-et-la-connexion-par-la-freebox.md), exigences E01-REQ-16 à 24, 49, 50 et 54. **Validée par VinZ & Caro le 21/12/2026**, avant tout code.

### Constats dans l'existant

| Constat | Source | Conséquence |
| --- | --- | --- |
| Domoticz interroge la Freebox chaque minute et passe en Absents dès la première lecture sans téléphone | `Freebox_login.lua`, `Devices_Telephones.lua` (seuil de 1) | Le délai de 30 s demande un relevé plus fréquent ; deux lectures protègent des erreurs (AD-24) |
| Il se fie au champ `active` de la liste réseau, « l'appareil envoie du trafic » | `Freebox_LAN_statuts.lua`, [API LAN](https://dev.freebox.fr/sdk/os/lan) | Un utilisateur Jeedom a vu `active: false` sur un téléphone pourtant connecté ([fil](https://community.jeedom.com/t/appareil-connectes-ne-fonctionne-pas-correctement-avec-appareils-en-wifi/37674)). Le hub lit plutôt les appareils associés au Wi-Fi (AD-23) |
| Les téléphones sont reconnus par leur nom, dans une variable Domoticz non versionnée | `freebox_devices` | Le dépôt NestorIA est public : les adresses des téléphones n'y vont pas (AD-25) |
| « TV » réunit deux appareils : « TV LG » et « Freebox Player POP ». Vert si les deux répondent, orange pour un seul, rouge pour aucun | `Freebox_LAN_statuts.lua` | Le hub ne suit que le Player (AD-30) |
| Le même script suit aussi le NAS et la box Tydom | `Freebox_LAN_statuts.lua` | NAS en story 4, Tydom en E02 ; le modèle les accepte déjà |
| Après trois échecs, Domoticz écrit une erreur dans ses logs et abandonne | `Freebox_statut.lua` | Le hub ouvre une alerte |
| Après un redémarrage, le hub ne connaît plus aucun état tant que les passerelles n'ont pas répondu | `z2m`, `deconz`, `api` | États conservés dans un fichier (AD-27) |

### Lecture de la Freebox

Toutes les 10 s, un relevé complet, en lecture seule :

| Appel | Usage |
| --- | --- |
| `GET /wifi/ap/`, puis `GET /wifi/ap/{id}/stations/` | Téléphones associés au Wi-Fi, reconnus par leur adresse MAC |
| `GET /connection/` | Connexion internet : `up`, `going_up`, `going_down`, `down` |
| `GET /lan/browser/pub/` | Player : champ `active`, comme Domoticz |

`POST /login/authorize/` (une fois), `POST /login/session/` et `POST /login/logout/` sont les seules écritures. Version de l'API : v16 (AD-31).

### Modèle de données

**Statuts et mesures techniques.** Listes fermées, définies par le hub. Elles portent une `cle` stable et non un UUID : ce ne sont ni des pièces, ni des équipements, ni des groupes.

| Objet | `cle` | Valeurs possibles | Règle |
| --- | --- | --- | --- |
| Statut | `presence` | `presents`, `absents`, `inconnue` | `inconnue` seulement avant la toute première lecture, ou si aucun téléphone n'est déclaré |
| Mesure technique | `freebox` | `normale` | L'API répond et la connexion est `up` |
| | | `degradee` | L'API répond, la connexion n'est pas `up` |
| | | `injoignable` | Aucun relevé complet depuis 30 s |
| Mesure technique | `player` | `normale`, `injoignable` | Actif sur le réseau, ou inactif depuis moins de 15 min ; `injoignable` ensuite (AD-30) |

**`config/mesures.yaml`**, quatrième fichier obligatoire (`mesures: []` admis), repris dans l'empreinte et dans `GET /api/v1/configuration` :

```yaml
mesures:
  - cle: player           # valeur admise en story 3 : player ; nas arrive en story 4
    nom: Player Freebox
    nomFreebox: Freebox Player POP   # nom donné par la Freebox, repris de Freebox_LAN_statuts.lua
```

Refus au démarrage : `cle` inconnue ou en double, `nomFreebox` vide ou en double. Un appareil que la Freebox ne liste pas compte comme injoignable et est signalé dans les logs.

**Alerte** :

| Champ | Valeurs possibles |
| --- | --- |
| `id` | UUID v7 |
| `type` | `internet_coupe`, `freebox_muette`, `freebox_non_autorisee`, `horloge_non_synchronisee` ; la story 4 ajoutera les siens |
| `cible` | `{ genre, id }`, absent si l'alerte concerne le hub. `genre` : `mesure` (`id` = sa `cle`), puis `equipement` en story 4 |
| `etat` | `ouverte`, `resolue`. `acquittee`, prévu par le PRD, viendra avec l'application (E06) |
| `message` | Phrase en français, sans adresse ni nom de téléphone |
| `ouverteLe`, `resolueLe` | Dates UTC |

**Fichiers du volume `/donnees`** :

| Fichier | Contenu | Droits |
| --- | --- | --- |
| `freebox.jeton` | Jeton d'application, chiffré (AD-26) | 0600 |
| `etats.json` | Présence, mesures, alertes (ouvertes et 200 dernières résolues), dernier état connu des équipements | 0600 |

### API

Trois routes en lecture. Aucune commande, aucune route existante modifiée.

| Méthode | Route | Réponses |
| --- | --- | --- |
| GET | `/api/v1/statuts` | 200 `{statuts: [Statut]}`, 401 |
| GET | `/api/v1/mesures-techniques` | 200 `{mesures: [MesureTechnique]}`, 401 |
| GET | `/api/v1/alertes` | 200 `{alertes: [Alerte]}`, la plus récente d'abord ; `?etat=ouverte\|resolue`, `?limite=` 1 à 200, 50 par défaut ; 400, 401 |

```json
{ "statuts": [
  { "cle": "presence", "nom": "Présence", "valeur": "presents",
    "depuis": "2026-12-21T17:42:10Z", "misAJour": "2026-12-21T22:40:00Z",
    "telephones": { "declares": 2, "connectes": 1 } } ] }
```

```json
{ "mesures": [
  { "cle": "freebox", "nom": "Freebox", "etat": "normale", "connexion": "up", "versionApi": "16.1",
    "depuis": "2026-12-20T03:10:00Z", "misAJour": "2026-12-21T22:40:00Z" },
  { "cle": "player", "nom": "Player Freebox", "etat": "normale",
    "depuis": "2026-12-21T22:05:00Z", "misAJour": "2026-12-21T22:40:00Z" } ] }
```

```json
{ "alertes": [
  { "id": "01a29b10-…", "type": "internet_coupe", "cible": { "genre": "mesure", "id": "freebox" },
    "etat": "resolue", "message": "Connexion internet coupée.",
    "ouverteLe": "2026-12-21T20:01:10Z", "resolueLe": "2026-12-21T20:09:40Z" } ] }
```

- `depuis` : début de la valeur actuelle. `misAJour` : dernier relevé complet ; une date ancienne montre une valeur conservée.
- L'API donne le nombre de téléphones connectés, comme « Equipements Personnels » dans Domoticz, jamais lequel.
- `etat` et `misAJour` sont absents d'une mesure jamais relevée.

### Déploiement

| Variable Portainer | Valeur | Si elle manque |
| --- | --- | --- |
| `NESTOR_IA_FREEBOX_URL` | `https://mafreebox.freebox.fr` par défaut | Valeur par défaut |
| `NESTOR_IA_TELEPHONES` | Adresses MAC des téléphones, séparées par des virgules | Présence `inconnue`, avertissement dans les logs |
| `NESTOR_IA_CHIFFREMENT_CLE` | Clé globale du hub : chiffre tous les accès qu'il garde sur son disque, celui de la Freebox d'abord, Tydom ensuite (E02). Clé aléatoire produite par `nestor-ia-hub chiffrement generer` | Alerte `freebox_non_autorisee` ; `freebox autoriser` refuse de continuer |

Une valeur présente mais illisible (adresse MAC, URL, clé) fait refuser le démarrage, en nommant la variable. Une valeur absente ne bloque jamais les lumières. Aucun port, aucune image ni aucun conteneur en plus.

Étapes humaines, une seule fois, à écrire dans la page Déploiement du wiki :

1. Ajouter `NESTOR_IA_CHIFFREMENT_CLE` dans Portainer et redéployer.
2. Lancer `docker exec nestor-ia-hub /nestor-ia-hub freebox autoriser`, puis valider sur l'écran de la Freebox.
3. Dans Freebox OS, retirer à l'application NestorIA toutes ses permissions : la lecture n'en demande pas [ASSUMPTION : à vérifier sur la vraie Freebox pour les appels Wi-Fi].
4. Lancer `docker exec nestor-ia-hub /nestor-ia-hub freebox appareils`, qui liste les appareils Wi-Fi avec leur adresse, et recopier celles des deux téléphones dans `NESTOR_IA_TELEPHONES`.

Domoticz garde sa propre autorisation et continue en parallèle. Retour arrière : revert du commit ; l'ancienne version ignore les deux nouveaux fichiers.

**Tests.** Une fausse Freebox, `nestor-ia-sim freebox`, sur le modèle du faux deCONZ (AD-9) : autorisation, session, stations Wi-Fi, connexion, liste réseau, pannes provoquées. Elle échoue si elle reçoit une autre écriture que les trois appels de connexion.

### Passage en Absents

```mermaid
sequenceDiagram
  participant T as Dernier téléphone
  participant F as Freebox
  participant H as Hub
  T--xF: quitte le Wi-Fi
  Note over F: la Freebox constate la déconnexion
  H->>F: relevé 1 (au plus 10 s après)
  F-->>H: aucun téléphone déclaré
  Note over H: présence inchangée
  H->>F: relevé 2 (10 s plus tard)
  F-->>H: aucun téléphone déclaré
  Note over H: Absents, 25 s au plus après le constat
  T->>F: revient
  H->>F: relevé suivant
  F-->>H: un téléphone déclaré
  Note over H: Présents dès ce relevé
```

### Décisions

#### AD-23 — Présence lue sur les associations Wi-Fi
- **Binds:** E01-REQ-17, E01-REQ-18, OQ-11
- **Prevents:** un téléphone en veille compté absent parce qu'il n'envoie plus de trafic.
- **Rule:** Un téléphone est connecté s'il figure parmi les stations d'au moins un point d'accès de la Freebox. Le champ `active` n'est pas utilisé pour la présence.
- **Why:** c'est aussi le signal principal de l'intégration [FreeboxHA](https://github.com/FOEDI/FreeboxHA), qui ne garde la liste réseau qu'en repli. Les événements WebSocket de la Freebox signalent une adresse IP joignable, pas une association Wi-Fi : ils ne sont pas utilisés.
- **Limite:** le délai de 30 s part du moment où la Freebox constate le départ. Un téléphone qui sort de portée sans se déconnecter peut rester associé plus longtemps [ASSUMPTION : durée inconnue, à mesurer à la recette].
- **Limite:** un appareil relié à un répéteur Wi-Fi pourrait manquer dans ces listes. Sans objet ici : pas de répéteur à la maison (VinZ & Caro, 21/12/2026).

#### AD-24 — Deux relevés complets pour Absents, un seul pour Présents
- **Binds:** E01-REQ-17, 18, 21, 22, INV-11
- **Prevents:** une maison déclarée vide à cause d'une lecture ratée.
- **Rule:** Un relevé complet a lieu toutes les 10 s, avec 5 s au plus de réponse. La présence passe à `absents` après deux relevés complets consécutifs sans téléphone déclaré, à `presents` au premier relevé qui en voit un.
- **Rule:** Un relevé incomplet ne compte ni comme une absence, ni comme une présence. Présence et Player gardent leur dernière valeur.
- **Rule:** Aucun changement de présence n'envoie de commande. Les logs ont une ligne à chaque changement de présence ou de téléphones connectés : valeur, nombre connecté et déclaré, noms annoncés par la Freebox, jamais les adresses (demande de VinZ & Caro, 22/12/2026).
- **Why:** 10 s d'attente, 10 s de confirmation et 5 s de réponse donnent 25 s au pire. Les logs diront, avant l'arrivée des scénarios (E03), si la veille d'un téléphone provoque de faux départs.

#### AD-25 — Adresses des téléphones hors du dépôt
- **Binds:** OQ-16, E01-REQ-17
- **Prevents:** la publication sur GitHub et Docker Hub des adresses des téléphones de la famille.
- **Rule:** Les adresses MAC des téléphones viennent seulement de `NESTOR_IA_TELEPHONES`. Le hub ne les écrit ni dans l'API, ni dans le journal, ni dans les logs, ni dans `etats.json`. Seule la commande `freebox appareils` les affiche, à la personne qui la lance.
- **Why:** exception assumée à « `config/*.yaml` est la source de vérité » : le dépôt et l'image publiée sont publics.
- **Limite:** Android utilise une adresse aléatoire propre à chaque réseau Wi-Fi. Elle reste stable tant que le réseau n'est pas oublié ; si le téléphone utilise deux réseaux de la maison, il faut déclarer ses deux adresses. `declares` compte alors des adresses, pas des téléphones.

#### AD-26 — Jeton Freebox chiffré, clé dans Portainer
- **Binds:** E01-REQ-16
- **Prevents:** un jeton lisible dans une copie du volume, dont la sauvegarde vers le NAS (story 4).
- **Rule:** `freebox.jeton` est chiffré en AES-256-GCM avec `NESTOR_IA_CHIFFREMENT_CLE` (32 octets en base64), par un paquet `secrets` que Tydom réutilisera (E02). La clé n'est jamais écrite dans le volume. Écriture atomique (AD-17).
- **Rule:** Les jetons et l'en-tête de session sont masqués dans chaque erreur et chaque log, comme la clé deCONZ (AD-6).
- **Rule:** Le hub garde une session ouverte et la rouvre quand la Freebox la refuse. IF la Freebox refuse le jeton, THEN le hub ouvre `freebox_non_autorisee` et ne réessaie que toutes les 5 minutes, car la Freebox bloque une adresse après trop d'échecs.
- **Why:** clé perdue : relancer `freebox autoriser` suffit. Aucune dépendance ajoutée, tout est dans la bibliothèque standard de Go.

#### AD-27 — États conservés dans un fichier, jamais bloquant
- **Binds:** E01-REQ-23, UJ-6
- **Prevents:** un hub amnésique après une coupure, ou un hub qui ne démarre plus à cause d'un fichier abîmé.
- **Rule:** Présence, mesures et alertes sont écrites à chaque changement ; l'état des équipements, au plus une fois par minute et à l'arrêt. Chaque écriture est atomique.
- **Rule:** Au démarrage, un équipement retrouve son dernier état connu, niveau mémorisé compris, avec la disponibilité `inconnue` jusqu'au premier message de sa passerelle. La restauration n'envoie aucune commande.
- **Rule:** IF le fichier est illisible, THEN le hub le met de côté (`etats.json.illisible`), le signale dans ses logs et démarre sans lui.
- **Why:** une écriture par minute au plus ménage la carte SD. Une coupure brutale perd au pire la dernière minute d'état des équipements, que les passerelles redonnent.

#### AD-28 — Une alerte par condition
- **Binds:** E01-REQ-19, 20, 22, 24, E01-REQ-54
- **Prevents:** des alertes en double, ou une alerte restée ouverte après un redémarrage.
- **Rule:** Le paquet `alertes` identifie une condition par `type` et `cible`. Signaler une condition déjà ouverte ne fait rien. Sa disparition passe l'alerte à `resolue`. Une alerte ouverte survit au redémarrage, puis suit la condition.
- **Rule:** Le Player n'ouvre jamais d'alerte.

| Alerte | Ouverture | Résolution |
| --- | --- | --- |
| `internet_coupe` | Connexion autre que `up` sur deux relevés | Un relevé `up` |
| `freebox_muette` | Aucun relevé complet depuis 30 s | Un relevé complet |
| `freebox_non_autorisee` | Jeton absent, illisible, refusé ou révoqué ; prend alors la place de `freebox_muette` | Session ouverte |
| `horloge_non_synchronisee` | Horloge Linux non synchronisée 60 s après le démarrage | Horloge synchronisée, vérifiée chaque minute |

- **Rule:** L'horloge se lit par l'appel système `adjtimex` en lecture seule, que le profil de sécurité par défaut de Docker autorise. Les 60 s évitent une alerte à chaque redémarrage du Pi, le temps qu'il se synchronise.
- **Limite:** l'alerte se lit par l'API seulement. Les notifications arrivent avec l'application (E06) et Signal (E11).

#### AD-29 — HTTPS local, certificat vérifié
- **Binds:** INV-1, INV-2, E01-REQ-16
- **Prevents:** un jeton de session lisible sur le réseau, ou une vérification désactivée pour contourner une erreur de certificat.
- **Rule:** Le hub appelle la Freebox en HTTPS et vérifie son certificat avec les deux autorités racines publiées par Free, embarquées dans le binaire. `http://` n'est accepté que si l'URL le demande, pour les tests.
- **Limite:** `mafreebox.freebox.fr` doit rester résolu par la Freebox quand internet est coupé [ASSUMPTION : à vérifier à la recette, internet coupé].

#### AD-30 — Le Player seul, pas la TV [ADOPTED]
- **Binds:** E01-REQ-20, E01-REQ-49
- **Prevents:** une mesure presque toujours dégradée ou injoignable, qu'on finirait par ignorer.
- **Rule:** Le hub suit le Freebox Player POP, sous la clé `player`. La TV LG n'est pas suivie.
- **Rule:** WHILE le Player était `normale` et la Freebox le voit inactif depuis moins de 15 min, le hub le garde `normale`, sans ligne de log. Au-delà, il passe à `injoignable`. Un seul relevé actif le remet à `normale` et le délai repart de zéro. Un relevé incomplet ne change rien (AD-24). Le délai ne concerne pas le NAS (AD-36).
- **Why (délai):** VinZ & Caro, 23/12/2026 : les logs du Pi montrent le Player basculer toutes les 2 à 8 min, sans doute à cause de sa veille [ASSUMPTION : cause non vérifiée]. Absence la plus longue relevée : 8 min.
- **Limite:** en veille, le Player peut donc rester `normale` ; `depuis` donne l'heure du changement d'état, soit 15 min après la disparition.
- **Why:** VinZ & Caro, 21/12/2026 : la TV est éteinte la plupart du temps. Écart voulu avec Domoticz, qui réunit les deux sous « TV » ; la clé et le nom disent « Player » pour ne pas laisser croire que la TV est allumée.

#### AD-31 — API Freebox v16, version fixée
- **Binds:** E01-REQ-16, 17, 19, INV-9
- **Prevents:** un changement de version de la Freebox qui modifie les réponses sans que personne ne le voie.
- **Rule:** Le hub appelle `/api/v16/`, la version écrite dans le code et couverte par les tests. Au démarrage puis une fois par jour, il lit la version annoncée par `GET /api_version` et la publie dans `versionApi`. Si elle dépasse 16, il l'écrit dans les logs et continue en v16.
- **Rule:** Si la Freebox annonce une version inférieure à 16, le hub l'écrit dans les logs et ouvre `freebox_muette`.
- **Why:** la version 16.1 est la plus récente trouvée le 21/12/2026 ([freebox-openapi](https://github.com/davlgd/freebox-openapi), généré depuis la documentation servie par une Freebox). La documentation publique de Free s'arrête à la v4. Les appels Wi-Fi et connexion y sont décrits depuis les v9 et v11.
- **Limite:** Free garantit une ancienne version pendant « au moins une mise à jour » seulement. Le passage à la version suivante est un changement de code, comme une dépendance.
- Confirmé : la Freebox de la maison (Freebox v7) annonce 16.1 (VinZ & Caro, 21/12/2026).

### Sans décision à prendre

Appliqués comme dans la fiche : séparation entre équipements, mesures et statuts. Laissé aux autres stories : NAS, nombre d'équipements connectés et autres alertes (story 4), invités (E07), rejeu de la phase au changement de présence (E03).

### Recette sur le Pi

| Vérification | Attendu |
| --- | --- |
| Wi-Fi coupé sur les deux téléphones, puis remis | Absents sous 30 s, puis Présents |
| Départ réel des deux téléphones, à pied | Délai mesuré jusqu'à Absents ; s'il dépasse nettement 30 s, revoir AD-23 ensemble |
| Deux nuits, téléphones en veille à la maison | Aucun passage en Absents dans les logs |
| Câble internet débranché, puis rebranché | Hub toujours relié à la Freebox ; `internet_coupe` ouverte une fois, puis résolue |
| Redémarrage du hub en Absents | Absents conservé, aucune commande envoyée |

### Vérification de conception

- Graphify : `pilotage` est importé par `api`, la commande du hub et les tests. La story touche `config` (quatrième fichier), `z2m` et `deconz` (état initial), `api` (trois routes) et les deux commandes.
- Archify : modules à ajouter au diagramme `architecture-hub` après validation : `freebox`, `presence`, `alertes`, `etats`, `secrets`, `horloge`. Liens prévus : `api` lit `presence` et `alertes` ; `presence` consomme les relevés de `freebox` ; `freebox` utilise `secrets`. Dans `erd-modele` : `mesure`, `statut`, `alerte`. Contrôle d'écart non lancé, aucun code n'étant modifié.
- Fiche : mise à jour par le REPLAN du 21/12/2026 pour l'alerte `freebox_non_autorisee`, la réserve d'AD-23 sur le délai et le remplacement de la TV par le Player (E01-REQ-20, 49 et leurs cas de vérification).

## Story 4 : supervision, cartes Zigbee, Raspberry Pi et NAS

Story : [Superviser les équipements, la carte Zigbee et le Raspberry Pi](../tickets/story-superviser-les-equipements-la-carte-zigbee-et-le-raspberry-pi.md), exigences E01-REQ-25 à 31, 37, 40 à 43, 50, 53, 55 et 56. **Validée par VinZ & Caro le 22/12/2026**, avant tout code.

### Constats dans l'existant

| Constat | Source | Conséquence |
| --- | --- | --- |
| Domoticz contrôle une fois par jour, à 13 h 50 | `Zigbee_health.lua` | Un contrôle toutes les 10 min tient le « sous 1 h » d'OKR-5 (AD-32) |
| Un capteur injoignable n'est pas aussi signalé muet ; une lumière n'est jamais « muette » ; les prises suivent la règle des lumières | `Zigbee_health.lua` | Mêmes règles (AD-33) |
| deCONZ donne `lastseen` par ressource et `config.battery` pour les capteurs | relevé réel, `releve-sensors.json` | Aucun historique à tenir : un redémarrage du hub ne remet pas le silence à zéro |
| `GET /topology` lit des tables déjà en mémoire dans deCONZ : aucun trafic Zigbee. Chaque lien est orienté, avec le LQI reçu par sa source | `rest_topology.cpp`, fork `deCONZ-rest-plugin`, branche `deploy` | Lecture sans effet sur le réseau ; après E04, le relevé Zigbee2MQTT le ralentira de 10 s à 2 min (ADR-0006) |
| `presence` réécrit toute la table `mesures` de `etats.json` à chaque changement | `presence.Appliquer` | Une mesure tenue par un autre paquet serait effacée : à corriger (AD-39) |
| `Statut.telephones` est obligatoire dans le contrat | `openapi.yaml` | Impossible d'ajouter un autre statut sans le rendre facultatif (AD-39) |
| L'ADR-0005 interdit de sauvegarder la clé des jetons | ADR-0005 | Elle est exclue de la sauvegarde (AD-38) |
| Domoticz reconnaît le NAS par le nom `NAS-CS-VZ`, lu dans la Freebox | `Freebox_LAN_statuts.lua` | Même source que le Player (AD-36) |
| Raspberry Pi OS désactive par défaut le suivi mémoire par conteneur : `docker stats` peut afficher 0 | [guide signalk-container](https://cdn.jsdelivr.net/npm/signalk-container@1.20.5/doc/cgroup-memory-on-raspberry-pi-os.md) | Le relevé de 24 h lit le pic tenu par Linux pour chaque processus (AD-40) |

### Règles d'alerte

Contrôle Zigbee toutes les 10 min, Raspberry Pi chaque minute, NAS à chaque relevé de la Freebox (10 s).

| Alerte (`type`) | Cible | Ouverture | Résolution |
| --- | --- | --- | --- |
| `equipement_muet` | équipement | Capteur joignable sans émission depuis plus de 24 h (`capteur_climat`) ou 7 jours (`capteur_ouverture`, `bouton`) | Nouvelle émission, ou l'équipement devient injoignable (l'autre alerte prend le relais) |
| `equipement_injoignable` | équipement | Capteur hors ligne sur 2 contrôles de suite ; lumière ou prise non murale hors réseau, vue pour la dernière fois il y a plus de 24 h | Équipement de nouveau joignable |
| `pile_faible` | équipement | Pile sous 20 % | Pile à 25 % ou plus |
| `lien_faible` | équipement | Meilleur lien, dans les deux sens, sous un LQI de 100 | Meilleur lien à 100 ou plus au relevé suivant |
| `passerelle_muette` | mesure `deconz` | deCONZ ne répond plus depuis 5 min | deCONZ répond et son état est relu |
| `nas_injoignable` | mesure `nas` | NAS injoignable depuis 5 min | NAS joignable |
| `sauvegarde_en_echec` | aucune (le hub) | Aucune sauvegarde réussie depuis 48 h, réglages absents compris | Sauvegarde réussie |
| `pi_memoire`, `pi_processeur`, `pi_temperature`, `pi_disque` | mesure `raspberry_pi` | Seuil atteint sur 5 relevés de suite | 5 relevés de suite à 5 points (ou 5 °C) sous le seuil |

Seuils du Raspberry Pi, validés par VinZ & Caro le 22/12/2026. Les scripts Domoticz versionnés n'en contiennent aucun ; une notification réglée dans l'interface de Domoticz n'y serait pas visible. Tous les seuils sont dans `config/supervision.yaml` (AD-41).

| Mesure | Seuil | Raison |
| --- | --- | --- |
| Mémoire utilisée | 90 % | Il reste alors environ 90 Mo sur 1 Go |
| Processeur, moyenne sur 1 min | 90 % | Les 5 relevés écartent un démarrage ou une mise à jour |
| Température | 75 °C | Le Pi ralentit de lui-même [à partir de 80 °C](https://github.com/raspberrypi/documentation/pull/1348/files) |
| Disque de la carte SD | 85 % | Laisse le temps de nettoyer les images Docker |

### API

| Méthode | Route | Rôle | Réponses |
| --- | --- | --- | --- |
| GET | `/api/v1/supervision/zigbee` | Carte par pièce, et maillage s'il est connu | 200, 401 |
| POST | `/api/v1/supervision/zigbee/maillage` | Demander un relevé du maillage ; sans corps | 202, 401, 409 `releve_en_cours`, 503 `injoignable` |

`GET /statuts`, `/mesures-techniques` et `/alertes` gardent leur adresse et gagnent des valeurs (AD-39). Les routes `equipements` ne changent pas.

```json
{ "releveLe": "2026-12-22T08:10:00Z",
  "pieces": [
    { "pieceId": "01a29939-1e9a-…", "equipements": [
      { "equipementId": "01a29939-22f3-…", "disponibilite": "injoignable", "coupeAuMur": false,
        "pile": 38, "derniereEmission": "2026-11-15T12:46:00Z", "meilleurLien": 142,
        "anomalies": ["injoignable"] } ] } ],
  "maillage": {
    "releveLe": "2026-12-22T03:00:00Z",
    "noeuds": [
      { "id": "00:21:2e:ff:ff:06:4c:fd", "genre": "coordinateur" },
      { "id": "00:17:88:01:0b:22:22:6a", "genre": "equipement", "equipementId": "01a29939-1fb5-…" } ],
    "liens": [ { "source": "00:17:88:01:0b:22:22:6a", "cible": "00:21:2e:ff:ff:06:4c:fd", "lqi": 187 } ] } }
```

- `anomalies` : `muet`, `injoignable`, `pile_faible`, `lien_faible` ; vide si tout va bien. Une lumière murale injoignable a `coupeAuMur: true` et aucune anomalie d'injoignabilité.
- `pile`, `derniereEmission`, `meilleurLien` : absents si la passerelle ne les donne pas (une lumière n'a pas de pile).
- `genre` d'un nœud : `coordinateur`, `equipement`, `inconnu` (le bouton de la veilleuse, hors inventaire).
- `maillage` est absent si deCONZ ne fournit pas la topologie (E01-REQ-42).

### Modèle de données

Ajouts aux objets de la story 3 :

| Objet | `cle` | Valeurs | Champs propres |
| --- | --- | --- | --- |
| Mesure | `raspberry_pi` | `normale`, `degradee` (une alerte `pi_*` ouverte) | `pi: { memoirePct, memoireDisponibleMo, memoireDisponibleMinMo, processeurPct, temperatureC, disquePct }` |
| Mesure | `deconz` | `normale`, `injoignable` | |
| Mesure | `nas` | `normale`, `injoignable` | `sauvegardeLe` : dernière sauvegarde réussie |
| Statut | `equipements_connectes` | Nombre, en texte comme toute `valeur` : `"13"` | `equipements: { declares, connectes, coupesAuMur }` |

- `equipements_connectes` compte les équipements de la maison `disponible`. Les téléphones restent dans le statut `presence`.
- `memoireDisponibleMinMo` : plus bas niveau depuis le démarrage du hub, pour le relevé de 24 h.
- Alerte : `cible.genre` admet `equipement`, avec l'UUID de l'équipement comme `id`.
- `config/mesures.yaml` admet la clé `nas`, déclarée `nom: NAS`, `nomFreebox: NAS-CS-VZ`. `raspberry_pi` et `deconz` sont suivies sans déclaration, `deconz` seulement si un équipement utilise ce protocole.
- `config/supervision.yaml`, cinquième fichier obligatoire, repris dans l'empreinte et dans `GET /api/v1/configuration` :

```yaml
zigbee:
  pileFaiblePct: 20          # alerte sous cette valeur ; résolue 5 points au-dessus
  lienFaibleLqi: 100
  silenceClimatHeures: 24
  silenceOuvertureHeures: 168
  lumiereHorsReseauHeures: 24
raspberryPi:
  memoirePct: 90
  processeurPct: 90
  temperatureC: 75
  disquePct: 85
sauvegarde:
  heureUtc: "01:00"          # avant la sauvegarde mensuelle du NAS (5 h à 9 h à Paris)
```

- Refus au démarrage, avec fichier et ligne : champ absent ou inconnu, pourcentage hors de 1 à 99, LQI hors de 1 à 255, durée nulle ou négative, température hors de 40 à 85, heure illisible.
- `etats.json` gagne `sauvegarde: { derniere, depuis }`. Les cartes et les mesures chiffrées du Pi n'y vont pas : elles sont relues au démarrage, ce qui ménage la carte SD.

### Déploiement

| Variable Portainer | Valeur | Si elle manque |
| --- | --- | --- |
| `NESTOR_IA_SAUVEGARDE_URL` | Dossier WebDAV du NAS, ex. `https://<adresse du NAS>:9802/nestor-ia` | Pas de sauvegarde, `sauvegarde_en_echec` après 48 h |
| `NESTOR_IA_SAUVEGARDE_UTILISATEUR`, `NESTOR_IA_SAUVEGARDE_MOT_DE_PASSE` | Compte du NAS réservé au hub, limité à ce dossier | Idem |
| `NESTOR_IA_SAUVEGARDE_EMPREINTE` | Empreinte SHA-256 du certificat du NAS, s'il est auto-signé | Vérification normale du certificat |

Une valeur présente mais illisible fait refuser le démarrage, en nommant la variable, comme en story 3. Aucun port, montage, privilège ni conteneur en plus dans la pile du Pi.

Étapes humaines, à écrire dans le wiki :

1. Sur le NAS, activer WebDAV sécurisé ([Services > WebDAV](https://www.asustor.com/en-gb/online/College_topic?topic=208), port 9802), créer le dossier partagé `nestor-ia` et un compte limité à ce dossier.
2. Renseigner les variables dans Portainer, puis lancer `docker exec nestor-ia-hub /nestor-ia-hub sauvegarde tester` : la commande affiche l'empreinte du certificat et fait une première sauvegarde.
3. Garder une copie de `NESTOR_IA_CHIFFREMENT_CLE` **hors du NAS**, dans un gestionnaire de mots de passe. Portainer tourne sur le NAS : sans cette copie, perdre le NAS fait perdre la clé.

Retour arrière : revert du commit. L'ancienne version refuse la clé `nas` de `mesures.yaml`, mais ce fichier est dans l'image et revient avec elle. Une alerte d'un type inconnu d'elle reste lisible dans `etats.json`.

**Tests.** Le faux deCONZ gagne `/topology` (données, liste vide, 404), la pile et `lastseen` réglables. `nestor-ia-sim nas` joue un serveur WebDAV minimal. Les relevés du Pi lisent un dossier de fichiers d'exemple. L'horloge des règles est injectée : aucun test n'attend 24 h.

### Contrôle Zigbee

```mermaid
flowchart TD
  A[Toutes les 10 min] --> B{deCONZ répond ?}
  B -- non --> C[Alertes des équipements gelées ; après 5 min : passerelle_muette]
  B -- oui --> D[Pile, dernière émission, joignabilité de chaque équipement]
  D --> E{Lumière murale injoignable ?}
  E -- oui --> F[Coupée au mur, aucune alerte]
  E -- non --> G[Ouvrir ou résoudre injoignable, muet, pile faible]
  H[Chaque jour, au démarrage ou à la demande] --> I{Topologie fournie ?}
  I -- non --> J[Carte par pièce seule]
  I -- oui --> K[Maillage publié ; ouvrir ou résoudre lien faible]
```

### Décisions

#### AD-32 — Une santé commune, lue par la passerelle
- **Binds:** E01-REQ-25 à 28, 41, OKR-5, AD-1, AD-10
- **Prevents:** des règles de supervision écrites pour deCONZ, à refaire en E04.
- **Rule:** Chaque passerelle peut fournir une `Sante` par équipement (pile, dernière émission) et un `Maillage` (nœuds, liens). Les types sont dans `modele`, sans rien de propre à deCONZ. Le paquet `supervision` porte les règles et ne connaît que ces types.
- **Rule:** L'adaptateur `deconz` relit `/lights` et `/sensors` toutes les 10 min, dans un fichier à part. Cette lecture ne modifie ni l'état ni l'accusé d'une commande, donc ni AD-3 ni AD-13.
- **Rule:** Pour un équipement à plusieurs ressources, la dernière émission est la plus récente et la pile la plus basse.
- **Why:** 10 min laissent une large marge sous 1 h, pour deux lectures locales.
- **Limite:** Zigbee2MQTT fournira sa santé en E04. D'ici là, les équipements `sim_` paraissent dans la carte sans pile ni lien ; les pannes se testent sur le faux deCONZ.

#### AD-33 — Pas d'alertes en cascade
- **Binds:** E01-REQ-25 à 28, 37, 43, AD-28
- **Prevents:** seize alertes quand deCONZ redémarre, ou une alerte sans fin sur un équipement retiré.
- **Rule:** Tant que la passerelle est muette, aucune alerte d'équipement ne s'ouvre ni ne se résout ; seule `passerelle_muette` parle.
- **Rule:** Un équipement a au plus une alerte parmi `equipement_muet` et `equipement_injoignable`. Sans date d'émission, il n'est pas déclaré muet.
- **Rule:** Au démarrage, une alerte ouverte dont la cible n'est plus déclarée est résolue.
- **Why:** `passerelle_muette` est générique : la box Tydom pourra la reprendre en E02 avec sa propre mesure.

#### AD-43 — Le bouton est un équipement sans capacité, seulement supervisé
- **Binds:** E01-REQ-03, 25 à 28, 41
- **Prevents:** une pile vide découverte le jour où la veilleuse ne s'allume plus.
- **Rule:** Nouveau type `bouton`, sans capacité ni commande. Il déclare l'interrupteur de la veilleuse bébé (`00:15:8d:00:07:b7:f6:fc-01`, pièce Chambre Bébé) : l'inventaire passe à 17 équipements.
- **Rule:** Il paraît dans la carte par pièce et dans le maillage, et compte dans `equipements_connectes`. Il suit les règles d'un capteur : `equipement_injoignable` après 2 contrôles, `equipement_muet` après `silenceOuvertureHeures` (7 jours), `pile_faible`, `lien_faible`.
- **Rule:** Le hub ne lit pas ses appuis : deCONZ garde les actions (appui simple : veilleuse ; appui double : veilleuse et lampe bébé, allumées ou éteintes). E04 devra les reprendre avant de retirer deCONZ.
- **Why:** demandé et précisé par VinZ & Caro le 22/12/2026.

#### AD-34 — Une route pour les deux cartes, le maillage en option
- **Binds:** E01-REQ-40, 41, 42
- **Prevents:** une carte vide affichée comme un réseau en panne.
- **Rule:** Le maillage est relevé au démarrage, chaque jour à 3 h UTC et à la demande. IF deCONZ répond 404, THEN `maillage` est absent. IF la liste des liens est vide ou la lecture échoue, THEN le hub garde le maillage précédent, avec sa date.
- **Rule:** Un équipement absent du maillage n'ouvre ni ne résout `lien_faible` : la disponibilité couvre ce cas.
- **Rule:** `POST …/maillage` répond 202 sans attendre, et sa demande va au journal avec son auteur. La carte montre le résultat par `releveLe`.
- **Why:** la réponse 202 reste valable après E04, où un relevé peut durer 2 min.

#### AD-35 — Raspberry Pi lu sans privilège
- **Binds:** E01-REQ-29, 30, INV-7
- **Prevents:** un conteneur privilégié, ou un accès au socket Docker, pour lire une température.
- **Rule:** Le paquet `machine` lit `/proc/meminfo`, `/proc/stat`, `/sys/class/thermal/thermal_zone0/temp` et l'espace du volume `/donnees`. Docker laisse ces fichiers lisibles, avec les valeurs de tout le Pi ([liste des chemins masqués](https://github.com/moby/moby/blob/master/daemon/pkg/oci/defaults.go)).
- **Rule:** Mémoire utilisée = total moins `MemAvailable`. Une mesure illisible est absente et consignée une fois ; elle n'ouvre pas d'alerte.
- **Limite:** `/donnees` représente toute la carte SD si Docker y stocke ses volumes [ASSUMPTION : à vérifier à la recette]. Un Pi totalement bloqué ne peut pas s'alerter lui-même (vivacité du hub, reportée à E05).

#### AD-36 — NAS suivi par la Freebox
- **Binds:** E01-REQ-53, 56
- **Prevents:** un second mécanisme de surveillance du réseau.
- **Rule:** Le NAS est une mesure de `mesures.yaml`, comme le Player, avec une alerte en plus après 5 min. IF la Freebox ne répond plus, THEN le NAS garde son dernier état et n'ouvre pas d'alerte.
- **Limite:** la Freebox voit un NAS allumé, pas un NAS qui fonctionne. `sauvegarde_en_echec` couvre ce second cas. Le nom `NAS-CS-VZ` vient de Domoticz, qui lit `default_name` alors que le hub lit `primary_name` [ASSUMPTION : identiques, à vérifier à la recette].

#### AD-37 — Sauvegarde poussée par WebDAV [ADOPTED]
- **Binds:** E01-REQ-55, INV-1, INV-2
- **Prevents:** un hub qui ne démarre plus parce que le NAS est éteint.
- **Rule:** Le hub envoie chaque jour, à l'heure de `config/supervision.yaml` (1 h UTC, avant la sauvegarde mensuelle du NAS), une archive au NAS par WebDAV en HTTPS. En cas d'échec, il réessaie toutes les heures, jusqu'à la réussite.
- **Rule:** Le hub envoie l'archive sous un nom provisoire, la relit, la compare, puis la renomme. Elle remplace celle du même jour de la semaine ; celle du premier du mois est gardée un an. Le hub ne supprime rien d'autre.
- **Rule:** Le mot de passe est masqué dans chaque erreur et chaque log (AD-6).
- **Why:** choix de VinZ & Caro le 22/12/2026 ; aucune dépendance Go ni changement de la pile. Options écartées :

| Option | Pourquoi non |
| --- | --- |
| Volume Docker NFS ou SMB monté sur le hub | NAS éteint : le conteneur du hub peut ne pas démarrer, contraire à INV-1 |
| SFTP | Convient aussi, mais ajoute deux dépendances Go et des clés SSH à gérer ; repli si WebDAV pose problème |
| Le NAS vient chercher l'archive | Un script à maintenir sur le NAS, et une route d'API qui expose les données |

#### AD-38 — Archive chiffrée, sans la clé des jetons
- **Binds:** E01-REQ-55, ADR-0005, AD-26
- **Prevents:** un accès à la maison copié en clair sur le NAS.
- **Rule:** L'archive contient les fichiers de `config/`, `etats.json`, `journal.jsonl` et `freebox.jeton`. Elle est chiffrée en entier avec `NESTOR_IA_CHIFFREMENT_CLE`. Sans cette clé, aucune sauvegarde n'est faite.
- **Rule:** `cle-jetons.pem` n'est jamais sauvegardée (ADR-0005). Après une restauration, le hub crée une nouvelle clé et les jetons sont à réémettre.
- **Rule:** L'archive suit une liste fermée de fichiers : un fichier nouveau n'y entre que par décision. Prévu : `tydom.acces` (story 2.1) y entrera ; `distant.cle` (story 5.1) n'y entrera jamais.
- **Rule:** `nestor-ia-hub sauvegarde restaurer` se lance hub arrêté, dans un conteneur temporaire. Elle prend l'archive la plus récente du NAS et refuse d'écraser un volume déjà rempli, sauf avec `--remplacer`.
- **Rule:** La configuration en service reste celle de l'image signée (INV-7). La restauration compare les empreintes et signale un écart, sans copier les YAML.
- **Limite:** les variables Portainer ne sont pas dans l'archive ; la restauration les suppose connues.

#### AD-39 — Statuts, mesures et alertes : une forme, plusieurs producteurs
- **Binds:** E01-REQ-49, 50, stories 2.1 et 3.1
- **Prevents:** un producteur qui efface les valeurs d'un autre, ou un contrat refait à chaque story.
- **Rule:** Un statut ou une mesure garde ses champs communs. Le détail propre à une clé va dans un champ facultatif, présent pour cette clé seulement. `telephones` devient donc facultatif au contrat et reste toujours présent pour `presence`.
- **Rule:** Chaque producteur n'écrit que ses propres clés dans `etats.json`. `presence` est corrigé en ce sens par la première construite des stories 1.4 et 2.1.
- **Rule:** L'API réunit les producteurs dans un ordre fixe ; aucun ne passe par `presence`.

#### AD-40 — Relevé mémoire de 24 h par le pic de Linux
- **Binds:** E01-REQ-31, ADR-0002
- **Prevents:** une conclusion fondée sur un `docker stats` vide ou sur un instant choisi au hasard.
- **Rule:** Après 24 h, on lit sur le Pi `VmHWM`, le pic de mémoire tenu par Linux, dans `/proc/<pid>/status`, pour chaque processus du hub, de Mosquitto et de deCONZ. On y ajoute `memoireDisponibleMinMo` et la mémoire disponible hub arrêté, puis hub démarré.
- **Rule:** Mosquitto n'est plus dans la pile du Pi (AD-8) : il tourne pendant ces 24 h dans un conteneur temporaire, avec l'image de la pile de tests.
- **Rule:** Le Pi 3 suffit si la mémoire disponible n'est jamais passée sous 150 Mo [ASSUMPTION : marge proposée]. Sinon, le repli vers un Raspberry plus récent est à décider ensemble.
- **Limite:** Mosquitto tourne sans client et deCONZ remplace Zigbee2MQTT par approximation. Le relevé est à refaire pendant la préparation d'E04.

#### AD-41 — Seuils dans la configuration du hub [ADOPTED]
- **Binds:** E01-REQ-25 à 30, E01-REQ-01
- **Prevents:** des seuils cachés dans le code ou dispersés dans Portainer.
- **Rule:** Tous les seuils de supervision et l'heure de sauvegarde viennent de `config/supervision.yaml`. Aucune variable d'environnement ne les remplace.
- **Why:** demande de VinZ & Caro, 22/12/2026. Comme pour les équipements, changer un seuil passe par une PR et une nouvelle image.

#### AD-42 — Deux synoptiques, alimentés par les mêmes données
- **Binds:** E01-REQ-41, 49, 50, stories des epics E02, E04, E05, E06, E09
- **Prevents:** un composant de NestorIA en service mais absent de la supervision, ou un écran qui invente ses propres états.
- **Rule:** Le hub publie de quoi dessiner deux vues ; l'application les affiche (E06).

| Synoptique | Contenu | Source |
| --- | --- | --- |
| Maison | Lumières, prises, capteurs (Zigbee), volets et thermostats (Tydom), par pièce, et le Player pour la TV (AD-30) | `equipements`, `pieces`, mesure `player` |
| Technique | Composants de NestorIA, NAS et Freebox | `mesures-techniques`, `supervision/zigbee`, `alertes` |

- **Rule:** Un epic qui met en service un composant technique livre dans la même story sa mesure et son alerte, à la forme d'AD-39.

| Composant | Mesure | Livrée par |
| --- | --- | --- |
| Freebox, Player | `freebox`, `player` | Story 1.3, faite |
| Raspberry Pi, deCONZ, NAS | `raspberry_pi`, `deconz`, `nas` | Cette story |
| Box Tydom | `tydom` | Story 2.1, proposée |
| Liaison avec AWS | `acces_distant` | Story 5.1, conception validée |
| Mosquitto et Zigbee2MQTT | à définir | E04, à leur arrivée sur le Pi |
| Services AWS au-delà de la liaison : API distante, connexion aux comptes | à définir | Story 5.3 (E05-REQ-39, 40) |
| Agent IA | à définir | E09 |

- **Why:** demande de VinZ & Caro, 22/12/2026.

### Recette sur le Pi

| Vérification | Attendu |
| --- | --- |
| Première mise en service | `equipement_injoignable` pour le capteur Chambre Bébé s'il est toujours muet ; aucune alerte pour les trois lumières murales |
| Conteneur `deconz` arrêté 6 min, puis relancé | `passerelle_muette` seule, puis résolue |
| Mesures du Pi comparées à `free`, `df` et `vcgencmd measure_temp` | Mêmes valeurs, à l'arrondi près ; l'alerte elle-même est vérifiée par les tests, avec un seuil abaissé dans `tests/config/` |
| NAS éteint 10 min, puis rallumé | `nas_injoignable` ouverte, puis résolue ; lumières toujours pilotables |
| Archive restaurée dans un volume vide | Même présence, mêmes états ; jetons à réémettre |
| Relevé mémoire de 24 h | Pic par service et conclusion écrite avec VinZ & Caro |

La réponse réelle de `/topology` est à relever sur le Pi au début du build : le dépôt n'en contient pas encore.

### Vérification de conception

- Modules ajoutés : `supervision`, `machine`, `sauvegarde`. Liens prévus : `api` lit `supervision` et `machine` ; `supervision` lit `pilotage` et utilise `alertes` et `modele` ; `machine` utilise `alertes` ; `sauvegarde` utilise `secrets`, `etats` et `alertes`. Diagrammes `architecture-hub` et `erd-modele` à mettre à jour après validation. Contrôle d'écart Archify non lancé, aucun code n'étant modifié.
- `docs/hub/`, `openapi.yaml`, Bruno et Playwright changent au build seulement.
- Story 7 (PR 52, fusionnée) : elle a modifié `deconz.go`. La santé vit dans un fichier à part.
- Fiche : mise à jour par le REPLAN du 22/12/2026 pour les deux contrôles avant `equipement_injoignable`, la résolution de la pile à 25 %, les seuils dans `config/supervision.yaml` et leur test hors du Pi, l'alerte `sauvegarde_en_echec` et les jetons à réémettre après restauration.
- Aucun ADR nécessaire : le numéro 0010 réservé reste libre.

## Story 8 : logs du hub lisibles

Conception proposée le 23/12/2026, à valider par VinZ & Caro. Aucun code écrit.

### Constats dans l'existant

| Constat | Source |
| --- | --- |
| Le hub écrit du JSON (`slog.NewJSONHandler`), en UTC à la nanoseconde | `cmd/nestor-ia-hub/main.go` |
| Les alertes ne vont pas dans les logs : ouverture et résolution ne sont visibles que par l'API | `internal/alertes/alertes.go` |
| Une commande réussie n'est que dans le journal | `internal/commandes/commandes.go` |
| Volets, thermostat et équipements en échec sont cités par UUID, les mesures par leur clé | `internal/tydom`, `internal/commandes`, `internal/presence` |
| Aucun programme du dépôt ne lit ces logs : la CI les affiche seulement | `.github/workflows/hub.yml` |

### Exemple

La dernière partie est inventée.

```text
2026-12-23 14:07:40.306 INFO  Hub             hub démarré : 6 pièces, 22 équipements, 6 groupes, version 0.1.0-20261223-a0f63a65
2026-12-23 14:07:40.410 INFO  Zigbee          connecté au flux deCONZ : 17 équipements
2026-12-23 14:07:44.324 INFO  Tydom           connecté à la box Tydom : 4 volets, 1 thermostat
2026-12-23 16:58:00.253 INFO  Phase           Soirée

2026-12-23 17:02:11.120 INFO  Commande        Lumières Salon : marche = oui, par un scénario
2026-12-23 17:02:11.124 INFO  Scénario        Lampes du soir : succès
2026-12-23 18:12:03.507 WARN  Tydom           box Tydom injoignable : volets injoignables jusqu'à la reconnexion
2026-12-23 18:17:03.507 WARN  Alerte          ouverte : passerelle Tydom muette
2026-12-23 18:21:40.012 INFO  Alerte          résolue : passerelle Tydom muette
```

### Décisions

#### AD-44 — Une ligne de texte façon Logback, plus de JSON

- **Binds:** E01-REQ-79, E01-REQ-80
- **Prevents:** des logs relus par un outil qui les remet en forme à sa façon.
- **Rule:** Chaque ligne suit `AAAA-MM-JJ HH:MM:SS.mmm NIVEAU Rubrique phrase`, sans crochets (VinZ & Caro, 23/12/2026). Le niveau occupe 5 caractères et la rubrique 16, complétés par des espaces. Une erreur technique suit la phrase, après « : ». Aucune couleur : ses codes gêneraient la recherche.
- **Rule:** L'heure est celle du fuseau de `config/phases.yaml` (`Europe/Paris`), déjà embarqué dans le programme.
- **Rule:** `slog` reste l'interface de tout le hub ; seul son gestionnaire de sortie change. `nestor-ia-hub sauvegarde …` et `nestor-ia-sim` gardent leurs sorties.
- **Limite:** la nuit du passage à l'heure d'hiver, l'heure de 2 h à 3 h apparaît deux fois.
- **Limite:** une future collecte (E12) devra découper la ligne ; ses colonnes fixes le permettent.

| Option | Pour | Contre |
| --- | --- | --- |
| **Texte façon Logback** (retenu) | Lisible partout, `docker logs` compris | À découper pour une collecte |
| JSON avec les champs attendus par Portainer | Facile à collecter | Illisible avec `docker logs` ; dépend de l'afficheur |
| Choix texte ou JSON par variable | Les deux usages | Deux sorties à tester, sans besoin actuel |

#### AD-45 — Onze rubriques, fixées dans le code

- **Binds:** E01-REQ-79
- **Rule:** `Hub`, `Zigbee`, `Tydom`, `Freebox`, `Présence`, `Phase`, `Scénario`, `Commande`, `Alerte`, `Pi` et `Distant`. `Zigbee` couvre deCONZ puis Zigbee2MQTT ; `Freebox` couvre aussi le Player et le NAS, suivis par elle ; `Hub` couvre les états, l'horloge et la sauvegarde.
- **Rule:** `cmd/` donne à chaque module un logger qui porte sa rubrique ; un module ne la choisit pas ligne par ligne.

#### AD-46 — Alertes dans les logs

- **Binds:** E01-REQ-82
- **Prevents:** une panne connue du hub mais absente des logs.
- **Rule:** Le registre des alertes écrit une ligne `WARN` à l'ouverture et une ligne `INFO` à la résolution, avec le message de l'alerte et le nom de sa cible. Une alerte déjà ouverte n'écrit rien.
- **Rule:** Au démarrage, une ligne `WARN` rappelle chaque alerte restée ouverte.

#### AD-47 — Commandes : une ligne par demande

- **Binds:** E01-REQ-83
- **Prevents:** « Toutes lumières » qui remplit l'écran à elle seule.
- **Rule:** La ligne est écrite juste après celle du journal, au même endroit du code. Le journal reste la référence (INV-6) et son format ne change pas.
- **Rule:** Une commande de groupe donne une ligne pour le groupe, plus une ligne par membre en échec. Les membres réussis ne sont que dans le journal.
- **Rule:** Un succès, une commande remplacée et une lumière coupée au mur sont en `INFO`. Un échec et les autres refus sont en `WARN`, avec leur motif en clair.
- **Rule:** La ligne donne le canal : en local, à distance ou par un scénario.
- **Limite:** elle ne dit pas qui a commandé. Le journal ne connaît que l'identifiant du compte (`sub` Cognito, E05 AD-13), et le hub n'a aucun nom à y associer.

#### AD-48 — Des noms, et du texte étranger échappé

- **Binds:** E01-REQ-81, E01-REQ-84
- **Rule:** Le nom vient de la configuration, pris là où la ligne est écrite. L'identifiant reste disponible par l'API et le journal.
- **Rule:** Le gestionnaire échappe les sauts de ligne et les caractères de contrôle. Le masquage des secrets (AD-6, AD-26, AD-37) ne change pas.

### Recette sur le Pi

| Vérification | Attendu dans Portainer |
| --- | --- |
| Démarrage du hub | Heures de Paris, colonnes alignées, une rubrique par ligne |
| « Lumières Salon » allumée par l'API | Une ligne `Commande` avec le nom du groupe |
| Box Tydom débranchée 6 min, puis rebranchée | Lignes `WARN`, alerte ouverte puis résolue |
| Recherche de « WARN » | Les pannes et les échecs seulement |

### Vérification de conception

- Un module ajouté pour le gestionnaire, utilisé par `cmd/nestor-ia-hub` seul. `alertes` reçoit un logger. Diagramme `architecture-hub` à mettre à jour après validation ; `erd-modele`, API, Bruno et Playwright inchangés.
- Wiki : les textes cités restent valides ; ajouter à Exploitation un paragraphe « Lire les logs ».
- Aucun ADR nécessaire.

## Story 10 : deCONZ dans la pile du Pi

Story : [Intégrer deCONZ à la pile NestorIA](../tickets/story-integrer-deconz-a-la-pile-nestor-ia.md), exigences E01-REQ-85 à 91. Conception validée par VinZ & Caro le 02/01/2027 : sauvegarde tout de suite, bascule à leur retour. Elle remplace AD-8 : la pile du Pi contient le hub et deCONZ.

### Constats

| Constat | Source | Conséquence |
| --- | --- | --- |
| La pile Domoticz du Pi ne contient que `deconz` | `_docker/envs/pi/domotique-compose.yml` (dépôt domotique) | Une fois deCONZ déplacé, cette pile est vide et peut être supprimée |
| Les données (appairages, clés) sont dans un dossier du Pi, `/home/pi/appli/deCONZ` | même fichier | Le nouveau conteneur reprend le même dossier : ni copie, ni réappairage, ni nouvelle clé (AD-50) |
| Domoticz, sur le NAS, lit deCONZ par `192.168.1.83:9102` et `9143` | même fichier, plugin deCONZ | Ces ports restent publiés tant que Domoticz tourne |
| Le port VNC 5900 est publié, mais VNC est éteint | même fichier, variables commentées | Il n'est pas repris |
| L'image suit `latest`, reconstruite chaque lundi | `build-deconz.yml` (dépôt domotique) | Version fixée par son empreinte (AD-51) |
| « Stop » sur une pile Portainer retire ses conteneurs et garde sa définition | code de Portainer, `stack_stop.go` | L'ancienne pile reste prête pour un retour arrière |

### Service ajouté à `deploy/pi/docker-compose.yml`

```yaml
  deconz:
    image: docker.io/vzwingmadomatic/deconz:2.33.2-topology@sha256:ecd3683eb9193f1f0493678e512d4dd0aef339ac81d167a90c7db5dd45dfbd99
    container_name: deconz # même nom que l'ancien : les deux ne peuvent pas coexister
    restart: unless-stopped
    environment:
      DECONZ_WEB_PORT: "9102"
      DECONZ_WS_PORT: "9143"
      DECONZ_DEVICE: /dev/ttyUSB0
      DECONZ_BAUDRATE: "115200" # ConBee III
      DECONZ_UPNP: "0"
    devices:
      - /dev/serial/by-id/usb-dresden_elektronik_ConBee_III_DE03475794-if00-port0:/dev/ttyUSB0
    group_add: [dialout]
    volumes:
      - /etc/timezone:/etc/timezone:ro
      - /etc/localtime:/etc/localtime:ro
      - /home/pi/appli/deCONZ:/opt/deCONZ
    ports: # Phoscon et Domoticz, réseau de la maison seulement
      - "192.168.1.83:9102:9102"
      - "192.168.1.83:9143:9143"
    security_opt: ["no-new-privileges:true"]
    networks: [nestor-ia]
```

La surcharge de tests remet à zéro nom, ports, clé USB, groupe, volumes et variables de ce service, pour garder le faux deCONZ. La fusion des deux fichiers a été vérifiée avec `docker compose config` le 02/01/2027.

### Décisions

#### AD-49 — La pile du Pi contient le hub et deCONZ

- **Binds:** E01-REQ-85, E01-REQ-87, INV-1, INV-2 ; remplace AD-8
- **Prevents:** deux deCONZ qui se disputent la ConBee ; un hub arrêté parce que deCONZ ne démarre pas.
- **Rule:** Le conteneur garde le nom `deconz` et les ports 9102 et 9143. Docker refuse donc le second tant que le premier existe.
- **Rule:** Le hub n'a pas de `depends_on` vers deCONZ : sans la clé USB, les volets et le chauffage restent pilotables.
- **Rule:** Le hub garde l'adresse `http://192.168.1.83:9102`, valable avec l'ancienne comme avec la nouvelle pile. Elle deviendra `http://deconz:9102` à l'arrêt de Domoticz, quand les ports se fermeront.

#### AD-50 — Mêmes données, même dossier

- **Binds:** E01-REQ-86
- **Prevents:** la perte des appairages, et un retour arrière qui demande une restauration.
- **Rule:** Le service monte `/home/pi/appli/deCONZ`, sans copie ni volume Docker. Ce n'est pas un montage depuis le dépôt : Portainer Community suffit.
- **Alternative écartée:** un volume Docker, plus homogène avec `nestor-ia-donnees`, mais qui demande une copie et laisse deux jeux de données divergents après un retour arrière.

#### AD-51 — Version de deCONZ fixée, mise à jour volontaire

- **Binds:** E01-REQ-88, INV-9
- **Prevents:** un deCONZ changé sans qu'on le sache, alors que la CI ne peut pas essayer la vraie clé.
- **Rule:** L'image est fixée par version et empreinte. Dependabot propose les nouvelles versions dans une PR à part, jamais fusionnée automatiquement.
- **Limite:** l'image reste construite par le dépôt domotique, sans signature cosign. L'empreinte garantit que le Pi lance l'image choisie. La construction signée dans NestorIA reste à faire avant l'arrêt de ce dépôt (E12).

#### AD-52 — Durcissement limité

- **Binds:** INV-2
- **Rule:** `no-new-privileges` est gardé. Lecture seule et `cap_drop` ne s'appliquent pas : le script de démarrage de l'image change des droits et des groupes en root, puis passe à l'utilisateur `deconz`.

#### AD-53 — La base de deCONZ dans la sauvegarde quotidienne

- **Binds:** E01-REQ-90, E01-REQ-91, AD-5, AD-10, AD-38
- **Prevents:** la perte des appairages avec la carte SD.
- **Rule:** Le hub monte `/home/pi/appli/deCONZ` en lecture seule sur `/deconz` et lit `zll.db`. `NESTOR_IA_DECONZ_DOSSIER` donne ce dossier ; vide, rien n'est lu.
- **Rule:** La copie est retenue si aucun journal SQLite (`zll.db-journal`) n'existe et si le fichier n'a changé ni de taille ni de date pendant la lecture. Sinon, le hub réessaie quelques secondes plus tard, trois fois au plus.
- **Rule:** Sans copie valable, le reste est déposé pour le jour seulement et l'alerte `sauvegarde_en_echec` s'ouvre, comme pour Zigbee2MQTT.
- **Rule:** La base entre dans la liste fermée d'AD-38 sous le nom `deconz-zll.db`, dans l'archive déjà chiffrée. La restauration l'écrit dans le volume du hub ; une personne la replace dans le dossier de deCONZ arrêté.
- **Limite:** la base suffit pour une carte SD remplacée avec la même clé ConBee. Pour une clé ConBee remplacée, il faut la sauvegarde de Phoscon, faite une fois à la main avant la bascule.
- **Alternative écartée:** la sauvegarde de deCONZ par son API (`POST /config/export`). Plus complète, mais deCONZ sert ensuite le fichier sans clé d'accès à tout le Wi-Fi (essayé le 02/01/2027 avec deCONZ 2.33.2), et le hub devrait écrire dans deCONZ (AD-5).

### Livraison en deux PR

1. **Sauvegarde** : code du hub et montage en lecture seule. Ne touche pas à deCONZ ; seul le hub redémarre. Peut être publiée à distance.
2. **Pile** : service `deconz`. Fusionnée seulement avec VinZ & Caro sur place, selon la bascule ci-dessous.

### Bascule

Coupure prévue : une à deux minutes pour les lumières et les capteurs Zigbee ; volets et chauffage non touchés par deCONZ, mais indisponibles quelques secondes pendant que le hub redémarre.

- Avant : être à la maison, et vérifier que la sauvegarde de la veille contient la base de deCONZ.
1. Phoscon : télécharger une sauvegarde (*Gateway* → *Backup*) et la ranger hors du Pi. Supprimer ensuite `deCONZ.tar.gz` du dossier de deCONZ : il est lisible par tout le Wi-Fi.
2. Portainer, pile `nestor-ia` : désactiver *GitOps updates*.
3. Fusionner la PR, attendre la publication sur `deploy`.
4. Portainer, pile Domoticz du Pi : *Stop*. Vérifier que le conteneur `deconz` a disparu ; sinon, le supprimer (les données sont dans le dossier du Pi).
5. Pile `nestor-ia` : *Pull and redeploy*.
6. Vérifier (recette), puis réactiver *GitOps updates*.

Retour arrière : supprimer le conteneur `deconz`, puis *Start* sur l'ancienne pile. Le hub se reconnecte seul. Garder *GitOps updates* désactivé jusqu'au revert sur `main`.

Oubli de l'étape 2 : Docker refuse le second `deconz`, le déploiement échoue et l'ancien deCONZ continue.

### Recette sur le Pi

| Vérification | Attendu |
| --- | --- |
| Conteneurs de la pile `nestor-ia` | `nestor-ia-hub` et `deconz` en marche |
| Logs du hub | « connecté au flux deCONZ » |
| Une lumière commandée depuis NestorIA, puis depuis Domoticz | Elle répond ; l'état est juste des deux côtés |
| Équipements dans NestorIA | Les 17 équipements Zigbee ; seules les lumières coupées au mur sont injoignables |
| Redémarrage du Pi | Les deux conteneurs repartent seuls |
| Après une semaine | Ancienne pile supprimée, service retiré du dépôt domotique |

### Vérification de conception

- Aucune route, aucun test Bruno ou Playwright modifié. Dans le hub, seuls changent `sauvegarde`, une fonction de lecture dans `deconz` et leur branchement dans `cmd/nestor-ia-hub` ; aucun lien nouveau entre modules. Changent aussi : la pile, sa surcharge de tests, `dependabot.yml`, `dependances.yml`, la documentation et le wiki.
- Diagrammes : deCONZ passe dans la pile NestorIA, à reporter dans `architecture-globale` et `architecture-hub` après validation.
- ADR : aucun nouveau. L'[ADR-0031](../../../../../docs/architecture/adr/0031-deconz-conserve-bascule-suspendue.md) conserve deCONZ ; cette story ne change que l'endroit où il est déclaré.

## Stack

| Nom | Version |
| --- | --- |
| `github.com/coder/websocket` | v1.8.17 (proxy.golang.org, 18/12/2026) |

## Spine impact and deferred

Pas d'`arch-spine` : impact sur [docs/hub/modele-donnees.md](../../../../../docs/hub/modele-donnees.md), [docs/hub/api.md](../../../../../docs/hub/api.md), [docs/exploitation/deploiement.md](../../../../../docs/exploitation/deploiement.md) et `openapi.yaml`, mis à jour par la story.

Laissé à `bmad-build` : noms des fichiers et des fonctions, format exact des données fixes du faux deCONZ, découpage des commits.

Supervision, `/topology` et cartes Zigbee : voir la [story 4](#story-4--supervision-cartes-zigbee-raspberry-pi-et-nas).

## Assumptions

- L'événement WebSocket de deCONZ arrive dans le budget de 160 ms au p95 (AD-3) ; à mesurer sur le Pi.
- Story 3 : lecture Wi-Fi sans permission Freebox, `mafreebox.freebox.fr` résolu sans internet, durée d'association d'un téléphone parti ; à vérifier à la recette.
- Story 4 : marge de 150 Mo, volume Docker sur la carte SD, nom Freebox du NAS ; à confirmer à la validation ou à la recette.
- Les 5 lumières Hue sont variables (`lumiere`), Lumière TV G. comprise (confirmé par VinZ & Caro le 21/12/2026).

## Open questions

Story 10 : aucune pour la sauvegarde (AD-53). Domoticz n'est plus utilisé (VinZ & Caro, 02/01/2027) : AD-49 et E01-REQ-89 sont à alléger avant la bascule, avec leur accord.

Story 8 : conception d'ensemble à valider (AD-44 à AD-48).

Story 4 : aucune. Le NAS se sauvegarde une fois par mois entre 5 h et 9 h (VinZ & Caro, 22/12/2026) : `sauvegarde.heureUtc` vaut 01:00, soit 2 h à Paris en hiver et 3 h en été. Tranché le 22/12/2026 : WebDAV (AD-37), NAS allumé en permanence, seuils du Pi, seuils dans la configuration du hub (AD-41). Conception d'ensemble validée le 22/12/2026.

Story 3 : aucune. Conception validée le 21/12/2026. Tranché par VinZ & Caro : suivre le Player seul, pas la TV (AD-30) ; pas de répéteur Wi-Fi ; Freebox en API 16.1 (AD-31).

Story 2 : aucune. Tranché par VinZ & Caro le 21/12/2026 : la cuisine reste dans « Lumières Salon » ; « Lumières Bébé » s'ajoute ; « Toutes lumières » allume tout, veilleuse comprise ; « Allumer » rend à chacun son niveau, un niveau en % est commun à tous ; une lumière coupée au mur est seulement signalée. Conception d'ensemble validée le 21/12/2026, les 5 lumières Hue confirmées variables.

Story 6 : aucune, conception validée par VinZ & Caro le 21/12/2026.

Story deCONZ : aucune, les questions de la revue ont été tranchées par VinZ & Caro le 19/12/2026 (16 équipements, mesure sur la Prise Veilleuse Bébé, faux deCONZ d'après la documentation puis calé sur un relevé du Pi, Mosquitto retiré du Pi, adaptateur isolé).
