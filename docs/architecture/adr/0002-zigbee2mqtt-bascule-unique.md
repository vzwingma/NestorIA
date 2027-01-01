# ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III

- Statut : Suspendu par l'[ADR-0031](0031-deconz-conserve-bascule-suspendue.md)
- Date : 2026-12-18

## Contexte

Le réseau Zigbee est aujourd'hui géré par deCONZ sur le Raspberry Pi 3 avec une clé ConBee III. Le hub cible veut un modèle d'équipement unifié, une supervision (disponibilité, piles, carte du réseau) et une intégration par MQTT. Zigbee2MQTT prend en charge la ConBee III (adaptateur `deconz`, 115200 bauds, [documentation](https://www.zigbee2mqtt.io/guide/adapters/deconz.html)) mais ne reprend pas le réseau deCONZ : chaque équipement doit être réappairé. L'utilisateur ne veut pas acheter de seconde clé.

## Décision

Remplacer deCONZ par Zigbee2MQTT (avec un broker Mosquitto local) sur la ConBee III actuelle, en **une seule bascule**, préparée et vérifiée avant le jour J. Le plan de migration est validé avant la bascule.

## Plan de migration

1. **Vérifier la compatibilité** de chaque équipement de l'inventaire avec la liste Zigbee2MQTT. Validation : 100 % supportés, ou une solution notée pour chaque exception.
2. **Préparer la bascule** : fiche par équipement (emplacement, réinitialisation, appairage, nom cible), sauvegarde de deCONZ et Domoticz, firmware ConBee III à jour.
3. **Préparer le hub** : hub, Mosquitto et Zigbee2MQTT installés sur le Raspberry ; groupes et règles écrits et testés sur équipements simulés ; Tydom et Freebox déjà pilotés par le hub. Validation : tests du hub au vert, RAM du Raspberry mesurée.
4. **Jour J** (demi-journée) : arrêter deCONZ, démarrer Zigbee2MQTT, réappairer fiche par fiche, d'abord les équipements sur secteur (routeurs), puis les capteurs sur pile. Validation : chaque équipement répond depuis le hub, ses mesures remontent, ses groupes fonctionnent.
5. **Observation** : deux semaines d'usage normal, Domoticz arrêté mais conservé sur le NAS.

**Retour arrière** (précisé le 2026-12-19, OQ-9 du PRD) : acceptable si la bascule échoue. Arrêter Zigbee2MQTT, restaurer la sauvegarde deCONZ, réappairer dans deCONZ. Le hub pilote alors les équipements par l'**API REST de deCONZ**, sans repasser par Domoticz. deCONZ, sa configuration et sa base sont conservés jusqu'à l'arrêt de Domoticz, un mois après la bascule. Coûteux (réappairage de tous les équipements), d'où l'importance des étapes 1 à 3.

## Alternatives

- **Migration progressive avec une seconde clé** : moins risquée, écartée par l'utilisateur (pas de second matériel).
- **Garder deCONZ** : le hub s'y connecterait par son API REST/WebSocket ; écarté au profit de l'écosystème et de la supervision de Zigbee2MQTT ; reste le **repli** en cas d'échec de la bascule (voir Retour arrière).

## Conséquences

- Tout le risque se concentre sur le jour de bascule, que la préparation doit rendre sûr.
- La supervision Zigbee (scripts Zigbee_health, Zigbee_map) est remplacée par les données de Zigbee2MQTT.
- Trois services sur le Raspberry Pi 3 (1 Go de RAM) : à mesurer en phase 1 ; un Raspberry plus récent est l'option de repli.
