# ADR-0032 : Muse a des droits plafonnés, appliqués par le hub

- **Statut :** accepté (02/01/2027)
- **Complète :** [ADR-0030](0030-muse-par-un-mcp-en-lecture-seule.md), [ADR-0021](0021-role-porte-par-le-profil.md)

## Contexte

Muse se connecte avec le compte d'un administrateur et n'est limité que par les outils que sa fonction expose. VinZ & Caro veulent des droits « juste nécessaires », tenus par l'authentification et les droits, avant tout nouvel outil.

## Décision

- La fonction de Muse écrit au hub sur un sujet MQTT réservé, le seul que IAM lui permet.
- Le hub applique à ce sujet au plus le rôle « utilisateur », et une liste de routes : aujourd'hui la lecture de la maison.
- Chaque famille de commandes aura son droit Cognito, vérifié par la passerelle, la fonction et le hub.

## Écartés

- **Un champ « rôle » envoyé par la fonction :** une faille de la fonction suffirait à le changer.
- **Un compte Cognito réservé à Muse :** on ne saurait plus qui demande.

## Conséquences

Le hub change (mise à jour du Pi). Détail : AD-21 à AD-24 de l'arch-epic de l'essai de Muse.
