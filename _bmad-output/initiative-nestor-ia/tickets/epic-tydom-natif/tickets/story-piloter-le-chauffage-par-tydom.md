---
id: 2
type: story
title: "Piloter le chauffage par Tydom"
parent: epic-tydom-natif
covers: [E02-REQ-21, E02-REQ-22, E02-REQ-23, E02-REQ-24, E02-REQ-25, E02-REQ-28, E02-REQ-29, E02-REQ-30, E02-REQ-31]
okrs: [OKR-1]
invariants: [INV-1, INV-3, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-tydom-natif/epic-tydom-natif.md, _bmad-output/initiative-nestor-ia/tickets/epic-tydom-natif/arch-epic-tydom-natif/arch-epic-tydom-natif.md]
after: [1]
refined: true
hitl: true
risk: medium
---

# Piloter le chauffage par Tydom

## Description

Un administrateur règle la consigne du thermostat depuis le hub, 10 °C pour le hors gel, et voit la température mesurée. La story reprend Tydom_heat_setPoint et Tydom_heat_getTemp, par la connexion à la box de la story 1. Étape humaine : essayer une consigne de 10 °C sur le vrai thermostat, par Domoticz, avant les commandes, puis faire la recette. Conception : arch-epic d'E02, section « Story 2 : chauffage », AD-3 et AD-12 à AD-16, validée par VinZ & Caro le 23/12/2026.

## Requirements

- **E02-REQ-21 (OKR-1) — Parité tracée :** WHEN le hub reproduit un script Tydom de Domoticz, la suite de tests shall contenir un test qui cite ce script.
- **E02-REQ-22 — Consigne :** WHEN un client commande une consigne, le hub shall transmettre cette température au thermostat par la box.
- **E02-REQ-23 — Température :** WHEN la box publie la température mesurée par le thermostat, le hub shall mettre à jour cette mesure.
- **E02-REQ-24 — Consigne extérieure :** WHEN la consigne change hors du hub, le hub shall publier la nouvelle consigne.
- **E02-REQ-25 — Hors gel :** WHEN un client demande le hors gel, le hub shall envoyer une consigne de 10 °C au thermostat.
- **E02-REQ-28 — Demande en attente :** WHEN la box accepte une commande du thermostat, le hub shall répondre avec la valeur demandée.
- **E02-REQ-29 — Demande sans suite :** IF le thermostat ne confirme pas une demande en 5 min, THEN le hub shall publier ses dernières valeurs reçues.
- **E02-REQ-30 — Thermostat muet :** IF aucune température à jour n'arrive depuis 24 h, THEN le hub shall ouvrir une alerte.
- **E02-REQ-31 — Régime extérieur :** WHEN le régime du thermostat change hors du hub, le hub shall publier le nouveau régime.

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord), `INV-3` (identité obligatoire), `INV-6` (journal complet)
- Livrables de test (E01-REQ-46 à 48) : chaque route changée a sa requête Bruno, ses tests d'intégration d'API et un parcours Playwright.
- Must not change : le comportement des volets, des lumières et de leurs groupes ; la configuration de la box.
- Must not change : aucune consigne automatique par le hub (story 3.4) ; Domoticz continue de régler le chauffage d'ici là.
- Non-goal : arrêt du chauffage par le hub, commande du mode hors gel du thermostat, chauffe-eau, programmation interne du thermostat, commande à distance (story 5.3).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E02-REQ-22, 28 | Consigne 19,5 depuis 17 | `setpoint` 19,5 envoyé ; réponse 202 avec la demande ; puis consigne 19,5 | Test citant Tydom_heat_setPoint |
| E02-REQ-22 | Consigne 9, 31 ou 19,3 ; commande de `regime` | 422, rien n'est envoyé | Test négatif |
| E02-REQ-22 | Box qui refuse, puis box qui se tait | 503, puis 504 après 5 s | Test négatif |
| E02-REQ-23, 24 | La box publie 18,4 °C et une consigne de 21 | Les deux valeurs sont publiées | Test citant Tydom_heat_getTemp |
| E02-REQ-23 | Température périmée ou de -99,9 °C | Valeur ignorée, dernière mesure gardée | Test négatif |
| E02-REQ-25 | Consigne 10, puis 19 | `setpoint` 10, puis 19 envoyés ; rien d'autre | Test sur fausse box |
| E02-REQ-29 | Thermostat qui ne confirme pas | Après 5 min, plus de demande, ancienne consigne | Test, horloge injectée |
| E02-REQ-30 | Aucune température à jour pendant 24 h | `equipement_muet` ouverte, puis résolue au retour | Test, horloge injectée |
| E02-REQ-31 | Chauffage arrêté hors du hub | Régime `arret` publié | Test sur fausse box |
| E02 AD-3 | Journal de la fausse box en fin de tests | Seuls les appels et champs permis | Test |

Verify: internet coupé, une consigne envoyée depuis le hub s'affiche sur le thermostat ; une consigne changée sur le thermostat apparaît dans le hub ; une consigne de 10 °C est acceptée.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-tydom-natif/epic-tydom-natif.md, section Requirements
- architecture — _bmad-output/initiative-nestor-ia/tickets/epic-tydom-natif/arch-epic-tydom-natif/arch-epic-tydom-natif.md (Story 2, AD-3, AD-12 à AD-16)
- existant — https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Tydom_heat_setPoint.lua
- existant — https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Tydom_heat_getTemp.lua

## Notes

- Decision: 2026-12-23 (VinZ & Caro) — hors gel par une consigne de 10 °C (AD-13). Le mode hors gel du thermostat est écarté.
- Decision: 2026-12-23 (VinZ & Caro) — le thermostat est rangé dans le Salon.
- Decision: 2026-12-23 (VinZ & Caro) — chauffe-eau piloté plus tard, hors de cette story : la box n'en expose aucun.
- Assumption: la consigne de notre thermostat est modifiable et va de 10 à 30 °C ; minimum constaté sur le thermostat le 23/12/2026.
- Le build attend la fin de la recette de la story 1 (volets).
