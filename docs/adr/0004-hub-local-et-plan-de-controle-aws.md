# ADR-0004 : Hub local + AWS comme plan de contrôle

- Statut : Accepté
- Date : 2026-12-18

## Contexte

L'installation actuelle (Domoticz, deCONZ, Tydom Bridge, plugin Linky, Freebox) compte 5 briques sur 3 machines, avec un port ouvert sur la Freebox pour l'accès externe. Exigences : la maison doit rester pilotable sans internet, aucun port entrant, une application maison mobile d'abord, une IA intégrée, un budget AWS de quelques euros par mois.

## Décision

Architecture hybride, **local d'abord** :

- Un **hub Go** sur le Raspberry Pi 3 pilote directement les équipements (Zigbee2MQTT via Mosquitto, Tydom, Freebox) et porte le modèle d'équipements, les groupes, les scénarios, la présence et les outils exposés à l'IA (serveur MCP).
- **AWS est le plan de contrôle** : AWS IoT Core (MQTT sur TLS, certificat client) reçoit l'état du hub et lui transmet les commandes distantes par la connexion **sortante** ouverte par le hub ; API + Cognito pour l'application et les invités ; historique S3 et notifications push ; agent IA ; client Signal ; connecteur Linky planifié.
- En local, l'application parle directement au hub (TLS, même identité).

## Alternatives

| Critère | **A. Hub local + AWS** | B. Cloud d'abord | C. Home Assistant + couche maison |
|---|---|---|---|
| Fonctionne sans internet | Oui, complet | Non | Oui |
| Latence commande locale (estimée) | ~10 à 50 ms | ~100 à 300 ms | ~50 à 100 ms |
| Maîtrise et ergonomie | Totale | Totale | Partielle |
| Effort de construction | Moyen à élevé | Moyen | Faible |
| Coût AWS | Faible | Plus élevé | Faible |
| Surface d'attaque | Faible, aucun port entrant | Faible, tout dans le cloud | Moyenne |

B rend la maison « muette » en cas de coupure ; C redépend d'une plateforme généraliste, ce que le projet veut quitter.

## Conséquences

- Le port ouvert pour le proxy Apache de Domoticz est fermé à la bascule.
- Le cloud n'est jamais sur le chemin critique d'une automatisation.
- Secrets : AWS Secrets Manager côté cloud, fichier chiffré côté hub.
- Latences et coûts sont des ordres de grandeur à confirmer par un prototype (cible : < 300 ms en local, < 1 s à distance).
- Le hub nécessite un déploiement signé avec retour arrière (CI).
