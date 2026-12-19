# NestorIA

Nestor IA, l'agent domotique : « le gardien de votre nid ».

Application domotique familiale qui remplace Domoticz : un hub local en Go pilote la maison, AWS ajoute l'accès distant, l'application mobile, l'IA (Claude) et Signal. Projet personnel, open source par commodité.

## Documentation

- [Cahier des besoins (PRD)](_bmad-output/initiative-nestoria/prd-nestoria/prd-nestoria.md) : prêt à découper en epics.
- [Architecture cible](docs/architecture.md) : document de référence, point d'entrée de la méthode BMAD.
- [Décisions d'architecture (ADR)](docs/adr/README.md)
- [Hub local (Go)](hub/README.md) : API locale, simulateur, règles de développement.
- [Installer le hub sur le Raspberry Pi](docs/hub/installation-pi.md)
- [Collection Bruno](bruno/) et [parcours Playwright](e2e/) de l'API locale
