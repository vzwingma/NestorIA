---
id: 1
type: story
title: "Basculer les équipements Zigbee sur Zigbee2MQTT"
parent: epic-bascule-zigbee2mqtt
covers: [E04-REQ-01, E04-REQ-02, E04-REQ-03, E04-REQ-04, E04-REQ-05, E04-REQ-06, E04-REQ-07, E04-REQ-08, E04-REQ-09, E04-REQ-10, E04-REQ-11, E04-REQ-12, E04-REQ-13, E04-REQ-14, E04-REQ-15, E04-REQ-16, E04-REQ-17, E04-REQ-18]
okrs: [OKR-1, OKR-5]
invariants: [INV-1, INV-2, INV-3, INV-6, INV-7, INV-9]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-bascule-zigbee2mqtt/epic-bascule-zigbee2mqtt.md, _bmad-output/initiative-nestor-ia/tickets/epic-bascule-zigbee2mqtt/arch-epic-bascule-zigbee2mqtt/arch-epic-bascule-zigbee2mqtt.md, docs/architecture/adr/0002-zigbee2mqtt-bascule-unique.md]
after: ["1.4"]
refined: true
hitl: true
risk: high
---

# Basculer les équipements Zigbee sur Zigbee2MQTT

## Description

Les 17 équipements Zigbee quittent deCONZ en une demi-journée et répondent par Zigbee2MQTT, avec les mêmes groupes et scénarios, le bouton de la veilleuse et la supervision. Trois lots : hub prêt et testé sur simulateur, pile et répétition, jour J puis observation. Étapes humaines : répétition, réappairage de chaque équipement, recette. Conception : arch-epic d'E04, AD-1 à AD-12, validée par VinZ & Caro le 23/12/2026 (PR 100). Lot 1 livré par la PR 104 ; lots 2 et 3 à venir.

## Requirements

- **E04-REQ-01 (OKR-1) — Parité :** Le hub shall piloter ou lire par Zigbee2MQTT les 17 équipements Zigbee déclarés, sans changer leurs identifiants.
- **E04-REQ-02 — Continuité :** WHEN un équipement passe à Zigbee2MQTT, le hub shall conserver ses groupes, ses scénarios et son niveau mémorisé.
- **E04-REQ-03 — Dernier état :** WHEN le hub redémarre, le hub shall relire le dernier état conservé par le broker, avec l'heure de sa dernière émission.
- **E04-REQ-04 — Pannes séparées :** IF le broker ou Zigbee2MQTT est arrêté, THEN le hub shall démarrer et continuer de piloter les volets et le chauffage.
- **E04-REQ-05 — Reprise :** WHEN le broker revient, le hub shall rétablir la liaison sans intervention.
- **E04-REQ-06 — Appui simple :** WHEN le bouton reçoit un appui simple, le hub shall inverser l'état de la veilleuse.
- **E04-REQ-07 — Appui double :** WHEN le bouton reçoit un appui double, le hub shall éteindre « Lumières Bébé » si une lumière du groupe est allumée, sinon les allumer toutes.
- **E04-REQ-08 — Appui unique :** IF un appui a été émis avant la connexion du hub au broker, THEN le hub shall l'ignorer.
- **E04-REQ-09 (OKR-5) — Santé :** Le hub shall lire la disponibilité, la pile et la dernière émission de chaque équipement par Zigbee2MQTT.
- **E04-REQ-10 — Carte :** Le hub shall relever une fois par jour la carte du réseau Zigbee.
- **E04-REQ-11 — Services supervisés :** Le hub shall publier Mosquitto et Zigbee2MQTT comme mesures techniques, normales ou injoignables.
- **E04-REQ-12 — Une seule alerte :** IF Mosquitto ou Zigbee2MQTT ne répond plus depuis 5 min, THEN le hub shall ouvrir une alerte pour ce service, sans alerte par équipement.
- **E04-REQ-13 — Hors inventaire :** Le hub shall publier hors inventaire chaque équipement appairé absent de la configuration.
- **E04-REQ-14 — Accès restreint :** Le broker shall n'être joignable que par les conteneurs de la pile NestorIA.
- **E04-REQ-15 — Appairage fermé :** WHILE aucun administrateur n'a ouvert l'appairage, Zigbee2MQTT shall refuser tout nouvel équipement.
- **E04-REQ-16 — Sauvegarde :** La sauvegarde quotidienne shall contenir la base, le réseau et la configuration de Zigbee2MQTT, chiffrés.
- **E04-REQ-17 — Retour arrière :** IF la bascule échoue, THEN l'administrateur shall pouvoir revenir à deCONZ par un revert et la sauvegarde deCONZ.
- **E04-REQ-18 — Mémoire :** Le Raspberry Pi shall garder au moins 150 Mo de mémoire disponible après la bascule.

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord), `INV-2` (aucun port entrant), `INV-3` (identité obligatoire), `INV-6` (journal complet), `INV-7` (déploiement industrialisé), `INV-9` (obsolescence)
- Must not change : UUID des équipements, groupes et scénarios ; formes de l'API ; volets, chauffage, présence.
- Must not change : l'adaptateur deCONZ et ses tests restent dans le hub, comme repli, jusqu'à E12.
- Non-goal : ajout d'un équipement depuis le hub (story 2), alerte d'ouverture oubliée (story 3.3), suppression de deCONZ (E12).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E04-REQ-01, 02 | Configuration de bascule chargée | 17 équipements `zigbee2mqtt`, UUID, groupes et scénarios inchangés | Test comparant avec la configuration deCONZ |
| E04-REQ-03 | Hub redémarré, état retenu vieux de 30 h | État relu, dernière émission à 30 h, pas à maintenant | Test sur vrai Mosquitto |
| E04-REQ-04 | Hub démarré sans broker | API et volets répondent, équipements Zigbee injoignables | Test négatif |
| E04-REQ-05 | Broker arrêté puis relancé | Liaison et états rétablis | Test sur vrai Mosquitto |
| E04-REQ-06, 07 | `single`, puis `double` avec une lampe sur deux allumée | Veilleuse inversée ; puis les deux éteintes ; commandes au journal | Test de scénario |
| E04-REQ-08 | Appui retenu ou antérieur à la connexion | Aucune commande | Test négatif |
| E04-REQ-09 | Pile à 15 %, équipement `offline` | Alertes de pile et d'injoignable | Test sur simulateur |
| E04-REQ-10 | Réponse `networkmap` de 17 nœuds | Carte dans la forme actuelle | Test citant Zigbee_map |
| E04-REQ-10 | `networkmap` sans réponse en 3 min | Carte précédente gardée | Test négatif |
| E04-REQ-11, 12 | Zigbee2MQTT `offline` 6 min | Une seule alerte, puis résolue au retour | Test, horloge injectée |
| E04-REQ-13 | Équipement absent de la configuration | Publié hors inventaire, sans commande possible | Test sur simulateur |
| E04-REQ-14 | Connexion au port 1883 du Pi depuis un ordinateur | Refusée | Recette |
| E04-REQ-15 | `permit_join` après un redémarrage | Fermé | Recette |
| E04-REQ-16 | Sauvegarde puis restauration | Base, réseau et configuration de Zigbee2MQTT identiques | Test et recette |
| E04-REQ-17 | Répétition : retour à deCONZ | L'équipement d'essai répond par deCONZ | Recette |
| E04-REQ-18 | 24 h après la bascule | Mémoire disponible d'au moins 150 Mo | Mesure du hub |

Verify: deCONZ et internet coupés, chaque lumière répond depuis le hub, chaque capteur remonte une mesure, le bouton commande la veilleuse ; Zigbee2MQTT arrêté ouvre une seule alerte et les volets restent pilotables.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-bascule-zigbee2mqtt/epic-bascule-zigbee2mqtt.md, section Requirements
- architecture — _bmad-output/initiative-nestor-ia/tickets/epic-bascule-zigbee2mqtt/arch-epic-bascule-zigbee2mqtt/arch-epic-bascule-zigbee2mqtt.md
- adr — docs/architecture/adr/0002-zigbee2mqtt-bascule-unique.md, plan de migration
- existant — https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Zigbee_health.lua
- existant — https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Zigbee_map.lua

## Notes

- Decision: 2026-12-23 (VinZ & Caro) — une répétition, puis le jour J une fois la story 3.4 en service et l'application 6.1 sur les téléphones. Les lots 1 et 2 n'attendent ni l'une ni l'autre.
- Decision: 2026-12-23 (VinZ & Caro) — la story 3.4 passe avant la bascule ; Domoticz reste ensuite allumé pour le Linky et l'ancien historique, sans lire les capteurs Zigbee (AD-12).
- Assumption: réinitialisation des lampes Hue et retour de la clé à deCONZ jamais essayés ; la répétition les vérifie.
- Assumption: le moteur de scénarios (story 3.2), déjà en service sur le Pi, porte les appuis du bouton.
- Decision: 2027-01-01 (VinZ & Caro) — « on reste sur deCONZ pour l'instant » : bascule Zigbee2MQTT suspendue (ADR-0031), lots 2 et 3 compris. Le lot 1 reste dans le hub. La story 2 est à revoir.
