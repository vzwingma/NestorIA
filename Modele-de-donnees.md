# Modèle de données

Le modèle de données (pièces, équipements et groupes, références par UUID) est présenté dans un diagramme interactif :

**[Modèle de données (GitHub Pages)](https://vzwingma.github.io/NestorIA/erd-modele.html)**

Le texte de référence (champs, types, capacités, adresses, validation) est dans le dépôt : [`docs/hub/modele-donnees.md`](https://github.com/vzwingma/NestorIA/blob/main/docs/hub/modele-donnees.md). La configuration réelle est dans [`config/`](https://github.com/vzwingma/NestorIA/tree/main/config) :

| Fichier | Contenu |
|---|---|
| `pieces.yaml` | 6 pièces |
| `equipements.yaml` | 17 équipements Zigbee, 4 volets, 1 thermostat |
| `groupes.yaml` | 3 groupes de lumières, 3 groupes de volets |
| `mesures.yaml` | Player Freebox et NAS |
| `phases.yaml` | Horaires des phases de la journée |
| `scenarios.yaml` | 6 scénarios d'éclairage |
| `supervision.yaml` | Seuils des alertes, heure de la sauvegarde |

Autres diagrammes : [Diagrammes](Diagrammes).
