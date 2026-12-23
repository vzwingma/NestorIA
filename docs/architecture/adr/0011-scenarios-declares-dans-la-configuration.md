# ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story

- Statut : Proposé
- Date : 2026-12-23
- Remplace, sur un seul point, l'[ADR-0006](0006-deconz-transitoire.md) : « le hub ne porte aucune règle avant l'arrêt de Domoticz »

## Contexte

L'epic E03 reprend les scripts dzVents qui font vivre la maison : lumières, ouvertures oubliées, volets, chauffage. Le format choisi pour l'éclairage (story 3.2) servira aux volets et au chauffage (story 3.4), à l'écran des scénarios (E06) et aux règles proposées par l'IA (E10).

Dans Domoticz, une règle est un script Lua : ses horaires sont dans le planificateur, ses valeurs dans des variables, ses erreurs n'apparaissent qu'à l'exécution. Les règles doivent rester déterministes et fonctionner sans internet (INV-1, INV-11).

L'ADR-0006 laissait toutes les règles à Domoticz jusqu'à son arrêt. Attendre obligerait à basculer tous les automatismes le même jour.

## Décision

- Un scénario se déclare dans `config/scenarios.yaml` : déclencheurs, conditions, actions. Le vocabulaire est fermé et validé au démarrage du hub et par la CI.
- Un besoin hors du vocabulaire l'étend dans le code du hub, avec ses tests. Aucun langage n'est embarqué.
- Le hub reprend les règles **story par story**. Chaque story nomme les scripts de Domoticz à couper, et une règle ne s'exécute jamais des deux côtés.
- Un administrateur active ou désactive un scénario à chaud ; son contenu ne change que par le fichier versionné.

## Alternatives

| Critère | **A. YAML, vocabulaire fermé** | B. Une fonction Go par scénario | C. Langage embarqué (Lua, expressions) |
|---|---|---|---|
| Lisible sans programmer | Oui | Non | En partie |
| Erreur vue | Au démarrage et dans la CI | À la compilation, sauf la logique | À l'exécution |
| Règle proposée par l'IA (E10) | Texte court à relire | Code à relire | Code à relire |
| Souplesse | Limitée au vocabulaire | Totale | Grande |
| Dépendance de plus | Aucune | Aucune | Un interpréteur à maintenir |

- **B** : plus court pour cinq scénarios, mais chaque réglage deviendrait un changement de code.
- **C** : reproduit ce que l'on quitte.
- **Tout basculer à l'arrêt de Domoticz** : écarté, car un problème toucherait lumières, volets et chauffage en même temps.

## Conséquences

- Positives : les réglages se lisent dans un seul fichier ; chaque bloc se teste une semaine en vrai avant le suivant ; le retour arrière se fait bloc par bloc.
- Négatives : une règle inhabituelle demande une version du hub ; le vocabulaire peut grossir, à surveiller en story 3.4.
- Pendant la transition, les automatismes sont partagés entre Domoticz et NestorIA : le wiki dit lequel fait quoi.
- Le reste de l'ADR-0006 est inchangé.

## Références

- Conception : [arch-epic d'E03](../../../_bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md), AD-9 à AD-17.
- Scripts repris : [dzVents](https://github.com/vzwingma/domotique/tree/master/domoticz/scripts/dzVents).
