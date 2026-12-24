---
id: 3
type: story
title: "Consulter et piloter toute la maison à distance"
parent: epic-acces-distant
covers: [E05-REQ-23, E05-REQ-24, E05-REQ-25, E05-REQ-39, E05-REQ-40, E05-REQ-43]
okrs: [OKR-3]
invariants: [INV-1, INV-3, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/epic-acces-distant.md, _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md, docs/architecture/adr/0015-api-locale-relayee-a-distance.md, docs/hub/api.md, docs/exploitation/deploiement.md, deploy/aws/distant.yaml]
after: [2]
refined: true
hitl: true
risk: high
---

# Consulter et piloter toute la maison à distance

> **Conception validée par VinZ & Caro le 24/12/2026**, mise à jour du hub pendant l'absence comprise.

## Description

Un administrateur connecté avec Google lit l'état de toute la maison et commande lumières, volets, chauffage, groupes et mode depuis l'extérieur. L'API distante transmet les requêtes de l'API locale au hub. Une personne valide la fusion qui met à jour le hub du Pi.

## Requirements

- **E05-REQ-23 — État distant :** WHEN un administrateur consulte la maison à distance, l'API distante shall renvoyer l'état des équipements, des groupes et des mesures.
- **E05-REQ-24 — Alertes distantes :** WHEN un administrateur consulte les alertes à distance, l'API distante shall renvoyer les alertes du hub.
- **E05-REQ-25 — Groupes à distance :** WHEN un administrateur commande un groupe à distance, le hub shall appliquer la commande à chaque membre du périmètre distant.
- **E05-REQ-39 — État des services AWS :** Le hub shall publier l'état de l'API distante et de la connexion aux comptes comme mesures techniques.
- **E05-REQ-40 — Service AWS en panne :** IF l'API distante ou la connexion aux comptes est en panne alors que la liaison avec AWS fonctionne, THEN le hub shall ouvrir une alerte.
- **E05-REQ-43 — Hub trop ancien :** IF le hub ne sait pas traiter une demande distante, THEN l'API distante shall répondre « hub_a_mettre_a_jour » sans rien exécuter.

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord), `INV-3` (identité obligatoire), `INV-6` (journal complet)
- Must not change : les routes et les réponses actuelles de l'API locale ; le hub gagne `GET /api/v1/maison`.
- Must not change : les données de `/donnees`, `config/` et les variables de Portainer, tant que le Pi n'est pas accessible.
- Must not change : les scénarios, les passerelles deCONZ et Tydom.
- Non-goal : écrans et version web (story 3 d'E06) ; appairage et HTTPS local (story 4) ; historique (story 6).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E05-REQ-23 | Lecture de `/maison` à distance, puis en local | Même corps ; aucune adresse MAC ou IP, aucun jeton | Test d'intégration, pile sans internet |
| E05-REQ-24 | Une panne simulée, lue à distance | Alerte ouverte avec sa gravité | Test d'intégration |
| E05-REQ-25 | Groupe de lumières, puis groupe de volets, dont un membre en échec | Résultat par membre, 207 ; une ligne de journal par membre et une pour le groupe, origine « distante » | Test d'intégration |
| AD-20 | Chaque route de la table du hub, par le canal distant | Routes ouvertes traitées ; `configuration`, `journal`, `hors-inventaire` et `supervision/zigbee` refusées par `hors_perimetre_distant` | Test unitaire |
| AD-21 | Box Tydom qui répond en 5 s ; commande arrivée après 4 s | Volet accepté ; commande refusée, rien d'exécuté | Test d'intégration |
| E05-REQ-43 | Hub en service, API distante nouvelle | 503 `hub_a_mettre_a_jour`, aucun équipement commandé | Test unitaire, puis contrôle à distance à l'étape A |
| AD-24 | Erreur provoquée dans le traitement distant | `erreur_interne` ; le hub continue de servir en local | Test unitaire |
| AD-24 | Fichiers modifiés par la PR de l'étape A | Aucun dans `CHEMINS_PUBLICATION` | Contrôle à la revue |
| E05-REQ-39, 40 | API distante, puis Cognito, simulés en panne | Mesure `injoignable`, alerte après 3 échecs, résolue au retour ; aucune alerte si la liaison est coupée | Test d'intégration ; contrôle au retour |
| OKR-3 | 100 commandes et 100 lectures depuis le réseau mobile | Commandes p95 < 1 s ; délai des lectures relevé | Mesure à la recette |

Verify: en 4G, l'état de chaque pièce correspond à Domoticz Ext ; une lumière, un volet et un groupe commandés de loin changent aussi dans Domoticz Ext ; le journal du hub, relu au retour, montre l'auteur et l'origine « distante ».

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/epic-acces-distant.md, section Requirements
- architecture — _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md, section Story 3 (AD-19 à AD-24)
- adr — docs/architecture/adr/0015-api-locale-relayee-a-distance.md

## Notes

- Decision: 2026-12-24 (VinZ & Caro) — travail à distance : le Pi n'est pas accessible de l'extérieur, les états se vérifient par Domoticz Ext ; priorité aux applications mobile et web.
- Assumption: trois étapes. A (AWS) ne touche pas au Pi ; B (hub) le met à jour une fois ; C (E05-REQ-39, 40) attend le retour.
- Decision: 2026-12-24 (VinZ & Caro) — conception validée ; l'étape B met à jour le hub pendant l'absence. Retour le 4 janvier 2027, avec téléphone, tablette et PC.
