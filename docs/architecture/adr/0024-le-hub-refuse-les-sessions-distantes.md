# ADR-0024 : Le hub refuse les sessions distantes révoquées

- Statut : Accepté (validé par VinZ & Caro le 2026-12-25)
- Date : 2026-12-25

## Contexte

L'[ADR-0005](0005-jetons-identite-emis-par-le-hub.md) prévoit de révoquer le jeton du hub d'un téléphone. Depuis, l'[ADR-0013](0013-connexion-google-comptes-rattaches.md) et l'[ADR-0015](0015-api-locale-relayee-a-distance.md) ont donné au même téléphone un second accès : une session Google de 30 jours, qui passe par AWS. La passerelle d'AWS accepte un jeton Cognito révoqué jusqu'à son expiration, une heure au plus. Le hub, lui, ne sait pas de quel appareil vient une requête distante.

## Décision

- L'API distante transmet au hub l'identifiant de la session Cognito (`origin_jti`) et l'heure de la connexion. Elle ne garde rien.
- Le hub tient la liste des sessions distantes, liées à un téléphone ou à un navigateur, et la contrôle à chaque requête.
- Révoquer un téléphone coupe son jeton du hub, ses sessions distantes et ses notifications.
- Une personne se suspend dans NestorIA. Le hub refuse alors ses téléphones, ses sessions et toute nouvelle connexion.
- Une révocation demandée quand la maison est hors ligne est refusée, et à refaire.

Cela remplace dans l'ADR-0005 la synchronisation des utilisateurs et des révocations entre le cloud et le hub, et la révocation gardée par AWS jusqu'à la reconnexion.

## Alternatives

| Critère | **A. Le hub refuse la session** | B. Déconnexion par Cognito | C. Liste des révocations dans AWS |
|---|---|---|---|
| Effet sur l'accès distant | Requête suivante | Une heure au plus | Requête suivante |
| Couper un seul appareil | Oui | Non, toute la personne | Oui |
| Droits d'une fonction sur les comptes | Aucun | Déconnecter | Aucun |
| Ressource AWS de plus | Aucune | Aucune | Une table |

## Conséquences

- Positives : effet immédiat ; toute décision d'accès reste sur le hub, comme pour les rôles et les invités ; aucun droit ni coût de plus dans AWS.
- Négatives : la requête d'une session révoquée atteint encore le Pi, qui la refuse ; la liste des sessions est une donnée à sauvegarder.
- Limite : qui détient le compte Google peut ouvrir une nouvelle session. Elle se voit dans la liste ; suspendre la personne l'arrête.

## Références

- Conception : [arch-epic d'E05](../../../_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md), AD-60 à AD-67.
