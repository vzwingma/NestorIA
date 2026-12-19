# NestorIA

Nestor IA, l'agent domotique : « le gardien de votre nid ».

Application domotique familiale qui remplace Domoticz : un hub local en Go pilote la maison, AWS ajoute l'accès distant, l'application mobile, l'IA (Claude) et Signal. Projet personnel, open source par commodité.

## Documentation

- [Cahier des besoins (PRD)](_bmad-output/initiative-nestoria/prd-nestoria/prd-nestoria.md) : prêt à découper en epics.
- [Architecture cible](docs/architecture.md) : document de référence, point d'entrée de la méthode BMAD.
- [Décisions d'architecture (ADR)](docs/adr/README.md)
- [Hub local (Go)](hub/README.md) : code, simulateur, règles de développement.
- [Modèle de données](docs/modele-donnees.md) : pièces, équipements, groupes, capacités et valeurs possibles.
- [API locale](docs/api.md) : routes, commandes, erreurs, journal.
- [Déploiement](docs/deploiement.md) : images Docker Hub signées, pile Portainer sur le Raspberry Pi.

## Arborescence

| Dossier | Contenu |
|---|---|
| `hub/` | code Go du hub et du simulateur, `Dockerfile`, contrat OpenAPI |
| `config/` | pièces et équipements de la maison (YAML, source de vérité) |
| `deploy/` | pile Docker pour Portainer |
| `tests/` | [collection Bruno](tests/bruno/), [parcours Playwright](tests/playwright/), `parcours.sh` (e2e) |
| `outils/` | mesures de latence (hub, Domoticz) |
| `docs/` | architecture, ADR, modèle, API, déploiement |
