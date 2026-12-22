L'architecture de NestorIA est présentée dans un diagramme interactif :

**[Architecture globale](https://vzwingma.github.io/NestorIA/architecture-globale.html)**

**[Architecture du hub](https://vzwingma.github.io/NestorIA/architecture-hub.html)**

En résumé : un **hub local en Go** (Raspberry Pi) pilote les équipements sans internet, avec des adaptateurs Zigbee2MQTT et deCONZ ; AWS ajoutera plus tard l'accès distant, l'application, l'IA et Signal. Le texte de référence et les décisions (ADR) sont dans le dépôt : [`docs/architecture/architecture.md`](https://github.com/vzwingma/NestorIA/blob/main/docs/architecture/architecture.md) et [`docs/architecture/adr`](https://github.com/vzwingma/NestorIA/tree/main/docs/architecture/adr).

Autres diagrammes : [Diagrammes](Diagrammes).
