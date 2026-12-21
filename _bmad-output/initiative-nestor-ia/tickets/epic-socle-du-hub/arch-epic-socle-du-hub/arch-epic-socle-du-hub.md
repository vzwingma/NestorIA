---
title: "Conception technique de l'epic E01 : socle du hub (story deCONZ d'abord)"
template: arch-epic
status: draft
created: "2026-12-19"
updated: "2026-12-21"
sources:
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-les-vrais-equipements-zigbee-par-deconz.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub.md
  - _bmad-output/initiative-nestor-ia/plan-1-5-corrections-revue.md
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
- [Stack](#stack) : dépendance WebSocket
- [Spine impact and deferred](#spine-impact-and-deferred) : ce qui reste aux autres stories
- [Assumptions](#assumptions)
- [Open questions](#open-questions)

## Context and inherited spine

- Epic : [Le hub pilote en local des équipements simulés et la Freebox](../epic-socle-du-hub.md) (E01).
- Story détaillée ici : [Piloter les vrais équipements Zigbee par deCONZ](../tickets/story-piloter-les-vrais-equipements-zigbee-par-deconz.md), exigences E01-REQ-35, 36, 38, 39, 51, 52. La story de fiabilisation a [sa section](#story-6--fiabiliser-le-pilotage-local). Les stories groupes, Freebox et supervision recevront leur section avant leur build.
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

Le bouton « Interrupteur Veilleuse Bébé » (cluster Multistate Input) reste hors inventaire : il n'a pas d'état pilotable.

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
| Observation WebSocket fraîche de la même ressource, après la mise en incertitude | Elle rétablit la confiance dès qu'elle couvre, seule ou avec d'autres observations fraîches, toutes les valeurs que les `PUT` non confirmés ont pu modifier. Un événement partiel ou de seule disponibilité ne suffit pas. |
| Relecture REST fraîche de la même ressource | Une lecture lancée après la mise en incertitude et la fin des envois locaux en cause peut rétablir la confiance si elle fournit toutes ces valeurs. Elle ne confirme aucune commande en cours ni passée. |

La reprise ne prend en compte que des observations retenues par les règles de fraîcheur de l'adaptateur. Une relecture déjà lancée avant la fin de l'envoi, ou une preuve devenue antérieure à une nouvelle mise en incertitude, ne peut pas rétablir la confiance. Une commande partie sur un état incertain garde ses règles d'accusé jusqu'à sa fin, même si une relecture rétablit la confiance entre-temps. Si le flux est coupé, AD-4 reste prioritaire : la disponibilité ne revient qu'après la reconnexion et la relecture prévues.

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

## Stack

| Nom | Version |
| --- | --- |
| `github.com/coder/websocket` | v1.8.17 (proxy.golang.org, 18/12/2026) |

## Spine impact and deferred

Pas d'`arch-spine` : impact sur [docs/hub/modele-donnees.md](../../../../../docs/hub/modele-donnees.md), [docs/hub/api.md](../../../../../docs/hub/api.md), [docs/exploitation/deploiement.md](../../../../../docs/exploitation/deploiement.md) et `openapi.yaml`, mis à jour par la story.

Laissé à `bmad-build` : noms des fichiers et des fonctions, format exact des données fixes du faux deCONZ, découpage des commits.

Laissé aux autres stories : groupes (story 2), Freebox et présence (story 3), supervision, `/topology` et cartes Zigbee (story 4). Chacune reçoit sa section ici avant son build.

## Assumptions

- L'événement WebSocket de deCONZ arrive dans le budget de 160 ms au p95 (AD-3) ; à mesurer sur le Pi.
- Les 5 lumières Hue sont variables (`lumiere`), Lumière TV G. comprise.

## Open questions

Story 6 : aucune, conception validée par VinZ & Caro le 21/12/2026.

Story deCONZ : aucune, les questions de la revue ont été tranchées par VinZ & Caro le 19/12/2026 (16 équipements, mesure sur la Prise Veilleuse Bébé, faux deCONZ d'après la documentation puis calé sur un relevé du Pi, Mosquitto retiré du Pi, adaptateur isolé).
