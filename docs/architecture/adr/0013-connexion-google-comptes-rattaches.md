# ADR-0013 : Connexion Google par Cognito, comptes rattachés à l'avance

- Statut : Accepté (validé par VinZ & Caro le 2026-12-23)
- Date : 2026-12-23

## Contexte

VinZ & Caro veulent se connecter à NestorIA avec leur compte Google. L'[ADR-0005](0005-jetons-identite-emis-par-le-hub.md) fait de Cognito l'autorité des personnes, et du `sub` Cognito l'auteur inscrit au journal. Ce choix engage l'application (E06), l'appairage des téléphones et la révocation (E05).

Contraintes : deux administrateurs ; aucun autre compte Google admis ; une seule identité par personne dans le journal ; aucun coût fixe.

## Décision

- Google est un fournisseur d'identité de l'annuaire Cognito. Tout NestorIA ne connaît que les jetons Cognito.
- Chaque compte Google est rattaché à la main, par son identifiant Google, à un compte Cognito existant.
- Google est la seule façon de se connecter à distance, sans mot de passe de secours. L'accès local n'en dépend pas.
- Une fonction appelée par Cognito refuse la création de tout autre profil.

## Alternatives

| Critère | **A. Cognito, comptes rattachés** | B. Cognito, profils créés à la connexion | C. Jetons Google vérifiés par l'API |
|---|---|---|---|
| Une identité par personne | Oui | Non : un second `sub` avec Google | Oui, mais différente du compte actuel |
| Inconnu refusé | Avant tout profil et tout jeton | Au contrôle du groupe seulement | Liste à tenir dans l'API |
| Changer de moyen de connexion sans changer d'auteur | Oui | Non | Non |
| Autorisation `nestor-ia/commander` | Conservée | Conservée | Perdue |
| Code à écrire | Une petite fonction | Aucun | Vérification et renouvellement des jetons |

## Conséquences

- Positives : l'API distante et le hub ne changent pas ; changer de fournisseur ne change pas l'auteur du journal ; aucun coût de plus.
- Négatives : ajouter une personne demande un essai refusé puis une commande ; la double authentification dépend du compte Google ; une panne de Google coupe l'accès à distance.
- L'annuaire Cognito devient une donnée à protéger : le perdre change les auteurs du journal.

## Références

- [Rattacher un compte externe](https://docs.aws.amazon.com/cognito/latest/developerguide/cognito-user-pools-identity-federation-consolidate-users.html), [Google dans Cognito](https://docs.aws.amazon.com/cognito/latest/developerguide/cognito-user-pools-social-idp-google.html), lus le 23/12/2026.
- Conception : [arch-epic d'E05](../../../_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md), AD-12 à AD-18.
