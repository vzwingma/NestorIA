# ADR-0031 : deCONZ conservé, bascule Zigbee2MQTT suspendue

- Statut : Accepté (VinZ & Caro, 2027-01-01)
- Date : 2027-01-01
- Suspend : [ADR-0002](0002-zigbee2mqtt-bascule-unique.md)
- Complète : [ADR-0006](0006-deconz-transitoire.md), dont le pilotage par deCONZ n'a plus de date de fin

## Contexte

L'ADR-0002 a été pris avant que le hub sache piloter deCONZ. Depuis, le hub lit et commande les 17 équipements Zigbee par deCONZ, avec le modèle commun, les alertes, les piles et la carte. L'essentiel du gain attendu est donc déjà là.

La bascule ne retire aucun conteneur : Zigbee2MQTT et Mosquitto en feraient deux à la place de deCONZ. Elle impose de réappairer les 17 équipements, avec un retour arrière long.

## Décision

On reste sur deCONZ pour l'instant. La répétition et le jour J de l'epic E04 sont suspendus. L'adaptateur Zigbee2MQTT du hub (lot 1) reste dans le code, testé sur simulateur.

La question se rouvre si :

- un équipement acheté n'est pas reconnu par deCONZ ;
- deCONZ n'est plus maintenu (critère de l'INV-9) ;
- le fork [vzwingma/deCONZ-rest-plugin](https://github.com/vzwingma/deCONZ-rest-plugin), qui fournit `GET /topology`, devient trop lourd à entretenir.

## Alternatives

- **Basculer comme prévu** : images officielles et catalogue d'équipements plus large, mais une demi-journée, un conteneur de plus et un vrai risque, pour un gain faible avec les équipements actuels.
- **Répétition sur deux équipements, puis décision** : donnerait des mesures réelles, mais deCONZ pourrait ne pas retrouver son réseau ensuite.

## Conséquences

- Rien ne change dans la maison. Le bouton de la veilleuse reste réglé dans deCONZ et marche même hub arrêté.
- deCONZ et son fork restent à suivre et à mettre à jour.
- L'arrêt de Domoticz (E12) ne dépend plus de la bascule.
- L'ajout d'un équipement (E04, story 2) est à revoir : sa conception suppose Zigbee2MQTT.
- Le code `z2m` reste à entretenir sans servir en production.
