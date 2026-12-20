# API locale du hub

API REST JSON servie par le hub sur le réseau de la maison, sans internet. Contrat de référence : [`composants/hub/internal/api/openapi.yaml`](../../composants/hub/internal/api/openapi.yaml), publié par le hub (`GET /api/v1/openapi.yaml`) et vérifié par la CI. Modèle et valeurs possibles : [modele-donnees.md](modele-donnees.md). Description validée par VinZ & Caro le 19/12/2026.

## Principes

- Préfixe versionné `/api/v1` ; une rupture de contrat crée `/api/v2`, jamais une modification silencieuse.
- Chaque requête porte `Authorization: Bearer <jeton>` : jeton d'appareil JWT signé EdDSA par le hub ([ADR-0005](../architecture/adr/0005-jetons-identite-emis-par-le-hub.md)). Sans jeton valide : 401, aucune action, refus journalisé.
- Ressources et champs en français, en camelCase (`pieceId`, `delaiMs`), identifiants UUID.
- Une commande est synchrone : la réponse arrive quand l'équipement a confirmé le nouvel état, au plus tard après 2 s.
- Erreurs au format RFC 9457 (`application/problem+json`) avec un champ `motif` stable.
- Chaque route a sa requête Bruno ([`tests/bruno`](../../tests/bruno)), son test d'intégration et un parcours Playwright ([`tests/playwright`](../../tests/playwright)) ; la CI échoue sinon.
- Aucune route n'écrit la configuration : les YAML restent la source de vérité.

## Routes

| Méthode | Route | Rôle | Réponses | Story |
|---|---|---|---|---|
| GET | `/api/v1/pieces` | Liste des pièces | 200, 401 | 1.1 |
| GET | `/api/v1/equipements` | Équipements avec état et disponibilité ; filtre `?pieceId=` | 200, 400, 401 | 1.1 |
| GET | `/api/v1/equipements/{id}` | Un équipement | 200, 401, 404 | 1.1 |
| POST | `/api/v1/equipements/{id}/commandes` | Commander une capacité ; réponse = état confirmé | 200, 400, 401, 404, 409, 422, 503, 504 | 1.1 |
| GET | `/api/v1/configuration` | Fichiers YAML chargés et leur empreinte, pour l'écran technique | 200, 401 | 1.1 |
| GET | `/api/v1/journal` | Dernières entrées, la plus récente d'abord ; `?limite=` 1 à 500, 50 par défaut | 200, 400, 401 | 1.1 |
| GET | `/api/v1/openapi.yaml` | Le contrat de cette version | 200, 401 | 1.1 |
| GET | `/api/v1/groupes` | Groupes, membres et état (commun ou mixte) | 200, 401 | 1.2 |
| GET | `/api/v1/groupes/{id}` | Un groupe | 200, 401, 404 | 1.2 |
| POST | `/api/v1/groupes/{id}/commandes` | Commander les équipements finals ; résultat par membre | 200, 207, 400, 401, 404, 422 | 1.2 |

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

Réponse 200 : `{ "equipement": { … état confirmé … }, "delaiMs": 4.2 }`. `delaiMs` est le délai entre la réception de la commande et l'accusé de l'équipement (OKR-3, cible ≤ 160 ms).

Valeurs : booléen pour `marche` et `ouvert`, entier 0 à 100 pour `niveau` et `position`, nombre 5 à 30 par pas de 0,5 pour `consigne`. Règle de la mémoire : [modele-donnees.md](modele-donnees.md#état-binaire-et-niveau-mémorisé).

## Erreurs

| Statut | `motif` | Cas |
|---|---|---|
| 400 | `requete_invalide` | corps illisible, capacité inconnue, paramètre hors bornes |
| 401 | `non_authentifie` | jeton absent, expiré, `kid` inconnu, algorithme autre qu'EdDSA |
| 404 | `introuvable` | équipement ou route inconnus |
| 409 | `remplacee` | une commande plus récente sur le même équipement a remplacé celle-ci |
| 422 | `capacite_absente` | l'équipement n'a pas cette capacité, ou elle est en lecture seule |
| 422 | `valeur_invalide` | valeur hors de ses valeurs possibles |
| 503 | `injoignable` | équipement hors ligne ou broker MQTT perdu |
| 503 | `annulee` | le client a abandonné la requête avant l'accusé |
| 504 | `sans_accuse` | aucune confirmation de l'équipement en 2 s |

## Configuration (écran technique)

`GET /api/v1/configuration` → `{ "empreinte": "<sha256>", "fichiers": [{ "nom": "pieces.yaml", "contenu": "…" }, { "nom": "equipements.yaml", "contenu": "…" }] }`, en lecture seule.

## Entrée du journal

| Champ | Valeurs possibles |
|---|---|
| `heure` | date ISO 8601 UTC |
| `type` | `commande`, `securite` |
| `auteur` | `{ sujet, role }`, absent pour un refus d'identité |
| `origine` | `canal` : `locale`, `distante`, `ia`, `signal`, `regle` ; plus `appareil` et `adresse` en local |
| `nature` | `humain`, `ia`, `regle` |
| `action` | `commande`, ou `requete_refusee <méthode> <chemin>` |
| `equipementId`, `capacite`, `valeur` | la commande demandée |
| `resultat` | `succes`, `refus`, `echec` |
| `motif` | un motif d'erreur ci-dessus |
| `delaiMs` | délai jusqu'à l'accusé, pour un succès |
