# ADR-0028 : L'agent IA tourne dans le hub

- Statut : Proposé (à valider par VinZ & Caro)
- Date : 2027-01-01

## Contexte

L'architecture cible plaçait l'agent IA dans AWS, avec les outils du hub offerts par un serveur MCP. Depuis, le hub appelle lui-même Firebase, MongoDB Atlas et Conso API. Il porte déjà le chemin unique des commandes, le journal et les droits de chacun.

Contraintes : 4 € par mois au plus ; aucun port ouvert ; aucune action sensible sans confirmation ; la maison marche sans internet.

## Décision

- Un paquet du hub appelle l'API Claude en HTTPS sortant et tient la conversation.
- Les outils donnés à l'IA sont des fonctions internes du hub, sans serveur MCP.
- Le hub décide seul de ce qui demande une confirmation. L'IA ne peut ni l'accorder ni la contourner.
- Le hub compte la dépense et coupe l'assistant au plafond du mois.

Cela remplace, dans l'[ADR-0004](0004-hub-local-et-plan-de-controle-aws.md) et l'architecture, l'agent IA placé dans AWS.

## Alternatives

| Critère | **A. Dans le hub** | B. Une fonction AWS | C. Agent hébergé par Anthropic |
|---|---|---|---|
| Pièces à ajouter | Un paquet du hub | Fonction, secret, état des conversations, droits | Agent et sessions à tenir, service en bêta |
| Accès aux équipements | Direct | Par le canal distant | Par le canal distant |
| Confirmation | Tenue par le hub | À partager entre AWS et le hub | À partager entre Anthropic et le hub |
| Coût hors IA | 0 € | Centimes | Durée des sessions facturée |
| Charge du Raspberry Pi | Quelques requêtes HTTPS | Aucune | Aucune |

## Conséquences

- Positives : une action de l'IA suit le même chemin et le même journal qu'un appui dans l'application ; rien de neuf dans AWS.
- Négatives : une clé de plus dans Portainer ; changer la consigne de l'IA demande une nouvelle image du hub.
- Sans internet, l'assistant se tait ; le reste ne change pas.

## Références

- Conception : [arch-epic d'E09](../../../_bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/arch-epic-assistant-ia/arch-epic-assistant-ia.md).
