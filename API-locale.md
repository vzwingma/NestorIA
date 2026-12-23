# API locale

Source : [docs/hub/api.md](https://github.com/vzwingma/NestorIA/blob/main/docs/hub/api.md) et le contrat [`openapi.yaml`](https://github.com/vzwingma/NestorIA/blob/main/composants/hub/internal/api/openapi.yaml), publié par le hub (`GET /api/v1/openapi.yaml`). Valeurs possibles : [Modèle de données](Modele-de-donnees).

API REST JSON servie par le hub sur le réseau de la maison, sans internet.

## Principes

- Préfixe versionné `/api/v1` ; une rupture de contrat crée `/api/v2`.
- `Authorization: Bearer <jeton>` : jeton d'appareil JWT signé EdDSA par le hub ([ADR-0005](https://github.com/vzwingma/NestorIA/blob/main/docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md)). Sans jeton valide : 401, aucune action, refus journalisé.
- Ressources et champs en français, camelCase (`pieceId`, `delaiMs`), identifiants UUID.
- Une commande de lumière est **synchrone** : la réponse 200 arrive quand l'équipement a confirmé le nouvel état, au plus tard après 2 s. Pour un volet, la réponse 202 arrive quand la box Tydom accepte la commande, au plus tard après 5 s.
- Erreurs au format RFC 9457 (`application/problem+json`) avec un champ `motif` stable.
- Aucune route n'écrit la configuration : les YAML restent la source de vérité.
- Chaque route a sa requête Bruno, son test d'intégration et un parcours Playwright ; la CI échoue sinon.

## Routes

| Méthode | Route | Rôle | Statuts |
|---|---|---|---|
| GET | `/api/v1/pieces` | Pièces, avec la `mesure` de leur capteur climat | 200, 401 |
| GET | `/api/v1/equipements` | Équipements avec état et disponibilité ; filtre `?pieceId=` | 200, 400, 401 |
| GET | `/api/v1/equipements/hors-inventaire` | Équipements vus par une passerelle mais non déclarés | 200, 401 |
| GET | `/api/v1/equipements/{id}` | Un équipement | 200, 401, 404 |
| POST | `/api/v1/equipements/{id}/commandes` | Commander une capacité ; réponse = état confirmé, mouvement d'un volet ou demande au chauffage | 200, 202, 400, 401, 404, 409, 413, 422, 503, 504 |
| GET | `/api/v1/configuration` | Fichiers YAML chargés et empreinte (écran technique) | 200, 401 |
| GET | `/api/v1/journal` | Dernières entrées, plus récente d'abord ; `?limite=` 1 à 500 (50 par défaut) | 200, 400, 401 |
| GET | `/api/v1/openapi.yaml` | Le contrat de cette version | 200, 401 |
| GET | `/api/v1/groupes`, `/api/v1/groupes/{id}` | Groupes, membres et état (commun ou mixte) | 200, 401, 404 |
| POST | `/api/v1/groupes/{id}/commandes` | Commander les équipements finals ; résultat par membre ([mode d'emploi](Exploitation#groupes)) | 200, 202, 207, 400, 401, 404, 413, 422, 503 |

## Équipement renvoyé

```json
{
  "id": "01a28e1d-9f6a-7b74-b2cd-02d7616c5602",
  "alias": "lumiere-salon",
  "nom": "Lumière du salon",
  "pieceId": "01a28e1d-9f65-79de-990e-9a89139f2dbb",
  "type": "lumiere",
  "protocole": "zigbee2mqtt",
  "capacites": ["marche", "niveau"],
  "disponibilite": "disponible",
  "etat": { "marche": false, "niveau": 40 },
  "misAJour": "2026-12-19T10:42:07Z"
}
```

`etat` ne contient que les capacités dont une valeur a été reçue ; `niveau` reste en mémoire quand la lumière est éteinte. `misAJour` est l'heure du dernier message de l'équipement.

## Commander

```http
POST /api/v1/equipements/01a28e1d-9f6a-7b74-b2cd-02d7616c5602/commandes
{ "capacite": "niveau", "valeur": 40 }
```

Réponse 200 : `{ "equipement": { … état confirmé … }, "delaiMs": 4.2 }`. `delaiMs` est le délai entre réception de la commande et accusé de l'équipement (OKR-3, cible ≤ 160 ms).

Accusé : Zigbee2MQTT, le message d'état qui suit `/set` ; deCONZ, l'événement `changed` du WebSocket après le `PUT /lights/<id>/state` (ou la réponse au `PUT` si l'état ne change pas).

Volet (Tydom) : 202 avec `"mouvement": { "cible": 40, "depuis": "…" }` ; `mouvement` reste présent à la lecture jusqu'à l'arrivée, 90 s au plus. Un volet déjà en place répond 200.

Chauffage (Tydom) : 202 avec `"demande": { "capacite": "consigne", "valeur": 19, "depuis": "…" }` ; `etat.consigne` change à la confirmation du thermostat, et `demande` disparaît (5 min au plus). Une consigne déjà en place répond 200.

Valeurs : booléen pour `marche` et `ouvert`, entier 0 à 100 pour `niveau` et `position`, nombre 10 à 30 par pas de 0,5 pour `consigne`.

## Erreurs

| Statut | `motif` | Cas |
|---|---|---|
| 400 | `requete_invalide` | corps illisible ou suivi d'autres données, capacité inconnue, paramètre hors bornes |
| 401 | `non_authentifie` | jeton absent, expiré, `kid` inconnu, algorithme autre qu'EdDSA |
| 404 | `introuvable` | équipement ou route inconnus |
| 405 | `methode_non_prevue` | route existante, méthode non prévue ; l'en-tête `Allow` donne les méthodes admises |
| 409 | `remplacee` | une commande plus récente a remplacé celle-ci |
| 413 | `corps_trop_grand` | corps de plus de 4 096 octets |
| 422 | `capacite_absente` | capacité absente ou en lecture seule |
| 422 | `valeur_invalide` | valeur hors domaine |
| 503 | `injoignable` | équipement hors ligne, broker ou flux deCONZ perdu, box Tydom perdue ou qui refuse la commande |
| 503 | `annulee` | le client a abandonné avant l'accusé |
| 503 | `journal_indisponible` | le journal ne peut pas être écrit ; commande non envoyée |
| 504 | `sans_accuse` | aucune confirmation dans le délai (2 s par défaut, 5 s pour la box Tydom) |

## Journal

Chaque commande et chaque refus d'identité sont journalisés (JSON Lines, INV-6).

| Champ | Valeurs |
|---|---|
| `heure` | ISO 8601 UTC |
| `type` | `commande`, `securite` |
| `auteur` | `{ sujet, role }`, absent pour un refus d'identité |
| `origine` | `canal` : `locale`, `distante`, `ia`, `signal`, `regle` ; plus `appareil` et `adresse` en local |
| `nature` | `humain`, `ia`, `regle` |
| `action` | `commande`, `commande_groupe`, ou `requete_refusee <méthode> <chemin>` |
| `equipementId`, `capacite`, `valeur` | la commande demandée ; pour un membre d'un groupe, celle réellement envoyée |
| `groupeId` | ligne d'un groupe (`action` `commande_groupe`) |
| `commandeId` | le même sur les lignes des membres et du groupe |
| `resultat` | `succes`, `refus`, `echec` |
| `motif` | un motif d'erreur ci-dessus, `coupee_au_mur` ou `membres_en_echec` |
| `delaiMs` | délai jusqu'à l'accusé, pour un succès |

## Tester avec Bruno

La collection [`tests/bruno`](https://github.com/vzwingma/NestorIA/tree/main/tests/bruno) vise l'environnement `local` (pile de tests, maison simulée) ou `pi` (vrai hub). Avec `pi`, les requêtes de `deconz/` et de `groupes/` pilotent les vrais équipements : `bru run deconz --env pi --env-var jeton=<jeton>`. Les requêtes de `equipements/` visent les équipements simulés et ne servent qu'avec `local`.
