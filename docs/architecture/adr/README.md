# Architecture Decision Records

Chaque décision structurante de NestorIA est consignée ici (format : contexte, décision, alternatives, conséquences). Un ADR accepté ne se modifie pas : une nouvelle décision le remplace par un nouvel ADR.

| N° | Décision | Statut | Date |
|---|---|---|---|
| [0001](0001-langage-go.md) | Go pour le hub et les services cloud | Accepté | 2026-12-18 |
| [0002](0002-zigbee2mqtt-bascule-unique.md) | Zigbee2MQTT, bascule en une fois sur la ConBee III | Suspendu par [0031](0031-deconz-conserve-bascule-suspendue.md) | 2026-12-18 |
| [0003](0003-signal-bidirectionnel-signal-cli.md) | Signal bidirectionnel via signal-cli sur AWS | Accepté | 2026-12-18 |
| [0004](0004-hub-local-et-plan-de-controle-aws.md) | Hub local + AWS comme plan de contrôle | Accepté | 2026-12-18 |
| [0005](0005-jetons-identite-emis-par-le-hub.md) | Jetons d'identité émis et vérifiés par le hub | Accepté | 2026-12-19 |
| [0006](0006-deconz-transitoire.md) | Pilotage transitoire des équipements Zigbee par l'API REST de deCONZ | Accepté | 2026-12-19 |
| [0007](0007-tydom-natif-tls-ancien.md) | Connexion native à la box Tydom, chiffrement ancien isolé dans un relais | Accepté | 2026-12-22 |
| [0009](0009-canal-distant-iot-core.md) | Commandes à distance par message direct AWS IoT Core | Accepté | 2026-12-22 |
| [0011](0011-scenarios-declares-dans-la-configuration.md) | Scénarios déclarés dans la configuration, repris à Domoticz story par story | Accepté | 2026-12-23 |
| [0013](0013-connexion-google-comptes-rattaches.md) | Connexion Google par Cognito, comptes rattachés à l'avance | Accepté | 2026-12-23 |
| [0014](0014-application-expo-react-native.md) | Application Android et web avec Expo et React Native | Accepté | 2026-12-23 |
| [0015](0015-api-locale-relayee-a-distance.md) | L'API locale du hub, relayée à distance | Accepté | 2026-12-24 |
| [0021](0021-role-porte-par-le-profil.md) | Rôle de chaque personne porté par son profil, dans la configuration du hub | Accepté | 2026-12-25 |
| [0022](0022-pass-invite-verifie-par-le-cloud-et-le-hub.md) | Pass invité signé par le hub, filtré par le cloud, décidé par le hub | Accepté | 2026-12-25 |
| [0023](0023-appairage-par-code-et-comptes-associes-sur-le-hub.md) | Appairage par un code du hub, comptes Google associés sur le hub | Accepté | 2026-12-25 |
| [0024](0024-le-hub-refuse-les-sessions-distantes.md) | Le hub refuse les sessions distantes révoquées | Accepté | 2026-12-25 |
| [0025](0025-historique-mongodb-atlas-tenu-par-le-hub.md) | Historique des mesures dans MongoDB Atlas, écrit et lu par le hub | Accepté | 2026-12-25 |
| [0026](0026-releve-linky-par-le-hub.md) | Relevé Linky fait par le hub, par Conso API | Accepté | 2026-12-31 |
| [0027](0027-presence-par-les-telephones-appaires.md) | Présence par les téléphones appairés | Accepté | 2026-12-28 |
| [0028](0028-agent-ia-dans-le-hub.md) | Agent IA dans le hub, par l'API Claude | Proposé, en repli | 2027-01-01 |
| [0029](0029-signal-cli-sur-le-raspberry-pi.md) | signal-cli sur le Raspberry Pi (remplace l'hébergement de l'ADR-0003) | Proposé, en repli | 2027-01-01 |
| [0030](0030-muse-par-un-mcp-en-lecture-seule.md) | Muse interroge la maison par un MCP en lecture seule, servi par l'accès distant | Accepté | 2027-01-01 |
| [0031](0031-deconz-conserve-bascule-suspendue.md) | deCONZ conservé, bascule Zigbee2MQTT suspendue | Accepté | 2027-01-01 |
| [0032](0032-muse-a-des-droits-plafonnes-par-le-hub.md) | Muse a des droits plafonnés, appliqués par le hub | Accepté | 2027-01-02 |
| [0033](0033-muse-commande-lumieres-et-volets.md) | Muse commande les lumières, et les volets après confirmation | Proposé | 2027-01-02 |

Référence : [architecture cible](../architecture.md).
