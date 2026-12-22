---
title: "Conception technique de l'epic E02 : Tydom natif (story des volets d'abord)"
template: arch-epic
status: draft
created: "2026-12-22"
updated: "2026-12-22"
sources:
  - _bmad-output/initiative-nestor-ia/tickets/epic-tydom-natif/epic-tydom-natif.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-tydom-natif/tickets/story-piloter-les-volets-par-tydom.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md
  - _bmad-output/initiative-nestor-ia/prd-nestor-ia/inventaire-parite.md
  - docs/architecture/adr/0007-tydom-natif-tls-ancien.md
  - docs/hub/api.md
  - docs/hub/modele-donnees.md
  - docs/exploitation/deploiement.md
  - composants/hub/internal/modele/groupe.go
  - composants/hub/internal/pilotage/multi.go
  - composants/hub/cmd/nestor-ia-hub/main.go
  - https://github.com/vzwingma/domotique/tree/master/tydom-bridge
  - https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/global_data.lua
  - https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Tydom_volets_setPosition.lua
  - https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Tydom_volets_getPosition.lua
  - https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Groupes_Volets.lua
  - https://github.com/CyrilP/hass-deltadore-tydom-component
---

# Conception technique de l'epic E02 : Tydom natif

Conception validée par VinZ & Caro le 22/12/2026. Révision du même jour, à leur demande : chiffrement ancien isolé dans un relais (AD-2, AD-11), à valider. Aucun code n'est encore écrit.

## Table of Contents

- [Context and inherited spine](#context-and-inherited-spine) : epic, story, décisions reprises d'E01
- [Codebase grounding](#codebase-grounding) : ce qui existe dans le hub et dans Domoticz
- [Story seam contracts](#story-seam-contracts) : API, échanges avec la box, commande en ligne
- [Data schema and migrations](#data-schema-and-migrations) : volets, groupes, fichiers, déploiement
- [Component and state flows](#component-and-state-flows) : commande, mouvement, connexion
- [Invariants and decisions](#invariants-and-decisions) : AD-1 à AD-11
- [Recette](#recette) : essai préalable, étapes humaines, essais sur le Pi
- [Stack](#stack)
- [Spine impact and deferred](#spine-impact-and-deferred) : documents à modifier au build, conflits évités
- [Assumptions](#assumptions)
- [Open questions](#open-questions)

## Context and inherited spine

- Epic : [Le hub pilote les volets et le chauffage par la box Tydom](../epic-tydom-natif.md) (E02).
- Story détaillée ici : [Piloter les volets par Tydom](../tickets/story-piloter-les-volets-par-tydom.md), E02-REQ-01 à 21 et 26. La story du chauffage recevra sa section avant son build.
- OKR : parité Domoticz (OKR-1). Le délai local (OKR-3) porte sur les lumières ; aucune valeur Domoticz n'a été mesurée pour les volets.
- Invariants : INV-1 (local d'abord), INV-2 (aucun port entrant), INV-3 (identité obligatoire), INV-6 (journal complet), INV-7 (déploiement industrialisé).
- Pas d'`arch-spine` parent. Les `AD-n` de ce document commencent à AD-1 et se citent « E02 AD-n » ailleurs. Ceux du [socle](../../epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md) sont cités « E01 AD-n ».
- Décision liée : [ADR-0007](../../../../../docs/architecture/adr/0007-tydom-natif-tls-ancien.md).
- Repris d'E01 sans changement : adaptateur isolé (AD-10), arrêt dans l'ordre (AD-11), journal contrôlé avant la commande (AD-14), état de groupe calculé à la lecture (AD-19), envois simultanés (AD-20), `commandeId` (AD-22), secrets chiffrés (AD-26), états conservés (AD-27), une alerte par condition (AD-28).

## Codebase grounding

| Existant | Rôle aujourd'hui | Ce que la story en fait |
| --- | --- | --- |
| `internal/pilotage` | Interface `Passerelle`, aiguilleur `Multi`, `Ordres`, `Diffuser` | Un protocole de plus ; signatures inchangées |
| `internal/modele` | Types, capacités, `Instantane`, familles de groupes | Type `volet`, capacités `ouvert` et `position`, famille `volets`, champ `Mouvement` |
| `internal/config` | Protocoles enregistrés, une clé d'adresse par protocole | Protocole `tydom`, clé `endpoint` |
| `internal/secrets` | Chiffrement AES-256-GCM, écriture atomique | Réutilisé tel quel pour `tydom.acces` |
| `internal/alertes`, `internal/etats` | Alertes par condition, `etats.json` | Une alerte ajoutée ; mémoire de position conservée |
| `internal/presence` | Réécrit toute la table des mesures | À corriger avant qu'une autre source écrive (AD-10) |
| `cmd/nestor-ia-sim` | Faux deCONZ, fausse Freebox | Commande `tydom` : fausse box, avec sa clé courte (jamais publiée) |
| `composants/hub/Dockerfile` | Une image, un programme | Second programme `nestor-ia-tydom-tls` dans l'image du hub (AD-2) |

| Domoticz | Constat | Conséquence |
| --- | --- | --- |
| `Tydom_volets_setPosition` | Fermer envoie 0, ouvrir renvoie la position mémorisée | Même règle (AD-7) |
| `Tydom_volets_getPosition` | Relit toutes les 30 min, écart de 1 % toléré, 3 reprises | Le hub suit les messages de la box ; tolérance gardée (AD-6) |
| `Tydom_refresh_values` | `refresh/all` toutes les 12 min | Même rythme (AD-8) |
| `Groupes_Volets` | 3 groupes, envois en parallèle | Mêmes groupes (AD-9) |
| Bridge Node.js | Sur le NAS, connecté à la box en local | Reste en marche jusqu'à l'arrêt de Domoticz (E12) |

Relevé fait par lecture du code : la commande `graphify` n'est pas installée dans cet environnement.

## Story seam contracts

### API locale

Aucune route ajoutée. Changements prévus dans `openapi.yaml` et [api.md](../../../../../docs/hub/api.md), écrits au build :

| Route | Changement |
| --- | --- |
| `GET /api/v1/equipements`, `/{id}` | Type `volet`, état `ouvert` et `position` ; champ facultatif `mouvement: { cible, depuis }`, présent pendant un mouvement |
| `POST /api/v1/equipements/{id}/commandes` | Capacités `ouvert` et `position` ; réponse **202** quand le volet part |
| `GET /api/v1/groupes`, `/{id}` | Famille `volets`, état `ouvert { valeur, mixte }` et `position { mixte, valeur }` ou `{ mixte, min, max }` |
| `POST /api/v1/groupes/{id}/commandes` | Réponse **202** ou 207 ; le résultat de chaque volet porte son `mouvement` |
| `GET /api/v1/equipements/hors-inventaire` | Équipements de la box, `protocole: tydom`, `uniqueid` = `<appareil>/<endpoint>` |
| `GET /api/v1/mesures-techniques`, `/alertes` | Nouvelles valeurs seulement (AD-10) |

Commande d'un volet : `{"capacite": "position", "valeur": 40}`. La réponse 202 :

```json
{
  "equipement": {
    "nom": "Volet Bébé",
    "type": "volet",
    "etat": { "ouvert": true, "position": 100 },
    "mouvement": { "cible": 40, "depuis": "2026-12-22T07:30:00Z" }
  }
}
```

`etat` garde la dernière position reçue de la box ; `mouvement.cible` dit où va le volet. Extrait : les autres champs, dont `delaiMs`, ne changent pas.

| Réponse | Quand |
| --- | --- |
| 200 | Volet déjà à la position demandée (à 1 % près), aucun mouvement |
| 202 | La box a accepté la commande, le volet part |
| 409 `remplacee` | Une autre commande est arrivée avant la réponse de la box |
| 422 `valeur_invalide` | Position hors de 0 à 100 |
| 503 `injoignable` | Box ou volet injoignable, rien n'est envoyé ; ou commande refusée par la box |
| 504 `sans_accuse` | Aucune réponse de la box en 5 s |

Groupe : 200 si tous les volets sont déjà en place ; 202 si tous sont acceptés et qu'au moins un part ; 207 dès qu'un volet échoue.

### Échanges avec la box

HTTPS puis WebSocket vers `NESTOR_IA_TYDOM_HOTE`, à travers le relais (AD-2), authentification Digest avec l'identifiant (MAC) et le mot de passe de la box. Les messages sont des requêtes et des réponses HTTP transportées dans le WebSocket, reliées par l'en-tête `transac-id`.

| Appel | Usage |
| --- | --- |
| `GET /ping` | Vérifier la connexion toutes les 30 s |
| `GET /configs/file` | Noms des équipements, pour l'inventaire |
| `GET /devices/data` | Lire les états |
| `POST /refresh/all` | Demander à la box de réinterroger les moteurs |
| `PUT /devices/<appareil>/endpoints/<endpoint>/data` | Seule écriture : `[{"name":"position","value":40}]` |
| Message `PUT /devices/data` reçu | Nouvel état poussé par la box |

### Commande en ligne

`docker exec -it nestor-ia-hub /nestor-ia-hub tydom autoriser` lit d'abord l'empreinte du certificat de la box, par un relais qui ne transmet rien, et la fait confirmer. Elle demande ensuite l'identifiant et le mot de passe (saisie masquée), vérifie la connexion par le relais normal, écrit `tydom.acces`, puis liste les équipements avec leur adresse `<appareil>/<endpoint>`. Rien n'est écrit si la box refuse.

## Data schema and migrations

Les YAML restent la source de vérité. Pas de migration : ajouts seulement.

| Champ | Valeur | Règle |
| --- | --- | --- |
| `type` | `volet` | Capacités `ouvert` (booléen) et `position` (0 à 100, 100 = ouvert) |
| `protocole` | `tydom` | Admet `volet` ; le thermostat en story 2 |
| `adresse.endpoint` | `<appareil>/<endpoint>` | Deux nombres, unique dans la configuration |
| `famille` | `volets` | Admet `volet` ; capacités `ouvert`, `position` |

Contenu proposé pour `config/equipements.yaml`, repris de `TYDOM_DEVICES` :

```yaml
  - id: 01a29b0c-8a94-7efc-aa91-7878b2c369da
    alias: volet-salon-g
    nom: Volet Salon G
    pieceId: 01a29939-1dc5-79bf-8293-3be1eb23d8b9 # Salon
    type: volet
    protocole: tydom
    adresse: { endpoint: "1612171343/1612171343" }
  - id: 01a29b0c-8a99-785c-b740-14546345a3bd
    alias: volet-salon-d
    nom: Volet Salon D
    pieceId: 01a29939-1dc5-79bf-8293-3be1eb23d8b9 # Salon
    type: volet
    protocole: tydom
    adresse: { endpoint: "1612171455/1612171455" }
  - id: 01a29b0c-8a9e-7325-b547-1c3a9e966b65
    alias: volet-bebe
    nom: Volet Bébé
    pieceId: 01a29939-1e9a-78f4-b6d0-ffd1e4e6ea57 # Chambre Bébé
    type: volet
    protocole: tydom
    adresse: { endpoint: "1612171345/1612171343" }
  - id: 01a29b0c-8aa2-7e56-8a0f-7cd807a31be9
    alias: volet-nous
    nom: Volet Nous
    pieceId: 01a29939-1e57-77ff-94b2-04d794e81c5f # Chambre Nous
    type: volet
    protocole: tydom
    adresse: { endpoint: "1612171344/1612171343" }
```

Contenu proposé pour `config/groupes.yaml`, repris de `Groupes_Volets` :

```yaml
  - id: 01a29b0c-8aa7-7764-86f8-3018f0d44320
    alias: volets-salon
    nom: Volets Salon
    famille: volets
    pieceId: 01a29939-1dc5-79bf-8293-3be1eb23d8b9
    membres:
      - 01a29b0c-8a94-7efc-aa91-7878b2c369da # Volet Salon G
      - 01a29b0c-8a99-785c-b740-14546345a3bd # Volet Salon D
  - id: 01a29b0c-8aab-7019-9df6-c777206a00ab
    alias: volets-chambres
    nom: Volets Chambres
    famille: volets
    membres:
      - 01a29b0c-8a9e-7325-b547-1c3a9e966b65 # Volet Bébé
      - 01a29b0c-8aa2-7e56-8a0f-7cd807a31be9 # Volet Nous
  - id: 01a29b0c-8aae-79c5-8eee-acca855c4ca9
    alias: tous-volets
    nom: Tous Volets
    famille: volets
    membres:
      - 01a29b0c-8aa7-7764-86f8-3018f0d44320 # groupe Volets Salon
      - 01a29b0c-8aab-7019-9df6-c777206a00ab # groupe Volets Chambres
```

Fichiers du volume `/donnees` :

| Fichier | Contenu | Droits |
| --- | --- | --- |
| `tydom.acces` (nouveau) | Identifiant, mot de passe et empreinte du certificat, chiffrés | 0600 |
| `etats.json` | Dernier état des volets et position mémorisée, comme les autres équipements ; jamais le mouvement | 0600 |

Déploiement : même conteneur et même image, avec un second programme de 4,4 Mo ; aucun port ajouté. Une variable dans la pile Portainer, `NESTOR_IA_TYDOM_HOTE` (adresse IP locale de la box). `NESTOR_IA_CHIFFREMENT_CLE` sert déjà à la Freebox. Le délai d'arrêt de 20 s suffit, car la réponse de la box est attendue 5 s au plus.

Retour arrière : revert du commit. L'ancienne version ignore `tydom.acces` ; les volets restent pilotables par Domoticz.

## Component and state flows

Où s'arrête le chiffrement ancien :

```mermaid
flowchart LR
  subgraph C[Conteneur nestor-ia-hub]
    H["nestor-ia-hub<br/>mot de passe, Digest, messages<br/>TLS normal"]
    R["nestor-ia-tydom-tls<br/>TLS ancien et empreinte<br/>aucun secret"]
  end
  H <-- "canal privé, sans port" --> R
  R <-- "TLS ancien" --> B[Box Tydom]
  H <-- "TLS normal" --> F[Freebox, NAS, AWS]
```

Commande d'un volet :

```mermaid
sequenceDiagram
  participant C as Client
  participant A as API du hub
  participant T as Adaptateur tydom
  participant B as Box Tydom
  C->>A: POST commandes (position 40)
  A->>T: Commander
  T->>B: PUT data, position 40
  alt réponse 2xx en 5 s au plus
    B-->>T: 200
    T-->>A: acceptée, cible 40
    A-->>C: 202, mouvement vers 40
    B-->>T: positions reçues
    Note over T: 40 atteint à 1 % près, mouvement effacé
  else refus de la box
    A-->>C: 503 injoignable
  else aucune réponse en 5 s
    A-->>C: 504 sans_accuse
  end
```

État d'un volet :

```mermaid
stateDiagram-v2
  [*] --> Inconnu
  Inconnu --> Repos: état lu
  Repos --> Mouvement: commande acceptée
  Mouvement --> Mouvement: nouvelle commande, nouvelle cible
  Mouvement --> Repos: cible atteinte, ou 90 s écoulées
  Repos --> Injoignable: connexion perdue
  Mouvement --> Injoignable: connexion perdue, mouvement effacé
  Injoignable --> Repos: états relus
```

Connexion à la box :

```mermaid
flowchart TD
  A[Lire tydom.acces] -- absent ou illisible --> N[Alerte tydom_non_autorisee ; volets injoignables]
  A -- lu --> C[Relais : connexion TLS]
  C -- autre certificat --> N
  C -- certificat enregistré --> D[Authentification Digest]
  D -- refusée --> N
  N -- toutes les 5 min --> A
  D -- acceptée --> L[Relire les états, puis volets disponibles]
  L --> S[Suivre les messages ; ping toutes les 30 s]
  S -- coupure --> R[Volets injoignables ; nouvel essai après 1 s, puis jusqu'à 30 s]
  C -- pas de réponse --> R
  R --> C
  R -- depuis 5 min --> M[Alerte passerelle_muette]
```

## Invariants and decisions

### AD-1 — Adaptateur natif, essayé d'abord sur la vraie box
- **Binds:** E02-REQ-01, 21, INV-1, E01 AD-1, E01 AD-10
- **Prevents:** une story entière construite sur une connexion que la vraie box refuse.
- **Rule:** Le code propre à Tydom reste dans `internal/tydom` et `internal/tydom/faux`. Seuls les programmes de `cmd/` les importent.
- **Rule:** Le build commence par un essai sur la vraie box : version TLS, suite, longueur de la clé, authentification, deux sessions en même temps, messages reçus. IF l'essai échoue, THEN le build s'arrête et la conception revient à VinZ & Caro.
- **Why:** la même logique est prouvée sur une fausse box, pas encore sur la vraie. Repli : appeler le bridge Node.js existant (ADR-0007).

### AD-2 — Chiffrement ancien enfermé dans un relais
- **Binds:** E02-REQ-13, 26, ADR-0007
- **Prevents:** un hub entier affaibli par la box, ou un mot de passe envoyé à un appareil qui se fait passer pour elle.
- **Rule:** Le programme `nestor-ia-hub` garde les réglages TLS par défaut de Go. Seul `nestor-ia-tydom-tls` déclare `rsa1024min=0`. Un test en CI lit ce réglage dans les deux programmes construits et échoue s'il est ailleurs.
- **Rule:** Le relais joint une seule adresse, privée et donnée en chiffres, sans résolution de nom. Il admet une version TLS et une suite, celles relevées sur la vraie box.
- **Rule:** Le relais compare l'empreinte SHA-256 du certificat avant de transmettre le moindre octet. IF elle diffère, THEN il s'arrête.
- **Rule:** Le hub lance le relais avec un environnement vide et un canal privé hérité, sans port ni fichier. Il lui donne l'adresse et l'empreinte, rien d'autre.
- **Rule:** Le relais n'utilise que la bibliothèque standard, sans code HTTP ni JSON. Un test vérifie ses dépendances.
- **Rule:** Le relais s'arrête avec sa connexion ou avec le hub. Son arrêt compte comme une connexion perdue (AD-8).
- **Why:** Go n'a pas de réglage par connexion ; un programme séparé est la plus petite unité possible.
- **Limite:** la clé de la box reste faible. Le relais protège le reste du hub, pas la liaison elle-même. Si la box n'accepte que l'échange de clé RSA, un trafic enregistré pourrait être déchiffré plus tard ; l'essai préalable le dira.

### AD-3 — Box en lecture et position seulement
- **Binds:** E02-REQ-19
- **Prevents:** une box dont les scénarios ou les associations changent à cause du hub.
- **Rule:** Le client n'offre que les appels du tableau [Échanges avec la box](#échanges-avec-la-box). La seule donnée écrite est `position`.
- **Rule:** La fausse box enregistre chaque appel ; un test échoue si un autre appel apparaît.

### AD-4 — Accès saisi une fois, chiffré
- **Binds:** E02-REQ-12, 14, E01 AD-26
- **Prevents:** un mot de passe lisible dans Portainer, dans le dépôt ou dans une sauvegarde.
- **Rule:** `tydom autoriser` est la seule façon d'enregistrer l'accès. Le paquet `secrets` le chiffre avec `NESTOR_IA_CHIFFREMENT_CLE`.
- **Rule:** L'identifiant, le mot de passe et l'en-tête d'authentification sont masqués dans chaque erreur et chaque log.
- **Rule:** IF l'accès est absent, illisible ou refusé, THEN le hub démarre quand même, les volets sont injoignables et l'alerte s'ouvre. Il réessaie toutes les 5 min.
- **Why:** les lumières ne doivent pas dépendre de la box Tydom.

### AD-5 — Réponse dès que la box accepte
- **Binds:** E02-REQ-04, 08, INV-6
- **Prevents:** un client qui attend 30 s la fin de la course, ou qui croit le volet arrivé.
- **Rule:** Une commande réussit quand la box répond 2xx en 5 s au plus. L'API répond 202 avec la position visée.
- **Rule:** Le journal note le succès et le délai à l'acceptation, pas à l'arrivée.
- **Rule:** L'arrêt du hub attend le plus long délai d'accusé des passerelles, plus 3 s.
- **Why:** une lumière confirme son état aussitôt ; un volet met plusieurs secondes à arriver.
- **Limite:** la box accepte la commande, elle ne garantit pas que le moteur bouge. AD-6 couvre ce cas.

### AD-6 — Fin du mouvement
- **Binds:** E02-REQ-05, 06, 07
- **Prevents:** un volet affiché « en mouvement » sans fin.
- **Rule:** Le mouvement finit quand la position reçue est à 1 % au plus de la cible. IF 90 s passent, THEN le hub efface le mouvement, garde la dernière position reçue et écrit une ligne de log.
- **Rule:** Une nouvelle commande remplace la cible et relance les 90 s. Le code 409 ne concerne qu'une commande encore sans réponse de la box.
- **Limite:** un volet non arrivé n'ouvre pas d'alerte : Domoticz n'en a pas.

### AD-7 — Position mémorisée au repos seulement
- **Binds:** E02-REQ-02, 03, 09
- **Prevents:** un volet fermé à la télécommande qui rouvre à 12 %, une position de passage.
- **Rule:** La position 0 donne `ouvert: false` et garde la mémoire. Une position supérieure à 0 est mémorisée si elle est la cible atteinte, ou si elle n'a pas changé depuis 10 s.
- **Rule:** Ouvrir envoie la position mémorisée, ou 100 sans mémoire.
- **Limite:** tant que Domoticz tourne, sa relecture peut capter une position de passage et la renvoyer au volet. Le défaut existe déjà et disparaît avec Domoticz (E12).

### AD-8 — Connexion suivie et états relus
- **Binds:** E02-REQ-16, 17, E01 AD-4
- **Prevents:** des positions périmées présentées comme actuelles.
- **Rule:** Un `ping` part toutes les 30 s. Sans réponse en 5 s, la connexion est perdue et les volets sont injoignables.
- **Rule:** Le hub relit les états à chaque connexion avant de rétablir la disponibilité, puis demande `refresh/all` toutes les 12 min.
- **Rule:** Un volet absent de la réponse ou en erreur est injoignable. Une valeur que la box ne marque pas à jour est ignorée.

### AD-9 — Groupes de volets
- **Binds:** E02-REQ-10, 11, E01 AD-19, E01 AD-20
- **Prevents:** un second moteur de groupes pour les volets.
- **Rule:** La famille `volets` utilise le moteur de la story 1.2. Un groupe est `ouvert` si au moins un volet disponible l'est, `mixte` si leurs états diffèrent.
- **Rule:** Ouvrir un groupe rend à chaque volet sa position. Commander une position l'envoie à tous.

### AD-10 — Supervision commune, dans les deux ordres de build
- **Binds:** E02-REQ-14, 15, 18, E01 AD-28, E01 AD-33 et AD-39 (proposés, PR 61)
- **Prevents:** deux formes de mesures ou d'alertes, ou une story bloquée par l'autre.
- **Rule:** La mesure `tydom` vaut `normale` ou `injoignable`. Elle existe dès qu'un équipement utilise le protocole `tydom`.
- **Rule:** Les formes ne changent pas ; seules ces valeurs s'ajoutent :

| Alerte | Cible | Ouverture | Résolution |
| --- | --- | --- | --- |
| `passerelle_muette` | mesure `tydom` | Box sans réponse depuis 5 min | Box connectée, états relus |
| `tydom_non_autorisee` | mesure `tydom` | Accès absent, illisible ou refusé, ou certificat changé ; remplace `passerelle_muette` | Connexion acceptée |

- **Rule:** Box muette ou non autorisée : aucune alerte par volet.
- **Rule:** Chaque producteur n'écrit que ses mesures dans `etats.json`, et l'API les réunit. La story construite en premier, 1.4 ou 2.1, fait cette correction dans `presence`.

| Construite en second | Ce qu'elle ajoute |
| --- | --- |
| 2.1 après 1.4 | Volets dans les règles `equipement_injoignable`, `tydom.acces` dans l'archive de sauvegarde, `Sante` sans pile pour Tydom |
| 1.4 après 2.1 | Les mêmes trois points, dans son propre périmètre ; `passerelle_muette` existe déjà et gagne la cible `deconz` |

### AD-11 — Box traitée comme non sûre
- **Binds:** E02-REQ-13, 19, 26
- **Prevents:** une fausse box qui agit sur autre chose que l'affichage des volets.
- **Rule:** Le hub calcule lui-même la réponse Digest. Le mot de passe ne sort jamais de son processus.
- **Rule:** Le hub borne la taille et la durée de chaque message, ne suit aucune redirection et ignore tout message hors du tableau [Échanges avec la box](#échanges-avec-la-box).
- **Rule:** Une valeur reçue n'est gardée que si elle est attendue : une position de 0 à 100, pour un équipement déclaré.
- **Rule:** Un message de la box ne déclenche jamais de commande.
- **Limite:** une fausse box pourrait mentir sur une position et capter une empreinte du mot de passe. Conseil : un mot de passe de box long, utilisé nulle part ailleurs.

## Recette

Essai préalable, au tout début du build (AD-1) : lancé depuis le Pi ou le PC, en lecture seule, puis un seul volet avec accord.

Étapes humaines : fixer l'adresse IP de la box dans la Freebox, ajouter `NESTOR_IA_TYDOM_HOTE` dans Portainer, retrouver l'identifiant et le mot de passe déjà utilisés par le bridge, lancer `tydom autoriser`.

| Essai sur le Pi | Attendu |
| --- | --- |
| Internet coupé et bridge arrêté, « Tous Volets » fermé puis ouvert | Tous à 0, puis chacun à sa position |
| Durée réelle d'une course complète | Inférieure à 90 s ; sinon revoir AD-6 |
| Volet fermé puis arrêté à mi-course à la télécommande | Nouvelle position dans le hub ; délai noté |
| Bridge et hub connectés ensemble pendant une journée | Aucune coupure de l'un par l'autre |
| Box débranchée 6 min, puis rebranchée | Volets injoignables, `passerelle_muette`, puis tout revient |

Tests automatiques : fausse box avec clé de 512 bits, authentification Digest et volets à durée réglable ; requêtes Bruno, tests d'intégration et parcours Playwright des routes changées ; un test par script Domoticz repris.

## Stack

| Name | Version |
| --- | --- |
| `github.com/coder/websocket` | v1.8.17 (déjà présent) |

Dépendance envisagée : `golang.org/x/term`, pour masquer la saisie du mot de passe ; version fixée au build.

## Spine impact and deferred

Écrit au build seulement, pour ne pas gêner les conceptions 1.4, 3.1 et 5.1 menées en parallèle :

- `docs/hub/api.md` (réponse 202, `mouvement`, délai de 5 s à côté des 2 s des lumières), `docs/hub/modele-donnees.md`, `docs/exploitation/deploiement.md`, `openapi.yaml`.
- `T/tickets.toml` à la racine de l'initiative : epic E02 découpé.
- Diagramme `architecture-hub` : module `tydom`, programme `nestor-ia-tydom-tls`, ses liens avec `cmd`, `pilotage`, `secrets`, `alertes`, `modele`, et la box. Diagramme `erd-modele` : nouvelles valeurs de type, protocole et famille. Ce delta s'approuve avec cette conception. Contrôle Archify non lancé : aucun code ne change.

Les stories 1.4 (client WebDAV) et 5.1 (client AWS) n'ont plus de règle à ajouter sur les clés courtes : le hub garde les réglages par défaut de Go (AD-2).

Laissé à `bmad-build` : noms des fichiers et fonctions, découpage des commits. Laissé à la story 2 : consigne, hors gel, température.

## Assumptions

À vérifier sur la vraie box ; seule une fausse box a été essayée :

- Elle accepte deux connexions locales en même temps (bridge et hub).
- Elle publie sans délai un volet bougé à la télécommande. Sinon, la relecture de 12 min prend le relais.
- Son certificat ne change pas à chaque redémarrage.
- Elle fonctionne en local sans internet.
- Une course complète dure moins de 90 s.
- Un champ `error` non nul signifie un volet injoignable.

## Open questions

Story 1 : isolation du chiffrement ancien par un relais (AD-2, AD-11, ADR-0007), à valider par VinZ & Caro. Déjà validé le 22/12/2026 : hub relié directement à la box, empreinte du certificat vérifiée ; deux stories, volets puis chauffage ; réponse dès que la box accepte (AD-5) ; pas de bouton « stop ».

Story 2 : hors gel et chauffe-eau, voir les notes de l'[epic](../epic-tydom-natif.md).
