---
id: 3
type: story
title: "Connaître la présence et la connexion par la Freebox"
parent: epic-socle-du-hub
covers: [E01-REQ-16, E01-REQ-17, E01-REQ-18, E01-REQ-19, E01-REQ-20, E01-REQ-21, E01-REQ-22, E01-REQ-23, E01-REQ-24, E01-REQ-49, E01-REQ-50, E01-REQ-54]
okrs: [OKR-1, OKR-5]
invariants: [INV-1, INV-2, INV-11]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, docs/architecture/architecture.md]
after: [1]
refined: true
hitl: true
risk: medium
---

# Connaître la présence et la connexion par la Freebox

## Description

Le hub reprend les scripts Freebox_login, Freebox_LAN_statuts, Freebox_statut et Devices_Telephones : présence Présents / Absents d'après les téléphones, connexion internet, statut du Player Freebox, alertes, état conservé au redémarrage. Conception : arch-epic, section Story 3 (AD-23 à AD-31). Les alertes créées ici servent à la story 4. Étape humaine : valider l'autorisation du hub sur l'écran de la Freebox et déclarer les téléphones.

## Requirements

- **E01-REQ-16 — Autorisation Freebox :** WHEN un administrateur valide l'autorisation sur la Freebox, le hub shall conserver le jeton d'application dans un fichier chiffré.
- **E01-REQ-17 — Départ :** WHEN la Freebox ne voit plus aucun téléphone déclaré connecté au Wi-Fi, le hub shall passer la présence à Absents sous 30 s. Le délai part du moment où la Freebox constate le départ (AD-23).
- **E01-REQ-18 — Retour :** WHEN un téléphone déclaré réapparaît sur le réseau, le hub shall passer la présence à Présents.
- **E01-REQ-19 — Connexion internet :** IF la Freebox signale une perte de la connexion internet, THEN le hub shall ouvrir une alerte.
- **E01-REQ-20 — Player joignable :** Le hub shall publier le statut joignable ou injoignable du Player Freebox, sans ouvrir d'alerte ; il ne devient injoignable qu'après 15 min d'absence continue (AD-30).
- **E01-REQ-21 — Freebox muette :** IF l'API de la Freebox ne répond plus, THEN le hub shall conserver la dernière présence connue.
- **E01-REQ-22 — Alerte Freebox muette :** IF l'API de la Freebox ne répond plus, THEN le hub shall ouvrir une alerte.
- **E01-REQ-22 — Autorisation refusée :** IF le jeton d'application est absent, illisible, refusé ou révoqué, THEN le hub shall ouvrir une alerte d'autorisation à la place de l'alerte Freebox muette (AD-26, AD-28).
- **E01-REQ-23 — Redémarrage :** WHEN le hub redémarre, le hub shall restaurer la présence et les états connus sans envoyer de commande aux équipements.
- **E01-REQ-49 — Mesures techniques :** Le hub shall publier la Freebox et le Player Freebox comme mesures techniques, d'état normale, dégradée ou injoignable, distinctes des équipements.
- **E01-REQ-50 — Statuts :** Le hub shall publier la présence comme statut calculé, distinct des équipements.
- **E01-REQ-54 — Horloge non synchronisée :** IF l'horloge du Raspberry Pi n'est pas synchronisée au démarrage, THEN le hub shall ouvrir une alerte.
- **E01-REQ-24 — Fin d'alerte :** WHEN la condition d'une alerte disparaît, le hub shall passer l'alerte à résolue.
- **E01-REQ-24 — Pas de doublon :** WHILE une alerte est ouverte, le hub shall ne pas ouvrir une seconde alerte pour la même condition.

## Invariants & Boundaries

- Livrables de test (E01-REQ-46 à 48, mis en place par la story 1) : chaque route ajoutée ou changée a sa requête Bruno, ses tests d'intégration d'API et un parcours Playwright.
- Binding invariants : `INV-1` (local d'abord), `INV-2` (aucun port entrant : le hub appelle la Freebox en local), `INV-11` (règles déterministes)
- Must not change : la présence ne déclenche aucune action sur les équipements (rejeu de la phase en E03, invités en E07).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E01-REQ-16 | Autorisation validée sur la Freebox | Jeton présent, illisible en clair dans le fichier | Manuel + test |
| E01-REQ-17, 18 | Liste LAN simulée : dernier téléphone déconnecté puis revenu | Absents sous 30 s, puis Présents | Test sur fausse Freebox |
| E01-REQ-49, 50 | Lecture de l'API | Freebox et Player en mesures techniques, présence en statut, aucune dans les équipements | Test de contrat |
| E01-REQ-54 | Démarrage avec horloge non synchronisée | Alerte ouverte | Test |
| E01-REQ-19, 24 | Connexion internet coupée puis rétablie | Alerte ouverte une seule fois, puis résolue | Test sur fausse Freebox |
| E01-REQ-20 | Player éteint depuis 15 min | Statut « injoignable », aucune alerte | Test |
| E01-REQ-20 | Player absent moins de 15 min, puis revenu | Statut « normale » inchangé, aucune ligne de log | Test |
| E01-REQ-22 | Jeton refusé par la Freebox | Alerte « non autorisée » seule, nouvel essai 5 min plus tard | Test sur fausse Freebox |
| E01-REQ-21, 22 | Freebox sans réponse | Présence conservée ; alerte ouverte | Test négatif |
| E01-REQ-23 | Redémarrage en Absents | Absents restauré ; aucun message vers les équipements | Test d'intégration |

Verify: le téléphone d'un administrateur quitte le Wi-Fi : Absents sous 30 s ; il revient : Présents ; après redémarrage du hub, la présence est conservée.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, section Requirements
- architecture — docs/architecture/architecture.md, section 2 (familles Freebox, Mode et présence)
- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md, sections UJ-2, UJ-6

## Notes

- Decision: 2026-12-23 (VinZ & Caro ; REPLAN) — délai de 15 min avant de déclarer le Player injoignable : il basculait toutes les 2 à 8 min dans les logs du Pi (E01-REQ-20, AD-30). La story reste `done`.
- Decision: 2026-12-22 (VinZ & Caro, recette) — le log de présence donne le nombre de téléphones connectés et leurs noms, jamais les adresses (AD-24).
- Decision: 2026-12-19 (revue du PRD, OQ-11) — passage en Absents sous 30 s sur le statut de connexion Freebox, sans bouton manuel ; Freebox injoignable : la présence ne change pas.
- La relecture de la phase après l'horloge synchronisée relève d'E03 (OQ-15).
- Decision: 2026-12-21 (VinZ & Caro) — conception validée (AD-23 à AD-31) ; le Player Freebox remplace la TV ; pas de répéteur Wi-Fi.
