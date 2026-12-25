# ADR-0023 : Appairage par un code du hub, comptes Google associés sur le hub

- Statut : Accepté (validé par VinZ & Caro le 2026-12-25)
- Date : 2026-12-25

## Contexte

L'[ADR-0005](0005-jetons-identite-emis-par-le-hub.md) prévoit deux façons d'appairer un téléphone : présenter un jeton Cognito au hub, ou échanger un code. L'[ADR-0013](0013-connexion-google-comptes-rattaches.md) rattache chaque compte Google à la main. Depuis, l'[ADR-0015](0015-api-locale-relayee-a-distance.md) relaie l'API du hub à distance, l'[ADR-0021](0021-role-porte-par-le-profil.md) donne le rôle par le profil, et l'[ADR-0022](0022-pass-invite-verifie-par-le-cloud-et-le-hub.md) a construit un code signé pour les invités.

VinZ & Caro veulent un appairage par QR code, puis un compte Google associé depuis le téléphone.

## Décision

- Un téléphone n'entre que par un code signé par le hub, de 5 minutes et à usage unique. Le code peut se demander à distance ; il ne s'échange que sur le Wi-Fi, en HTTPS.
- Le hub ne vérifie aucun jeton Cognito. Un téléphone connecté avec Google demande son code par AWS.
- Chaque jeton de téléphone est inscrit sur le hub. L'ancienne génération reste admise jusqu'au premier usage de la nouvelle.
- Un ticket signé par le hub relie un compte Google à une personne. Le hub garde ce lien et traduit le compte en `sujet` du profil.
- La clé de l'autorité HTTPS entre dans la sauvegarde chiffrée.

Cela remplace, dans l'ADR-0005, la voie (a), la règle de rejeu immédiat et l'absence de sauvegarde pour la clé de l'autorité ; dans l'ADR-0013, le rattachement à la main des nouveaux comptes. Le reste ne change pas.

## Alternatives

| Critère | **A. Code et liens tenus par le hub** | B. Jetons Cognito vérifiés par le hub | C. Rattachement par une fonction AWS |
|---|---|---|---|
| Une seule façon d'entrer | Oui | Non | Sans effet |
| Réglage de Cognito dans le hub | Aucun | Adresse, client, clés à jour | Aucun |
| Une fonction AWS peut créer seule un administrateur | Non | Sans effet | Oui |
| Même auteur à la maison et dehors | Oui, sans toucher à la configuration | Une PR par nouveau compte | Une PR par nouveau compte |

## Conséquences

- Positives : aucun jeton de téléphone hors de la maison ; aucune commande AWS pour ajouter une personne ; un seul mécanisme de code pour la famille et les invités.
- Négatives : un téléphone en 4G ne peut plus s'appairer seul si la maison n'a pas internet ; le portier dépend du hub pendant une association.
- `comptes.json` devient une donnée à protéger : le perdre coupe l'accès distant des comptes associés, jusqu'à une nouvelle association.

## Références

- Conception : [arch-epic d'E05](../../../_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md), AD-50 à AD-57.
