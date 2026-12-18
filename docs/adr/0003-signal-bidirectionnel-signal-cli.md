# ADR-0003 : Signal bidirectionnel via signal-cli sur AWS

- Statut : Accepté
- Date : 2026-12-18

## Contexte

Les notifications partent aujourd'hui par CallMeBot, qui ne sait qu'envoyer. La messagerie préférée de la famille est Signal. On veut, en plus des notifications, converser avec l'IA et envoyer des commandes depuis la messagerie. Signal n'a pas d'API officielle de bot.

## Décision

Un **seul client Signal bidirectionnel**, basé sur [signal-cli](https://github.com/AsamK/signal-cli), avec un **numéro dédié** au « compte maison », dans un petit conteneur permanent sur AWS (plus petite instance ARM). Il porte les notifications sortantes, la conversation avec l'agent IA et les commandes entrantes, réservées aux deux administrateurs.

## Alternatives

- **CallMeBot** (actuel) : envoi seul, écarté.
- **WhatsApp** : API Business payante et plus contraignante ; Signal est préféré.

## Conséquences

- signal-cli est non officiel : une évolution de Signal peut casser l'intégration. La messagerie reste un canal de confort, jamais le seul moyen de piloter ou d'alerter (l'application et ses notifications push restent la voie principale).
- Coût : poste AWS principal, ~3 à 4 $/mois (estimé).
- Les commandes reçues passent par l'agent IA et les outils du hub, avec les mêmes garde-fous (confirmation des actions sensibles, journalisation).
- Question ouverte : numéro de téléphone dédié, à fournir.
