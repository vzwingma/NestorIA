# NestorIA

[![Quality Gate Status](https://sonarcloud.io/api/project_badges/measure?project=vzwingma_NestorIA&metric=alert_status)](https://sonarcloud.io/summary/new_code?id=vzwingma_NestorIA) [![Coverage](https://sonarcloud.io/api/project_badges/measure?project=vzwingma_NestorIA&metric=coverage)](https://sonarcloud.io/summary/new_code?id=vzwingma_NestorIA)

NestorIA, l'agent domotique : « le gardien de votre nid ».

Application domotique familiale appelée à remplacer Domoticz : un hub local en Go, sur le Raspberry Pi, pilote la maison sans internet ; AWS apporte l'accès distant et, plus tard, l'IA (Claude) et Signal. Projet personnel, open source par commodité.

En service : lumières et capteurs Zigbee, groupes, volets, chauffage, présence, scénarios d'éclairage, supervision, sauvegarde et commande des lumières à distance. L'application Android et web n'est pas commencée. État à jour : [accueil du wiki](https://github.com/vzwingma/NestorIA/wiki).

## Documentation

- [Cahier des besoins (PRD)](_bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md), et [epics et stories](_bmad-output/initiative-nestor-ia/tickets/).
- [Architecture cible](docs/architecture/architecture.md) : document de référence, point d'entrée de la méthode BMAD.
- [Décisions d'architecture (ADR)](docs/architecture/adr/README.md)
- [Hub local (Go)](composants/hub/README.md) : code, simulateur, règles de développement.
- [Modèle de données](docs/hub/modele-donnees.md) : pièces, équipements, groupes, scénarios, capacités et valeurs possibles.
- [API locale](docs/hub/api.md) : routes, commandes, erreurs, journal.
- [Déploiement : règles et tests](docs/exploitation/deploiement.md) : ce que la pile et la CI doivent respecter, tests de bout en bout.
- Modes d'emploi, dans le [wiki](https://github.com/vzwingma/NestorIA/wiki) : [déploiement](https://github.com/vzwingma/NestorIA/wiki/Deploiement), [exploitation](https://github.com/vzwingma/NestorIA/wiki/Exploitation), [obsolescence](https://github.com/vzwingma/NestorIA/wiki/Obsolescence), [diagrammes](https://github.com/vzwingma/NestorIA/wiki/Diagrammes).

## Arborescence

| Dossier | Contenu |
|---|---|
| `composants/hub/` | hub local : code Go du hub et du simulateur, `Dockerfile`, contrat OpenAPI |
| `composants/cloud/` | services AWS de l'accès distant (E05), en Go |
| `composants/app/` | à venir : application Android et web (E06) |
| `config/` | pièces, équipements, groupes, phases, scénarios et seuils de la maison (YAML, source de vérité) |
| `deploy/pi/`, `deploy/aws/` | pile Docker du Raspberry Pi pour Portainer ; modèles CloudFormation de l'accès distant |
| `tests/` | [collection Bruno](tests/bruno/), [collection de l'accès distant](tests/bruno-distant/), [parcours Playwright](tests/playwright/), `parcours.sh` (e2e, transverse aux composants) |
| `outils/` | mesures de latence (hub, Domoticz), publication des diagrammes |
| `docs/` | `architecture/` (architecture cible, ADR), `hub/` (modèle, API, OpenAPI), `exploitation/` (règles de déploiement, tests de bout en bout), `graphify/` et `.archify/` (graphe du code, diagrammes) |

## Nommage

Le nom du projet s'écrit toujours de la même façon :

| Contexte | Forme | Exemples |
|---|---|---|
| Sensible à la casse (texte, titres, dépôt GitHub, module Go) | `NestorIA` | « NestorIA », `github.com/vzwingma/NestorIA` |
| Minuscules imposées ou d'usage (images et dépôts Docker Hub, conteneurs, volumes, binaires, dossiers, slugs, ressources AWS) | `nestor-ia` | `vzwingmann/nestor-ia-hub`, `nestor-ia-donnees`, `initiative-nestor-ia` |
| Majuscules sans tiret (variables d'environnement) | `NESTOR_IA` | `NESTOR_IA_JETON` |

Plus de `nestoria`, `Nestoria` ni `Nestor IA`.
