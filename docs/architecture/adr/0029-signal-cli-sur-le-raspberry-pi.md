# ADR-0029 : signal-cli sur le Raspberry Pi

- Statut : Proposé (à valider par VinZ & Caro)
- Date : 2027-01-01

## Contexte

L'[ADR-0003](0003-signal-bidirectionnel-signal-cli.md) retient signal-cli dans un petit conteneur permanent sur AWS, estimé à 3 ou 4 $ par mois. Les prix relevés le 01/01/2027 à Paris donnent environ 7,80 $ hors taxes : 3,43 $ de machine (`t4g.nano`), 3,65 $ d'adresse IPv4 publique et 0,74 $ de disque. Le plafond est de 4 €, IA comprise.

## Décision

- signal-cli tourne dans un conteneur de la pile du Raspberry Pi, à côté du hub.
- Il n'ouvre que des connexions sortantes et n'est joignable que par le hub.
- La mémoire est mesurée avant d'aller plus loin : au moins 150 Mo doivent rester disponibles. Sinon, le même conteneur passe sur le NAS.

Le reste de l'ADR-0003 est conservé : un seul client, un numéro dédié, jamais le seul canal.

## Alternatives

| Critère | **A. Raspberry Pi** | B. AWS | C. NAS |
|---|---|---|---|
| Coût mensuel | 0 € | Environ 7,80 $ hors taxes | 0 € |
| Liaison avec le hub | Réseau Docker interne | Par IoT Core, à écrire | Réseau de la maison, à protéger |
| Mémoire | À mesurer : 545 Mo disponibles au minimum le 23/12/2026 | Sans effet | 1 Go, partagé avec Domoticz |
| Maison sans courant ni internet | Muet, comme le hub | Répond, sans pouvoir agir | Muet |

## Conséquences

- Positives : aucun coût, aucun secret Signal dans AWS.
- Négatives : Zigbee2MQTT et signal-cli partageront la mémoire du Raspberry Pi après la bascule.
- L'image officielle n'est publiée que pour une architecture ; l'image ARM64 vient du projet d'empaquetage GitLab. Elle est épinglée par empreinte.
- Une version de plus de 3 mois peut cesser de marcher : Dependabot la suit chaque semaine.

## Références

- Conception : [arch-epic d'E09](../../../_bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/arch-epic-assistant-ia/arch-epic-assistant-ia.md).
- [signal-cli](https://github.com/AsamK/signal-cli), [images ARM64](https://packaging.gitlab.io/signal-cli/installation/docker/), lus le 01/01/2027.
