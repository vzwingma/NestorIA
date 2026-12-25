# ADR-0021 : Le rôle d'une personne est porté par son profil, dans la configuration du hub

- Statut : Accepté (validé par VinZ & Caro le 2026-12-25)
- Date : 2026-12-25

## Contexte

La maison a besoin de trois niveaux de droits : administrateur, utilisateur et invité. L'[ADR-0005](0005-jetons-identite-emis-par-le-hub.md) place le rôle dans le jeton de chaque téléphone et prévoit que le cloud transmette au hub le rôle des utilisateurs. En pratique, tous les jetons installés sont `admin`, et l'API distante transmet toujours `admin`.

Contraintes : mêmes droits à la maison et à distance ; fonctionnement sans internet (INV-1) ; aucun accès à recréer.

## Décision

- `config/profils.yaml` donne le rôle de chaque personne, retrouvée par son `sujet`, le même en local et à distance.
- Le hub applique le rôle le plus bas entre celui du jeton et celui du profil. Sans profil, la personne est invitée.
- Le hub vérifie le rôle minimal de chaque route, quelle que soit l'origine de la requête.
- AWS décide seulement qui peut entrer (groupe Cognito), jamais ce que la personne peut faire.

Le reste de l'ADR-0005 ne change pas.

## Alternatives

| Critère | **A. Profil dans la configuration** | B. Rôle dans le jeton seul | C. Groupes Cognito |
|---|---|---|---|
| Même droit à la maison et dehors | Oui | Non | Non, inconnu du hub sans internet |
| Changer un rôle | Une PR, environ 10 minutes | Recréer l'accès du téléphone | Console AWS |
| Trace | Git | Aucune | Journal d'AWS |
| Changement dans AWS | Aucun | Oui | Oui |

## Conséquences

- Positives : une seule source des droits, relue et versionnée ; les accès installés restent valables.
- Négatives : changer un rôle demande une nouvelle image du hub ; le dépôt public montre quel sujet, opaque, est administrateur.
- Le groupe Cognito `administrateurs` garde son nom mais signifie « compte admis à distance ». Le renommer demanderait de recréer le groupe.
- Qui contrôlerait le compte AWS pourrait toujours se faire passer pour l'administrateur (E05 AD-20). Les routes fermées à distance le restent.

## Références

- Conception : [arch-epic d'E06](../../../_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md), AD-61 à AD-66.
