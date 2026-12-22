# ADR-0009 : Commandes distantes par message direct IoT Core

- Statut : **Proposé** (à valider par VinZ & Caro avec la conception de la story 5.1)
- Date : 2026-12-22

## Contexte

L'[ADR-0004](0004-hub-local-et-plan-de-controle-aws.md) choisit AWS IoT Core et une connexion sortante du hub, sans dire comment une commande part ni comment sa réponse revient. Ce choix engage l'application (E06), le pass invité (E07), l'agent IA (E09) et Signal (E11), qui passeront tous par ce canal.

Contraintes : aucune commande exécutée en retard, réponse avec l'état confirmé, moins de 1 s au 95e centile, quelques centimes par mois.

## Décision

- L'API distante envoie chaque commande par un **message direct** IoT Core (`SendDirectMessage`), au plus une fois. Hub absent : refus immédiat, rien n'est gardé.
- Le hub publie sa réponse sur un sujet propre à la commande. L'API distante s'y abonne avant l'envoi et répond dans la même requête.
- Chaque commande porte une échéance courte. Le hub refuse une commande périmée.

## Alternatives

| Critère | **A. Message direct + réponse MQTT** | B. IoT Commands | C. Device Shadow | D. Publication sur un sujet |
|---|---|---|---|---|
| Hub absent | Refus immédiat | Connu à l'expiration du délai | Commande gardée jusqu'au retour | Non signalé |
| Exécution en retard | Impossible | Évitable par réglage | Oui | Évitable sans session persistante |
| Réponse | Même requête | Relecture en boucle | État à comparer | Même requête |
| Suivi par AWS | Non | Oui | Partiel | Non |
| Prix par million, à Paris | 2,16 $ | 6,50 $ plus les messages | 1,50 $ par opération plus les messages | 1,20 $ |

- **B** : repli naturel si l'attente de la réponse dans la fonction s'avère lente ou fragile.
- **C** : fait pour un réglage qui doit finir par s'appliquer, pas pour une lumière.
- **D** : presque identique à A, sans savoir que le hub est absent.

## Conséquences

- Positives : ni base de données ni file ; un hub absent se voit aussitôt, ou en 45 s après une coupure brutale ; le même canal servira aux epics suivants.
- Négatives : l'API distante ouvre une connexion à chaque commande, avec un délai à mesurer ; si la réponse se perd, l'état de la lumière est inconnu et l'API le dit.
- Le message direct date de mai 2026 : fonction récente, à vérifier au premier déploiement.

## Références

- [Message direct](https://docs.aws.amazon.com/iot/latest/developerguide/direct-messaging.html), [comparaison des mécanismes par AWS](https://aws.amazon.com/blogs/iot/mechanisms-for-iot-commands-control-and-configuration/), lus le 22/12/2026.
- Conception : [arch-epic d'E05](../../../_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md), AD-1 à AD-3.
