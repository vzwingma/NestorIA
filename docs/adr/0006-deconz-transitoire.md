# ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ

- Statut : Accepté
- Date : 2026-12-19
- Complète : [ADR-0002](0002-zigbee2mqtt-bascule-unique.md) (ne le remplace pas ; son retour arrière renvoie au même adaptateur deCONZ)

## Contexte

L'ADR-0002 prévoit une bascule unique de deCONZ vers Zigbee2MQTT sur la ConBee III, préparée sur des équipements simulés. Jusqu'à cette bascule (epic E04), la clé reste occupée par deCONZ. deCONZ expose une API REST (commandes, `/sensors`, `/lights`) et un flux d'événements WebSocket ; le fork [vzwingma/deCONZ-rest-plugin](https://github.com/vzwingma/deCONZ-rest-plugin) (branche `deploy`) ajoute `GET /topology` (liens du maillage et LQI), déjà utilisé par les scripts [Zigbee_health.lua](https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Zigbee_health.lua) et [Zigbee_map.lua](https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Zigbee_map.lua) de Domoticz.

## Décision

Dès l'epic E01, le hub pilote et supervise les vrais équipements Zigbee **par l'API REST et le flux d'événements de deCONZ**, au travers d'un adaptateur de passerelle Zigbee. Le modèle d'équipement du hub ne dépend pas de la passerelle : à la bascule E04, l'adaptateur Zigbee2MQTT remplace l'adaptateur deCONZ.

- Le hub utilise une clé API deCONZ qui lui est propre et ne modifie ni la configuration, ni les appairages, ni les groupes de deCONZ.
- Domoticz garde seul les automatisations pendant la transition ; le hub ne fait que des commandes à la demande et de la supervision.
- La carte par pièce et la carte du maillage de la supervision sont alimentées par `/sensors`, `/lights` et `/topology`, puis par la carte réseau de Zigbee2MQTT après la bascule.

## Alternatives

- **Simulateur seul jusqu'à la bascule** (plan initial) : aucun équipement réel avant le jour J ; le modèle et la supervision ne sont confrontés au réel qu'au moment le plus risqué.
- **Rester sur deCONZ définitivement** : écarté par l'ADR-0002 ; cette décision ne le remet pas en cause, la cible reste Zigbee2MQTT.

## Conséquences

- Le hub est testé sur les vrais équipements des semaines avant la bascule, ce qui réduit le risque du jour J.
- Un adaptateur de passerelle de plus, à garder en état de marche après E04 : si la bascule Zigbee échoue, le retour se fait sous deCONZ et le hub pilote par son API REST, sans repasser par Domoticz (PRD, OQ-9, 19/12/2026). deCONZ, sa configuration et sa base sont conservés jusqu'à l'arrêt de Domoticz, un mois après la bascule (OQ-9) ; l'interface d'adaptateur doit rester mince.
- Après la bascule, la carte du maillage vient de la requête `bridge/request/networkmap` de Zigbee2MQTT (format `raw`, LQI par lien, profondeur). Ce relevé ralentit le réseau de 10 s à 2 min : il reste manuel ou quotidien, comme `Zigbee_map.lua` aujourd'hui. La qualité de lien de chaque message (`linkquality`) alimente la supervision en continu.
- La mémoire mesurée en E01 (hub, Mosquitto, deCONZ) sert d'approximation pour Zigbee2MQTT.
- Les commandes du hub et les scripts Domoticz peuvent agir sur les mêmes équipements pendant la transition : le hub ne porte aucune règle avant l'arrêt de Domoticz.
