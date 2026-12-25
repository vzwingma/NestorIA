# ADR-0025 : Historique des mesures dans MongoDB Atlas, écrit et lu par le hub

- Statut : Proposé (choix de MongoDB Atlas par VinZ & Caro le 2026-12-25)
- Date : 2026-12-25

## Contexte

L'historique des mesures doit survivre aux coupures d'internet, se lire par période et nourrir plus tard les suggestions de l'IA. L'[ADR-0004](0004-hub-local-et-plan-de-controle-aws.md) le plaçait dans S3. VinZ & Caro ont déjà un compte MongoDB Atlas et le choisissent. Depuis l'ADR-0004, le hub sert une seule API en local et à distance ([ADR-0015](0015-api-locale-relayee-a-distance.md)) et décide seul des rôles ([ADR-0021](0021-role-porte-par-le-profil.md)).

Contraintes : aucun coût fixe ; peu d'écritures sur la carte SD du Pi ; aucun port ouvert.

## Décision

- Les mesures vont dans un cluster gratuit MongoDB Atlas, dans un projet Atlas réservé à NestorIA. Elles s'effacent après 5 ans.
- Le hub écrit et lit lui-même dans Atlas, par une connexion sortante chiffrée. AWS n'est pas sur ce chemin.
- Le hub garde chaque point jusqu'à ce qu'Atlas confirme l'écriture.
- L'application lit l'historique par l'API du hub.
- Atlas ne reçoit que des identifiants d'équipement : ni nom, ni présence, ni auteur.

Cela remplace le stockage S3 de l'historique dans l'ADR-0004. Le reste ne change pas.

## Alternatives

Qui parle à Atlas :

| Critère | **A. Le hub** | B. Une fonction AWS |
|---|---|---|
| Pièces à ajouter | Un paquet du hub | Fonction, règle IoT et droits AWS, plus un paquet du hub |
| Adresses admises par Atlas | Celle de la maison | Toutes : une fonction Lambda n'a pas d'adresse fixe, et le cluster gratuit n'a pas de lien privé |
| Rôles | Ceux du hub | À recopier dans AWS |
| AWS en panne | L'historique continue de s'écrire | Rien ne s'écrit |
| Maison hors ligne | Illisible | Lisible |
| Mot de passe de la base | Portainer | AWS |

Où garder les mesures :

| Critère | **MongoDB Atlas gratuit** | DynamoDB | Base sur le Pi |
|---|---|---|---|
| Coût par mois | 0 $ | environ 0,20 $ | 0 $ |
| Place | 0,5 Go | 25 Go gratuits | Carte SD |
| Déjà connu de VinZ & Caro | Oui | Non | Non |
| Usure de la carte SD | Faible | Faible | Forte |

## Conséquences

- Positives : gratuit ; rien à changer dans AWS ; données séparées des autres projets du compte Atlas.
- Négatives : un fournisseur de plus, et un mot de passe de plus dans Portainer ; aucune sauvegarde garantie sur l'offre gratuite ; pas d'historique sans internet, ni de l'extérieur quand la maison est hors ligne.
- Première donnée de la maison conservée hors de chez soi : les ouvertures et les lumières disent quand elle est occupée.
- Une adresse internet de la maison qui change bloque l'écriture jusqu'à la mise à jour de la liste d'Atlas.

## Références

- Conception : [arch-epic d'E05](../../../_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md), AD-70 à AD-78.
