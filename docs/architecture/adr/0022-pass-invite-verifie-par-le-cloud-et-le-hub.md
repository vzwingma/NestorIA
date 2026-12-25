# ADR-0022 : Pass invité signé par le hub, filtré par le cloud, décidé par le hub

- Statut : Proposé
- Date : 2026-12-25

## Contexte

Un invité entre par un QR code et une page web, sans compte ni application. L'[ADR-0005](0005-jetons-identite-emis-par-le-hub.md) prévoit un pass signé par le hub et vérifié par le cloud, avec une copie de la liste des pass dans le cloud. Depuis, l'[ADR-0015](0015-api-locale-relayee-a-distance.md) relaie l'API locale à distance, et l'[ADR-0021](0021-role-porte-par-le-profil.md) laisse au hub toute décision sur les droits.

## Décision

- Le hub signe un code d'entrée, à usage unique et de 5 minutes, puis un pass qui porte la date de fin.
- L'API distante vérifie la signature et la date avec la clé publique du hub, qu'elle lui demande et garde une heure. Elle ne garde aucune liste d'invités.
- Le hub refait le contrôle à chaque requête et cherche l'invité dans sa liste. Lui seul applique le rôle, la fin et le retrait.
- Un invité régulier peut enregistrer un compte Google. Google prouve qui il est ; le hub rend un pass. L'invité n'a pas de compte Cognito.

Cela remplace dans l'ADR-0005 la copie des pass au cloud et la portée par équipement. Le reste ne change pas.

## Alternatives

| Critère | **A. Cloud filtre, hub décide** | B. Copie de la liste dans le cloud | C. Hub seul, sans contrôle au cloud | D. Compte Cognito par invité |
|---|---|---|---|---|
| Retrait immédiat | Oui | Après synchronisation | Oui | Après la fin du jeton, une heure |
| Une fausse requête atteint le Pi | Non | Non | Oui | Non |
| Données d'invités dans AWS | Aucune gardée | La liste | Aucune gardée | Un compte par invité |
| À construire dans AWS | Faible | Fort | Aucun | Fort |

## Conséquences

- Positives : retrait immédiat ; aucune base de données dans AWS ; comptes de la famille et portier inchangés.
- Négatives : hub hors ligne, aucun invité n'entre, mais il n'y aurait rien à commander ; le pass passe par AWS, qui ne le garde pas.
- Perte du hub ou changement de sa clé : les invités doivent rescanner un code.

## Références

- Conception : [arch-epic d'E07](../../../_bmad-output/initiative-nestor-ia/tickets/epic-pass-invite/arch-epic-pass-invite/arch-epic-pass-invite.md).
