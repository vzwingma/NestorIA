# ADR-0033 : Muse commande les lumières, et les volets avec un code

- **Statut :** accepté (VinZ & Caro, 02/01/2027)
- **Complète :** [ADR-0032](0032-muse-a-des-droits-plafonnes-par-le-hub.md)

## Contexte

L'essai de Muse en lecture fonctionne. VinZ & Caro veulent aussi commander les lumières et les volets, chambre A comprise, sans passer d'une application à l'autre.

## Décision

- Un droit Cognito par famille (`lumieres`, `volets`), vérifié par la fonction et le hub.
- Les lumières partent tout de suite.
- Pour les volets, le hub envoie un code sur le téléphone de la personne. Elle le tape dans Muse, et le hub exécute la demande figée.
- Chaque action est journalisée et annoncée aux deux adultes.

## Écartés

- **Un simple « oui » dans Muse, ou un code donné par Muse :** Muse pourrait répondre seul, NestorIA ne verrait pas la différence.
- **Un écran de confirmation dans l'application :** sûr, mais il oblige à changer d'application et demande un APK.
- **Volets sans confirmation :** un message piégé pourrait les ouvrir.

## Conséquences

Aucun APK. Sans notification reçue, Muse ne peut pas bouger les volets. Détail : AD-25 à AD-32.
