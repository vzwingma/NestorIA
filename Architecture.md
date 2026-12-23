L'architecture de NestorIA est présentée dans des diagrammes interactifs :

**[Architecture globale](https://vzwingma.github.io/NestorIA/architecture-globale.html)**

**[Architecture du hub](https://vzwingma.github.io/NestorIA/architecture-hub.html)**

**[Liaison Tydom](https://vzwingma.github.io/NestorIA/liaison-tydom.html)**

En résumé : un **hub local en Go** (Raspberry Pi) pilote les équipements sans internet, par deCONZ pour le Zigbee (Zigbee2MQTT à terme) et par la box Tydom pour les volets et le chauffage. Il lit la présence sur la Freebox. **AWS** lui transmet les commandes données de l'extérieur, par une connexion que le hub ouvre lui-même : aucun port n'est ouvert sur la box. L'application, l'IA et Signal viendront ensuite. Le texte de référence et les décisions (ADR) sont dans le dépôt : [`docs/architecture/architecture.md`](https://github.com/vzwingma/NestorIA/blob/main/docs/architecture/architecture.md) et [`docs/architecture/adr`](https://github.com/vzwingma/NestorIA/tree/main/docs/architecture/adr).

Autres diagrammes : [Diagrammes](Diagrammes).
