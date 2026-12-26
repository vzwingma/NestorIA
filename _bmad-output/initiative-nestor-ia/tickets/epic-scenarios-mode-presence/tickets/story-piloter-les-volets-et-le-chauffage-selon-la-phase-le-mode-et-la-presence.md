---
id: 4
type: story
title: "Piloter les volets et le chauffage selon la phase, le mode et la présence"
parent: epic-scenarios-mode-presence
covers: [E03-REQ-26, E03-REQ-29, E03-REQ-30, E03-REQ-35, E03-REQ-36, E03-REQ-37, E03-REQ-38, E03-REQ-42, E03-REQ-43, E03-REQ-44, E03-REQ-45, E03-REQ-46, E03-REQ-58, E03-REQ-59, E03-REQ-60, E03-REQ-61]
okrs: [OKR-1, OKR-2]
invariants: [INV-1, INV-6, INV-11]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/epic-scenarios-mode-presence.md, _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md, docs/architecture/adr/0011-scenarios-declares-dans-la-configuration.md]
after: [2, "epic-tydom-natif"]
refined: true
hitl: true
risk: high
---

# Piloter les volets et le chauffage selon la phase, le mode et la présence

## Description

Les volets et la consigne du chauffage suivent la journée sans Domoticz : chauffage avant le lever, chambres entrouvertes au Réveil, volets ouverts le jour et fermés le soir. Les valeurs dépendent de la présence, du mode et de l'Été ; un changement n'ajuste que ce qui doit l'être, sans défaire un réglage manuel. Cinq scénarios remplacent les scènes de Domoticz. Étape humaine : couper ces scènes avant le déploiement.

## Requirements

- **E03-REQ-26 — Commande manuelle :** WHEN une personne commande un équipement, le hub shall conserver cet état jusqu'au prochain scénario qui vise cet équipement.
- **E03-REQ-29 (OKR-2) — Exécution mesurée :** WHEN un scénario s'exécute, le hub shall journaliser l'heure prévue, l'heure réelle et le résultat.
- **E03-REQ-30 (OKR-1) — Parité tracée :** WHEN le hub reproduit un script dzVents, la suite de tests shall contenir un test qui cite ce script.
- **E03-REQ-35 — Préparation du chauffage :** WHEN le Petit matin commence avec l'Été inactif, le hub shall appliquer la consigne du matin propre à la présence.
- **E03-REQ-36 — Préparation en été :** WHEN le Petit matin commence avec l'Été actif, le hub shall ne pas modifier la consigne du thermostat.
- **E03-REQ-37 — Réveil :** WHEN le Réveil commence avec Présents, hors mode Vacances, le hub shall pré-ouvrir les volets des deux chambres, sans refermer un volet plus ouvert.
- **E03-REQ-38 — Journée :** WHEN la Journée commence, le hub shall placer les volets du salon et des chambres au niveau du mode, de l'Été et de la présence.
- **E03-REQ-42 — Fermeture du soir :** WHEN la Soirée commence, le hub shall fermer chaque volet au niveau du soir sans en rouvrir aucun.
- **E03-REQ-43 — Consigne de nuit :** WHEN la Nuit commence, le hub shall appliquer la consigne du soir propre à la présence.
- **E03-REQ-44 — Rejeu sur la présence :** WHEN la présence change, le hub shall appliquer les valeurs de la phase en cours qui changent avec elle.
- **E03-REQ-45 — Rejeu au changement de réglage :** WHEN le mode ou l'Été change, le hub shall appliquer les valeurs de la phase en cours qui changent avec lui.
- **E03-REQ-46 — Variante absente :** IF un paramètre n'a pas de variante pour le mode, l'Été ou la présence, THEN le hub shall utiliser sa valeur de base.
- **E03-REQ-58 — Réglage manuel gardé :** IF un changement de présence, de mode ou d'Été laisse la valeur d'une action identique, THEN le hub shall ne pas commander l'équipement.
- **E03-REQ-59 — Hors gel :** WHILE le mode est Vacances et la présence Absents, le hub shall appliquer la consigne hors gel aux phases qui règlent le chauffage.
- **E03-REQ-60 — Chauffage arrêté :** IF le thermostat est arrêté hors du hub, THEN le hub shall ne pas envoyer la consigne d'un scénario et journaliser le refus.
- **E03-REQ-61 — Valeur retenue :** Le hub shall publier, pour chaque action de volet ou de chauffage, la valeur retenue pour la présence, le mode et l'Été du moment.

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord), `INV-6` (journal complet), `INV-11` (règles déterministes)
- Must not change : les six scénarios d'éclairage et leur comportement ; le calcul de la phase, le mode, l'Été et la présence ; les routes de commande.
- Must not change : les règles de `scenarios.yaml` déjà validées ; le vocabulaire s'étend seulement.
- Non-goal : chauffe-eau ; rattrapage d'une phase manquée et nouvelle tentative (AD-22) ; écran, notification et changement d'une valeur par l'application (E06) ; alertes d'ouverture (story 3).
- Livrables de test (E01-REQ-46 à 48) : requête Bruno, tests d'intégration et parcours Playwright pour la route changée, `GET /api/v1/scenarios`.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E03-REQ-35, 36, 30 | Petit matin, Présents, puis Absents ; puis Été actif | 21 °C ; 17 °C ; aucune commande | Test citant `Scene_0_PreparationChauffage.lua` |
| E03-REQ-37, 30 | Réveil, chambres à 0 % et 40 % ; puis Absents ; puis Vacances | 10 % et inchangé ; aucune commande ; aucune commande | Test citant `Scene_1_Reveil.lua` |
| E03-REQ-38, 46, 30 | Journée : les huit cas de présence, mode et Été | Niveaux du tableau de l'arch-epic ; Absents en Normal prend la valeur de base | Test sur table citant `Scene_2a`, `2b` et `2c` |
| E03-REQ-42, 30 | Soirée, volets à 0, 50 et 100 % ; puis Été, volets à 5 et 100 % | 0 % sans commander le premier ; 5 % inchangé et 10 % | Test citant `Scene_3_Soiree.lua` |
| E03-REQ-42 | Soirée, volet en course vers 0 % ; volet de position inconnue | Non commandé ; commandé à 0 % | Test |
| E03-REQ-43, 59, 30 | Nuit, Présents ; Absents ; Vacances et Absents | 19 ; 17 ; 10 °C | Test citant `Scene_4_Nuit.lua` |
| E03-REQ-44, 58, 30 | Normal, Journée, un volet fermé à la main ; départ, puis retour | Aucun volet commandé ; 17 °C, puis 21 °C | Test citant `Device_Presence_Domicile.lua` |
| E03-REQ-44, 30 | Soirée sans départ ; départ puis retour en Soirée ; retour en Nuit | Aucune commande ; 17, puis 19 °C ; 19 °C | Test citant `Device_Presence_Domicile.lua` |
| E03-REQ-45, 30 | Journée : Été activé, puis désactivé ; Vacances maison vide, puis Normal | 10 %, puis 100 % ; 20 % et 10 °C, puis 100 % et 17 °C | Test citant `Device_Mode_Domicile.lua` |
| E03-REQ-45 | Retour en Normal à 9 h, qui fait commencer la Journée | Une seule commande par volet | Test |
| E03-REQ-26 | Volet rouvert à 21 h ; consigne réglée à 20 h | Aucun volet commandé avant la Journée ; consigne tenue jusqu'à la Nuit | Test |
| E03-REQ-29 | Scénario de phase, puis rejeu, puis rejeu sans effet | Une ligne `scenario`, une ligne `rejeu:presence`, aucune ligne | Test de contrat |
| E03-REQ-60 | `regime: arret` au début de la Nuit | Rien n'est envoyé ; `refus`, `thermostat_arrete` | Test négatif, fausse box |
| E03-REQ-61 | Lecture des scénarios, présents, puis absents en Vacances | `valeurRetenue` 100, puis 20 | Intégration, Bruno, Playwright |
| Configuration | Position 101, consigne 9, variante d'une autre capacité, variantes identiques, `rejeu` sur une lumière | Démarrage refusé, fichier et ligne nommés | Tests négatifs |
| AD-16, AD-22 | Départ sans heure sûre ; hub arrêté au début de la Soirée ; redémarrage en Soirée | Aucun rejeu ; ligne `manque` ; aucune commande | Test |
| INV-1, 11 | Pile sans internet, faux Tydom | L'activation de l'Été en Journée baisse les volets simulés | Playwright |

Verify: une semaine sans les scènes de Domoticz : volets et consignes suivent chaque phase ; un départ puis un retour changent la consigne sans bouger un volet réglé à la main ; aucun volet ne se rouvre le soir.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/epic-scenarios-mode-presence.md, section Requirements
- architecture — _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md, section Story 4 (AD-19 à AD-25)
- adr — docs/architecture/adr/0011-scenarios-declares-dans-la-configuration.md
- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md, sections Parcours (UJ-1 à UJ-3, UJ-6), Décisions reportées et risques (OQ-2, OQ-13)
- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/inventaire-parite.md, section Paramètres actuels des scénarios

## Notes

- Decision: 2026-12-23 (VinZ & Caro) — cette story passe avant la bascule Zigbee2MQTT.
- Decision: 2026-12-23 (VinZ & Caro) — hors gel à 10 °C, « notamment en Vacances & Absents ». 2026-12-22 — le volet de l'enfant suit les mêmes règles que les autres.
- Decision: 2026-12-23 (VinZ & Caro) — retour pendant la Soirée : 19 °C, comme Domoticz.
- Decision: 2026-12-23 (VinZ & Caro) — simple absence, hors Vacances : 17 °C.
- Decision: 2026-12-23 (VinZ & Caro) — Vacances et Été prennent effet tout de suite.
- Decision: 2026-12-26 (VinZ & Caro) — le Réveil entrouvre les chambres à 10 %, et non 5 %.
- La fusion de la PR 105 vaut validation de la conception ; aucun code avant.
