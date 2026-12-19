---
id: 5
type: story
title: "Piloter les vrais équipements Zigbee par deCONZ"
parent: epic-socle-du-hub
covers: [E01-REQ-35, E01-REQ-36, E01-REQ-38, E01-REQ-39, E01-REQ-51, E01-REQ-52]
okrs: [OKR-1, OKR-3]
invariants: [INV-1, INV-3, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, docs/architecture/adr/0006-deconz-transitoire.md]
after: [1]
refined: true
hitl: true
risk: medium
---

# Piloter les vrais équipements Zigbee par deCONZ

## Description

Le hub pilote et suit les vrais équipements Zigbee par l'API REST et le flux d'événements de deCONZ, à côté de Domoticz, en transition jusqu'à la bascule Zigbee2MQTT (ADR-0006). Étape humaine : créer une clé API deCONZ dédiée au hub et fournir l'inventaire Zigbee (identifiant unique, libellé, pièce, lumière murale), repris de `ZIGBEE_DEVICES` dans `global_data.lua`.

## Requirements

- **E01-REQ-35 — Commande par deCONZ :** WHEN un administrateur commande un équipement Zigbee réel, le hub shall transmettre la commande par l'API REST de deCONZ.
- **E01-REQ-35 — Accusé deCONZ :** WHEN deCONZ confirme la commande, le hub shall renvoyer l'état confirmé à l'administrateur.
- **E01-REQ-36 — Événements deCONZ :** WHEN deCONZ publie un changement d'état sur son flux d'événements, le hub shall mettre à jour l'état de l'équipement.
- **E01-REQ-36 — Flux coupé :** IF le flux d'événements de deCONZ se coupe, THEN le hub shall se reconnecter puis relire l'état de chaque équipement.
- **E01-REQ-38 — deCONZ inchangé :** Le hub shall utiliser uniquement les lectures et les commandes d'état de deCONZ, sans écriture de configuration, d'appairage ni de groupe.
- **E01-REQ-51 — Mesure de pièce :** WHEN deCONZ publie la température et l'humidité d'un même capteur, le hub shall les regrouper en une mesure de pièce.
- **E01-REQ-52 — Pression ignorée :** Le hub shall ignorer la pression publiée par les capteurs.
- **E01-REQ-39 — Inventaire Zigbee :** Le hub shall associer chaque identifiant unique deCONZ à un équipement, une pièce et un libellé déclarés.
- **E01-REQ-39 — Hors inventaire :** IF deCONZ présente un équipement absent de l'inventaire, THEN le hub shall le publier marqué « hors inventaire ».

## Invariants & Boundaries

- Livrables de test (E01-REQ-46 à 48, mis en place par la story 1) : chaque route ajoutée ou changée a sa requête Bruno, ses tests d'intégration d'API et un parcours Playwright.
- Binding invariants : `INV-1` (local d'abord), `INV-3` (identité obligatoire), `INV-6` (journal complet)
- Must not change : la configuration de deCONZ et les scripts Domoticz ; le hub n'exécute aucune règle.
- La clé API deCONZ ne paraît jamais dans le journal.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E01-REQ-35 | Allumer une vraie lumière depuis l'API du hub | La lumière s'allume ; état confirmé ; commande au journal | Manuel sur le Pi + test sur faux deCONZ |
| E01-REQ-35 (OKR-3) | 20 commandes sur la lampe Zigbee mesurée sous Domoticz (même méthode qu'OQ-8) | p95 ≤ 160 ms | Relevé sur le Pi |
| E01-REQ-36 | Éteindre la lumière depuis Domoticz | L'état du hub passe à « éteint » en moins de 2 s | Manuel |
| E01-REQ-36 | Redémarrer deCONZ | Le hub se reconnecte et relit les états | Test sur faux deCONZ |
| E01-REQ-38 | Session complète de tests | Aucune requête `POST`/`DELETE` de configuration vers deCONZ | Journal des requêtes du faux deCONZ |
| E01-REQ-51, 52 | Capteur Salon : entrées température, humidité, pression | Une mesure de pièce Salon (température, humidité), pas de pression | Test sur données enregistrées |
| E01-REQ-39 | Inventaire déclaré ; un équipement non déclaré | Chaque équipement a pièce et libellé ; l'autre est « hors inventaire » | Test d'intégration |

Verify: depuis l'API locale du hub, une vraie lumière s'allume, avec un p95 ≤ 160 ms sur 20 commandes ; rallumée depuis Domoticz, son état suit dans le hub.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, section Requirements
- adr — docs/architecture/adr/0006-deconz-transitoire.md
- existant — https://github.com/vzwingma/deCONZ-rest-plugin (branche deploy)
- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/inventaire-parite.md, sections Équipements, Groupes

## Notes

- L'adaptateur deCONZ reste le repli si la bascule Zigbee échoue (OQ-9) : il ne doit pas dépendre du simulateur ni être retiré en E04.
