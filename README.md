# NestorIA

NestorIA, l'agent domotique : « le gardien de votre nid ».

Application domotique familiale qui remplace Domoticz : un hub local en Go pilote la maison, AWS ajoute l'accès distant, l'application mobile, l'IA (Claude) et Signal. Projet personnel, open source par commodité.

## Documentation

- [Cahier des besoins (PRD)](_bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md) : prêt à découper en epics.
- [Architecture cible](docs/architecture.md) : document de référence, point d'entrée de la méthode BMAD.
- [Décisions d'architecture (ADR)](docs/adr/README.md)

## Nommage

Le nom du projet s'écrit toujours de la même façon :

| Contexte | Forme | Exemples |
|---|---|---|
| Sensible à la casse (texte, titres, dépôt GitHub, module Go) | `NestorIA` | « NestorIA », `github.com/vzwingma/NestorIA` |
| Minuscules imposées ou d'usage (images et dépôts Docker Hub, conteneurs, volumes, binaires, dossiers, slugs, ressources AWS) | `nestor-ia` | `vzwingma/nestor-ia-hub`, `nestor-ia-donnees`, `initiative-nestor-ia` |
| Majuscules sans tiret (variables d'environnement) | `NESTOR_IA` | `NESTOR_IA_JETON` |

Plus de `nestoria`, `Nestoria` ni `Nestor IA`.
