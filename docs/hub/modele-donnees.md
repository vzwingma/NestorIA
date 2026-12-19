# Modèle de données

Validé par VinZ & Caro le 19/12/2026 (document de revue « NestorIA : API locale, modèle de données et déploiement »). Le hub connaît des **pièces**, des **équipements** et, en story 1.2, des **groupes**, déclarés dans des fichiers YAML versionnés dans [`config/`](../../config). Ces fichiers sont la **seule source de vérité** : l'application les affiche en lecture seule dans un écran technique (`GET /api/v1/configuration`) et ne peut pas les modifier.

## Identifiants

- `id` : UUID (version 7 conseillée, horodatée et triable), en minuscules, attribué une fois à la création et **jamais modifié**. Renommer, déplacer ou changer de type un équipement ne change pas son `id`.
- Les références entre objets (`pieceId`, plus tard `membres` d'un groupe) utilisent l'UUID, jamais un nom.
- L'API, le journal et l'historique n'utilisent que l'UUID. Le `nom` est un libellé d'affichage, libre et modifiable.
- `alias` : nom court facultatif (`^[a-z0-9][a-z0-9-]{0,63}$`, unique), pour se repérer dans les fichiers et les journaux. Il n'est **jamais** une référence.
- Un UUID se génère avec `nestor-ia-hub id` (ou `docker exec nestor-ia-hub /nestor-ia-hub id`), ou n'importe quel outil. Un `id` est unique parmi tous les objets (pièces, équipements, groupes).

## Pièce (`pieces.yaml`)

| Champ | Type | Obligatoire | Valeurs possibles |
|---|---|---|---|
| `id` | UUID | oui | unique, immuable |
| `alias` | texte | non | voir Identifiants |
| `nom` | texte | oui | 1 à 64 caractères, unique parmi les pièces |
| `ordre` | entier | non | tri d'affichage, 0 par défaut |

## Équipement (`equipements.yaml`)

| Champ | Type | Obligatoire | Valeurs possibles |
|---|---|---|---|
| `id` | UUID | oui | unique, immuable |
| `alias` | texte | non | voir Identifiants |
| `nom` | texte | oui | 1 à 64 caractères |
| `pieceId` | UUID | oui | `id` d'une pièce déclarée |
| `type` | énumération | oui | voir Types |
| `protocole` | énumération | oui | `zigbee2mqtt` (story 1.1) ; `deconz` (story 1.5, transitoire) et `tydom` (E02) à venir |
| `adresse` | objet | oui | dépend du protocole, voir Adresses |
| `murale` | booléen | non | `true` : lumière commandée aussi par un interrupteur mural, « coupée au mur » sans alerte (E01-REQ-43) ; `lumiere` et `lumiere_switch` seulement ; `false` par défaut |

Les capacités ne se déclarent pas : elles découlent du type.

```yaml
equipements:
  - id: 01a28e1d-9f6a-7b74-b2cd-02d7616c5602
    alias: lumiere-salon
    nom: Lumière du salon
    pieceId: 01a28e1d-9f65-79de-990e-9a89139f2dbb
    type: lumiere
    protocole: zigbee2mqtt
    adresse: { nom: sim_lumiere_salon }
```

## Types et capacités

| Type | Capacités | Epic |
|---|---|---|
| `lumiere` | `marche`, `niveau` (lumière variable) | E01 |
| `lumiere_switch` | `marche` (lumière pilotée par un interrupteur) | E01 |
| `prise` | `marche` | E01 |
| `capteur_climat` | `temperature`, `humidite` | E01 |
| `capteur_ouverture` | `ouvert` (lecture seule) | E01 |
| `volet` | `ouvert`, `position` | E02 |
| `thermostat` | `consigne`, `temperature` | E02 |

| Capacité | Valeur | Bornes et unité | Commandable | Zigbee2MQTT |
|---|---|---|---|---|
| `marche` | booléen | `true` allumé, `false` éteint | oui | `state` ON / OFF |
| `niveau` | entier | 1 à 100 %, mémorisé (commande : 0 à 100) | oui | `brightness` 0 à 254 |
| `ouvert` | booléen | `true` ouvert, `false` fermé | volet oui, capteur non | `contact` inversé (capteur) |
| `position` | entier | 0 à 100 %, mémorisée, 100 = ouvert en grand | oui | `position` |
| `consigne` | décimal | 5 à 30 °C, pas de 0,5 | oui | `current_heating_setpoint` |
| `temperature` | décimal | °C | non | `temperature` |
| `humidite` | décimal | 0 à 100 % | non | `humidity` |

La pression publiée par certains capteurs est ignorée (E01-REQ-52).

### État binaire et niveau mémorisé

Une lumière variable (`marche` + `niveau`) et un volet (`ouvert` + `position`) suivent la même règle, reprise de Domoticz (`getLevelFromState` dans `global_data.lua`) :

- Éteindre (`marche: false`) ou fermer (`ouvert: false`) amène l'équipement à 0 % mais **garde en mémoire** le dernier niveau ou la dernière position.
- Allumer (`marche: true`) ou ouvrir (`ouvert: true`) ramène l'équipement à la valeur mémorisée ; 100 % si rien n'est mémorisé.
- Une commande de niveau ou de position de 1 à 100 place l'équipement à cette valeur, l'allume ou l'ouvre, et la mémorise.
- Une commande à 0 vaut éteindre ou fermer : la mémoire est gardée.

Exemple : volet ouvert à 50 %. « Fermer » : position réelle 0 %, `ouvert: false`, position mémorisée 50. « Ouvrir » : retour à 50 %. « Position 80 » : 80 %, mémorisée.

Une nouvelle commande sur un équipement remplace celle qui attend encore son accusé (comme Tydom) : la première reçoit `409 remplacee`.

Story 1.1 : la mémoire est celle de l'état courant tenu par le hub ; sa persistance au redémarrage arrive avec les états persistants (E01-REQ-23).

## Disponibilité

| Valeur | Sens |
|---|---|
| `disponible` | l'équipement répond (dernier message de disponibilité « en ligne » ou un état reçu) |
| `injoignable` | la passerelle le signale hors ligne, ou le hub a perdu le broker MQTT ; toute commande est refusée |
| `inconnue` | aucun message reçu depuis le démarrage du hub |

## Adresses

| Protocole | Champs de `adresse` | Exemple |
|---|---|---|
| `zigbee2mqtt` | `nom` : friendly_name Zigbee2MQTT, sans `#`, `+` ni `/`, unique | `{ nom: sim_lumiere_salon }` |
| `deconz` | `uniqueid` : identifiant unique deCONZ | story 1.5 |
| `tydom` | à définir | E02 |

Les adresses commençant par `sim_` sont jouées par le simulateur `nestor-ia-sim`.

## Groupes (`groupes.yaml`, story 1.2)

Un groupe rassemble des équipements de même famille, ou d'autres groupes, et se commande comme un équipement ; son état se recalcule quand un membre change, sans commander les autres (E01-REQ-12 à 15).

| Champ | Type | Obligatoire | Valeurs possibles |
|---|---|---|---|
| `id` | UUID | oui | unique parmi tous les objets, immuable |
| `alias` | texte | non | voir Identifiants |
| `nom` | texte | oui | 1 à 64 caractères |
| `famille` | énumération | oui | `lumieres`, `prises`, `volets` |
| `pieceId` | UUID | non | pièce du groupe ; absent pour un groupe de plusieurs pièces |
| `membres` | liste d'UUID | oui | au moins 1 ; équipements de la famille ou groupes de la même famille |

- Capacités du groupe = celles de sa famille (volets : `ouvert`, `position`).
- Une commande s'applique une fois à chaque équipement final, même atteint par deux sous-groupes ; un membre qui ne répond pas est signalé (réponse 207), les autres sont commandés quand même.
- Ouvrir un groupe mixte : chaque volet revient à sa propre position mémorisée.
- État : valeur commune si tous les équipements finals l'ont, sinon `mixte` avec le minimum et le maximum.
- Refusés au démarrage : un groupe qui se contient lui-même (directement ou par imbrication), un membre inconnu, un membre d'une autre famille.

```yaml
groupes:
  - id: 0194e2b0-0001-7a00-8000-000000000001
    nom: Volets Salon
    famille: volets
    membres: [<volet salon 1>, <volet salon 2>]
  - id: 0194e2b0-0003-7a00-8000-000000000003
    nom: Tous Volets
    famille: volets
    membres: [0194e2b0-0001-7a00-8000-000000000001, <Volets Chambres>]
```

## Validation

Le hub refuse de démarrer (et `nestor-ia-hub config verifier` échoue) en nommant le fichier, la ligne et l'erreur si un champ est inconnu ou manquant, si une valeur sort de ses valeurs possibles, si un `id`, un `alias`, un nom de pièce ou une adresse est en double, ou si une référence ne renvoie à rien. Exemple :

```
configuration invalide : config/equipements.yaml, ligne 9 : équipement n°2 : pieceId "…" ne renvoie à aucune pièce
```

L'empreinte servie par `/api/v1/configuration` (SHA-256 des fichiers, dans l'ordre de lecture) identifie la configuration en service.
