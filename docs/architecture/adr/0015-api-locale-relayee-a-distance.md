# ADR-0015 : L'API locale du hub, relayée à distance

- Statut : Accepté (validé par VinZ & Caro le 2026-12-24)
- Date : 2026-12-24

## Contexte

L'[ADR-0009](0009-canal-distant-iot-core.md) a posé un canal entre AWS et le hub, limité aux commandes de lumières. L'application doit maintenant montrer et commander toute la maison de l'extérieur, sur téléphone et sur le web. D'autres écrans suivront : chauffage, scénarios.

Contraintes : aucun port ouvert ; aucune donnée de la maison gardée par AWS sans besoin ; le Pi n'est pas toujours accessible, donc le moins possible de mises à jour du hub ; moins de 0,50 $ par mois pour l'accès distant.

## Décision

- Un message distant porte une requête de l'API locale (méthode, chemin, corps). Le hub la traite avec ses propres routes et renvoie le même statut et le même corps.
- Le hub tient la liste des routes ouvertes à distance. Une route est fermée par défaut.
- L'identité reste celle de Cognito, transmise par l'API distante ; aucun jeton du hub ne passe par AWS ([ADR-0005](0005-jetons-identite-emis-par-le-hub.md)).

## Alternatives

| Critère | **A. Relayer l'API locale** | B. Un message par usage | C. Copie de l'état dans AWS |
|---|---|---|---|
| Un seul contrat pour l'application | Oui | Non | Non |
| Nouvel écran | Route déjà ouverte, ou une ligne dans le hub | Hub et AWS à modifier | Hub et AWS à modifier |
| Données gardées par AWS | Aucune | Aucune | État de la maison |
| Hub injoignable | Refus immédiat | Refus immédiat | Dernière copie |

## Conséquences

- Positives : l'application utilise les mêmes types et les mêmes routes partout ; l'API distante ne change plus à chaque écran.
- Négatives : une intrusion côté AWS atteint tout ce que la liste ouvre, volets compris, et plus seulement les lumières ; une évolution de l'API locale vaut aussi à distance.
- Chaque lecture traverse AWS et la maison : le rythme de lecture de l'application fait le coût.

## Références

- Conception : [arch-epic d'E05](../../../_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md), AD-19 à AD-24.
