# ADR-0033 : Muse commande les lumières, et les volets après confirmation

- **Statut :** proposé (02/01/2027)
- **Complète :** [ADR-0032](0032-muse-a-des-droits-plafonnes-par-le-hub.md)

## Contexte

L'essai de Muse en lecture fonctionne. VinZ & Caro veulent aussi commander les lumières et les volets, chambre A comprise.

## Décision

- Un droit Cognito par famille (`lumieres`, `volets`), vérifié par la fonction et le hub.
- Les lumières partent tout de suite. Les volets attendent une confirmation de l'auteur dans NestorIA.
- Chaque action est journalisée et annoncée aux deux adultes.

## Écartés

- **Confirmer dans WhatsApp :** NestorIA ne saurait pas si la personne ou Muse a dit « oui ».
- **Volets sans confirmation :** un message piégé pourrait les ouvrir.

## Conséquences

Un écran de confirmation dans l'application, donc un APK pour les volets. Détail : AD-25 à AD-32.
