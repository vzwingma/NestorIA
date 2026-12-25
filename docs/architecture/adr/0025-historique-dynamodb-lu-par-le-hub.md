# ADR-0025 : Historique des mesures gardé dans DynamoDB, lu par le hub

- Statut : Proposé
- Date : 2026-12-25

## Contexte

L'historique des mesures doit survivre aux coupures d'internet et se lire par période, à la maison comme dehors. L'[ADR-0004](0004-hub-local-et-plan-de-controle-aws.md) le plaçait dans S3. Depuis, le hub sert une seule API en local et à distance ([ADR-0015](0015-api-locale-relayee-a-distance.md)) et décide seul des rôles ([ADR-0021](0021-role-porte-par-le-profil.md)).

Contraintes : quelques centimes par mois ; peu d'écritures sur la carte SD du Pi ; aucun port ouvert.

## Décision

- Les mesures vont dans une table DynamoDB, une ligne par point, effacée automatiquement après 5 ans.
- Le hub les envoie par sa liaison existante et garde chaque point jusqu'à ce qu'AWS confirme l'écriture.
- L'application lit l'historique par le hub, qui vérifie le rôle et demande la courbe à AWS.
- AWS ne reçoit que des identifiants d'équipement : ni nom, ni présence, ni auteur.

Cela remplace le stockage S3 de l'historique dans l'ADR-0004. Le reste ne change pas.

## Alternatives

| Critère | **A. DynamoDB** | B. Fichiers S3 | C. Timestream | D. Base sur le Pi |
|---|---|---|---|---|
| Lire un an | Une requête par série | 365 fichiers | Une requête | Une requête |
| Renvoi sans doublon | Oui, par la clé | À programmer | Selon la version | Sans objet |
| Coût fixe | Aucun | Aucun | Serveur permanent (InfluxDB) | Aucun |
| Usure de la carte SD | Faible | Faible | Faible | Forte |
| Internet coupé | Illisible | Illisible | Illisible | Lisible |

## Conséquences

- Positives : une seule voie de lecture pour l'application ; aucun rôle à recopier dans AWS ; environ 0,20 $ par mois.
- Négatives : première donnée de la maison conservée dans AWS, et les ouvertures disent quand la maison est occupée ; pas d'historique sans internet, ni de l'extérieur quand la maison est hors ligne.
- AWS se livre avant le hub, qui n'a pas aujourd'hui le droit de publier l'historique.

## Références

- Conception : [arch-epic d'E05](../../../_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md), AD-70 à AD-78.
