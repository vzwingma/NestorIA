---
id: 10
type: story
title: "Intégrer deCONZ à la pile NestorIA"
parent: epic-socle-du-hub
covers: [E01-REQ-85, E01-REQ-86, E01-REQ-87, E01-REQ-88, E01-REQ-89, E01-REQ-90, E01-REQ-91]
okrs: [OKR-5]
invariants: [INV-1, INV-2, INV-9]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md, docs/exploitation/deploiement.md]
after: [5]
refined: false
hitl: true
risk: medium
---

# Intégrer deCONZ à la pile NestorIA

## Description

Sur le Raspberry Pi, deCONZ quitte la pile de Domoticz et rejoint celle de NestorIA, avec les mêmes équipements appairés. Domoticz continue à l'utiliser jusqu'à son arrêt. Le hub joint les appairages de deCONZ à sa sauvegarde quotidienne sur le NAS.

## Requirements

- **E01-REQ-85 — deCONZ dans la pile :** La pile NestorIA du Raspberry Pi shall contenir le hub et deCONZ.
- **E01-REQ-86 — Appairages conservés :** WHEN deCONZ change de pile, le déploiement shall conserver ses équipements appairés et ses clés d'accès.
- **E01-REQ-87 — Hub indépendant :** IF deCONZ ne démarre pas, THEN le hub shall continuer à piloter les volets et le chauffage.
- **E01-REQ-88 — Version voulue :** La pile shall fixer la version de deCONZ par son empreinte, changée seulement après une relecture humaine.
- **E01-REQ-89 — Domoticz servi :** WHILE Domoticz fonctionne, deCONZ shall rester joignable sur le réseau de la maison aux mêmes adresses.
- **E01-REQ-90 — Appairages sauvegardés :** WHEN le hub fait sa sauvegarde quotidienne, le hub shall y joindre la base des équipements appairés de deCONZ.
- **E01-REQ-91 — Base illisible :** IF la base de deCONZ est illisible, THEN le hub shall sauvegarder le reste et ouvrir l'alerte `sauvegarde_en_echec`.

## Invariants & Boundaries

- `INV-1` — Local d'abord ; `INV-2` — Aucun port entrant ; `INV-9` — Gestion de l'obsolescence.
- Le code du hub ne change que pour la sauvegarde ; aucun changement de l'API, de la configuration de la maison ni des appairages.
- Non-goal : construire l'image deCONZ dans ce dépôt ; arrêter Domoticz.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E01-REQ-85 | Pile redéployée par Portainer | Conteneurs `nestor-ia-hub` et `deconz` en marche dans la pile `nestor-ia` | Constat sur le Pi |
| E01-REQ-86 | Bascule terminée | Les 17 équipements Zigbee présents, hub connecté sans nouvelle clé | Constat sur le Pi |
| E01-REQ-87 | Service `deconz` arrêté | Volets et chauffage pilotables, alerte `passerelle_muette` après 5 min | Constat sur le Pi |
| E01-REQ-88 | PR Dependabot sur l'image deCONZ | Aucune étiquette `fusion-auto` | Relecture du workflow |
| E01-REQ-90 | Sauvegarde, puis restauration dans un volume vide | La base restaurée est identique à celle de deCONZ | Test d'intégration avec le faux NAS, puis constat sur le Pi |
| E01-REQ-91 | Base absente, puis en cours d'écriture | Le reste est sauvegardé, l'alerte s'ouvre ; une sauvegarde complète la résout | Tests unitaires |
| E01-REQ-89 | Une lumière commandée depuis Domoticz | Elle répond, et NestorIA montre son nouvel état | Constat sur le Pi |

Verify: après la bascule, commander une lumière depuis NestorIA puis depuis Domoticz, et redémarrer le Pi.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, section Requirements
- architecture — _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md, section Story 10, AD-49 à AD-53
- existant — https://github.com/vzwingma/domotique/blob/master/_docker/envs/pi/domotique-compose.yml

## Notes

- Decision: 2027-01-02 (VinZ & Caro) — intégrer deCONZ à la pile NestorIA du Pi. Conception proposée le même jour.
- Decision: 2027-01-02 (VinZ & Caro, carte) — ajouter la sauvegarde des appairages sur le NAS.
- Decision: 2027-01-02 (VinZ & Caro) — absents de la maison, Portainer seulement : la bascule attend leur retour. Deux PR : la sauvegarde d'abord, la pile ensuite, fusionnée avec eux.
- Decision: 2027-01-02 (VinZ & Caro, carte) — conception validée : « Sauvegarde maintenant, bascule au retour ».
- 2027-01-02 (VinZ & Caro) — Domoticz n'est plus utilisé. E01-REQ-89 est à revoir avec eux avant la bascule ; la sauvegarde n'en dépend pas.
- Une personne fait la bascule dans Portainer ; les étapes sont dans la conception.
