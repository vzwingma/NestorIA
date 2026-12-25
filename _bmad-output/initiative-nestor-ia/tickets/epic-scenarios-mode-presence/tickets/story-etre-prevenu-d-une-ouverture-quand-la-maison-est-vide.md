---
id: 5
type: story
title: "Être prévenu d'une ouverture quand la maison est vide"
parent: epic-scenarios-mode-presence
covers: [E03-REQ-30, E03-REQ-79, E03-REQ-80, E03-REQ-81, E03-REQ-82, E03-REQ-83, E03-REQ-84]
okrs: [OKR-1]
invariants: [INV-1, INV-11]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/epic-scenarios-mode-presence.md, _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md]
after: [3, "1.3", "6.5"]
refined: true
hitl: true
risk: medium
---

# Être prévenu d'une ouverture quand la maison est vide

## Description

Quand la famille est absente, l'ouverture d'un balcon ou de la fenêtre de la chambre prévient les téléphones aussitôt, et sa fermeture aussi. Pour la porte, le hub attend 1 minute : si un téléphone retrouve le Wi-Fi, c'est un retour et rien ne part. À la maison, seules les ouvertures oubliées préviennent. Une personne coupe le script des ouvertures de Domoticz à la mise en service.

## Requirements

- **E03-REQ-30 (OKR-1) — Parité tracée :** WHEN le hub reproduit un script dzVents, la suite de tests shall contenir un test qui cite ce script.
- **E03-REQ-79 — Passage maison vide :** WHILE la présence est Absents, WHEN une ouverture surveillée s'ouvre ou se ferme, le hub shall prévenir les téléphones, après l'attente de retour déclarée pour cette ouverture.
- **E03-REQ-80 — Retour à la maison :** IF la présence passe à Présents pendant l'attente de retour, THEN le hub shall ne rien signaler.
- **E03-REQ-81 — Passage consultable :** WHEN le hub signale une ouverture maison vide, le hub shall ouvrir une alerte et la résoudre à la fermeture.
- **E03-REQ-82 — Passage bref ou coupure :** IF l'ouverture se referme avant l'envoi, THEN le hub shall envoyer une seule notification avec les deux heures.
- **E03-REQ-83 — Texte neutre :** Le hub shall n'écrire dans la notification ni la présence ni que la maison est vide.
- **E03-REQ-84 — Présence non établie :** WHILE la présence est Présents ou inconnue, le hub shall ne signaler aucun passage.

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord : le hub décide sans internet, seul l'envoi en dépend), `INV-11` (règles déterministes)
- Must not change : l'alerte `ouverture_oubliee`, ses délais et ses rappels ; les familles `pannes` et `a_surveiller` ; le calcul de la présence.
- Must not change : aucun équipement n'est commandé ; `ouvertures` n'importe que `modele` et `alertes`.
- Non-goal : nouvelle route, nouvel écran, nouvel APK ; alerte au départ avec une fenêtre ouverte ; système d'alarme ; Signal.
- Livrables de test (E01-REQ-46 à 48) : Bruno et Playwright sur `GET /api/v1/alertes` avec le nouveau type.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E03-REQ-79, 30 | Absents, balcon ouvert, puis fermé | Deux envois sonores, même étiquette | Test citant `Devices_Ouvertures.lua` |
| E03-REQ-79 | Absents, porte ouverte 59 s, puis 60 s | Rien ; un envoi | Test |
| E03-REQ-80 | Absents, porte ouverte, Présents à 40 s | Aucune alerte `ouverture_maison_vide`, aucun envoi | Test |
| E03-REQ-81 | Alerte ouverte, puis fermeture après un retour | Alerte résolue, `refermeeLe` rempli ; envoi sans son | Test, Playwright |
| E03-REQ-81 | Ouverture en Présents, fermeture en Absents | Alerte résolue sans `depuis` ; un envoi « refermé » | Test |
| E03-REQ-82 | Porte ouverte puis fermée pendant l'attente | Un seul envoi, deux heures | Test |
| E03-REQ-82 | Internet coupé pendant l'ouverture et la fermeture ; retour à 1 h, puis à 25 h | Un envoi ; aucun | Test |
| E03-REQ-83 | Texte de chaque envoi | Ni « vide », ni « absent », ni nom de personne | Test |
| E03-REQ-84 | Présents ; inconnue ; invité déclaré présent, seul | Aucun signalement | Test, intégration |
| AD-47 | Redémarrage, balcon déjà ouvert, Absents | Aucun signalement ; à la fermeture, un « refermé » | Test |
| AD-47 | Capteur muet, revenu dans un autre état, Absents | Un signalement | Test |
| AD-48 | L'heure recule de 1 h pendant l'attente | Aucun effet sur l'attente | Test |
| AD-49 | Redémarrage après l'envoi | Aucun second envoi | Test |
| E03-REQ-77 | `attenteRetourSecondes` à -1, puis 601 | Démarrage refusé, fichier et ligne nommés | Tests négatifs |
| E03-REQ-76 | « Laisser ouvert » sur ce type | 422 `sans_rappel` | Test négatif |

Verify: maison vide, un balcon ouvert puis fermé prévient aussitôt, deux fois ; un retour par la porte ne prévient pas ; avec la famille présente, rien avant le délai de l'ouverture oubliée.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/epic-scenarios-mode-presence.md, section Requirements
- architecture — _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md, section Story 5 (AD-47 à AD-50)
- notifications — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, AD-42 à AD-45
- existant — https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Devices_Ouvertures.lua

## Notes

- Decision: 2026-12-25 (VinZ & Caro, « A + C ») — maison vide, chaque ouverture et fermeture prévient ; présents, seuls les oublis.
- Open question: la porte attend-elle 1 min le retour d'un téléphone (AD-48, recommandé), ou prévient-elle aussitôt ?
- Aucun code avant la validation de cette conception par VinZ & Caro.
