# NestorIA

[![Quality Gate Status](https://sonarcloud.io/api/project_badges/measure?project=vzwingma_NestorIA&metric=alert_status)](https://sonarcloud.io/summary/new_code?id=vzwingma_NestorIA) [![Coverage](https://sonarcloud.io/api/project_badges/measure?project=vzwingma_NestorIA&metric=coverage)](https://sonarcloud.io/summary/new_code?id=vzwingma_NestorIA)

NestorIA, l'agent domotique : « le gardien de votre nid ».

Application domotique familiale qui remplace Domoticz : un hub local en Go pilote la maison, AWS ajoute l'accès distant, l'application mobile, l'IA (Claude) et Signal. Projet personnel, open source par commodité.

## Documentation

- [Cahier des besoins (PRD)](_bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md) : prêt à découper en epics.
- [Architecture cible](docs/architecture.md) : document de référence, point d'entrée de la méthode BMAD.
- [Décisions d'architecture (ADR)](docs/adr/README.md)
- [Hub local (Go)](hub/README.md) : code, simulateur, règles de développement.
- [Modèle de données](docs/modele-donnees.md) : pièces, équipements, groupes, capacités et valeurs possibles.
- [API locale](docs/api.md) : routes, commandes, erreurs, journal.
- [Déploiement](docs/deploiement.md) : images Docker Hub signées, pile Portainer sur le Raspberry Pi.
- [Gestion de l'obsolescence](docs/obsolescence.md) : mises à jour hebdomadaires fusionnées automatiquement, contrôles de vulnérabilités.

## Arborescence

| Dossier | Contenu |
|---|---|
| `hub/` | code Go du hub et du simulateur, `Dockerfile`, contrat OpenAPI |
| `config/` | pièces et équipements de la maison (YAML, source de vérité) |
| `deploy/` | pile Docker pour Portainer |
| `tests/` | [collection Bruno](tests/bruno/), [parcours Playwright](tests/playwright/), `parcours.sh` (e2e) |
| `outils/` | mesures de latence (hub, Domoticz) |
| `docs/` | architecture, ADR, modèle, API, déploiement |

## Nommage

Le nom du projet s'écrit toujours de la même façon :

| Contexte | Forme | Exemples |
|---|---|---|
| Sensible à la casse (texte, titres, dépôt GitHub, module Go) | `NestorIA` | « NestorIA », `github.com/vzwingma/NestorIA` |
| Minuscules imposées ou d'usage (images et dépôts Docker Hub, conteneurs, volumes, binaires, dossiers, slugs, ressources AWS) | `nestor-ia` | `vzwingmann/nestor-ia-hub`, `nestor-ia-donnees`, `initiative-nestor-ia` |
| Majuscules sans tiret (variables d'environnement) | `NESTOR_IA` | `NESTOR_IA_JETON` |

Plus de `nestoria`, `Nestoria` ni `Nestor IA`.
