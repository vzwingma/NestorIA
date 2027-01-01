# ADR-0030 : Muse interroge la maison par un MCP en lecture seule, servi par l'accès distant

- Statut : Accepté (VinZ & Caro)
- Date : 2027-01-01

## Contexte

VinZ & Caro utilisent Muse, l'IA de Meta, dans WhatsApp. Ils veulent l'essayer avant de construire Signal et l'agent Claude ([ADR-0028](0028-agent-ia-dans-le-hub.md), [ADR-0029](0029-signal-cli-sur-le-raspberry-pi.md)). Muse agit par un serveur MCP joignable en HTTPS depuis internet.

Contraintes : aucun port ouvert à la maison ; chaque demande porte une identité ; 4 € par mois au plus.

## Décision

- Le serveur MCP est une fonction AWS à part, derrière sa propre API. Elle joint le hub par le canal IoT Core.
- Chaque adulte connecte Muse avec son compte, par un client Cognito réservé à Muse, déclaré à l'avance.
- Pendant l'essai, un seul outil de lecture : lumières, volets, ouvertures, températures, chauffage et alertes de la maison. La présence, le mode, l'électricité et les états techniques ne sont pas transmis.
- Une variable GitHub crée ou supprime tout l'accès.

Les ADR-0028 et 0029 restent proposés, en repli.

## Alternatives

| Critère | **A. Fonction AWS, compte de chacun** | B. Fonction AWS, clé par personne | C. MCP sur le Raspberry Pi |
|---|---|---|---|
| Port ouvert à la maison | Non | Non | Oui, ou un tunnel |
| Secret à recopier | Aucun | Une clé longue durée | Une clé ou un compte |
| Qui demande | Connu par Cognito | Connu par la clé | À construire |
| Certitude que Muse l'accepte | Bonne, à prouver | Très bonne | Égale à A ou B |
| Code à ajouter | Fonction et client | Fonction, gestion des clés | Hub, certificat public |

## Conséquences

- Positives : hub inchangé ; droits séparés de ceux de l'application ; arrêt complet par une variable.
- Négatives : Meta reçoit l'état des équipements ; Muse peut changer sans prévenir ; l'IA n'est pas choisie par NestorIA.
- NestorIA ne peut pas écrire de lui-même dans la conversation Muse : les alertes restent à Firebase.

## Références

- Conception : [essai de Muse](../../../_bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/arch-epic-essai-muse/arch-epic-essai-muse.md).
