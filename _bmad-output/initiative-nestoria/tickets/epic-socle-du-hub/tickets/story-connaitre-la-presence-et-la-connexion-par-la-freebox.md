---
id: 3
type: story
title: "Connaître la présence et la connexion par la Freebox"
parent: epic-socle-du-hub
covers: [E01-REQ-16, E01-REQ-17, E01-REQ-18, E01-REQ-19, E01-REQ-20, E01-REQ-21, E01-REQ-22, E01-REQ-23, E01-REQ-24]
okrs: [OKR-1, OKR-5]
invariants: [INV-1, INV-2, INV-11]
context: [_bmad-output/initiative-nestoria/tickets/epic-socle-du-hub/epic-socle-du-hub.md, docs/architecture.md]
after: [1]
refined: true
hitl: true
risk: medium
---

# Connaître la présence et la connexion par la Freebox

## Description

Le hub reprend les scripts Freebox_login, Freebox_LAN_statuts, Freebox_statut et Devices_Telephones : présence Présents / Absents d'après les téléphones, connexion internet, statut de la TV, alertes, état conservé au redémarrage. Les alertes créées ici servent à la story 4. Étape humaine : valider l'autorisation du hub sur l'écran de la Freebox et déclarer les téléphones.

## Requirements

- **E01-REQ-16 — Autorisation Freebox :** WHEN un administrateur valide l'autorisation sur la Freebox, le hub shall conserver le jeton d'application dans un fichier chiffré.
- **E01-REQ-17 — Départ :** WHEN aucun téléphone déclaré n'est vu pendant le délai anti faux positif, le hub shall passer la présence à Absents.
- **E01-REQ-18 — Retour :** WHEN un téléphone déclaré réapparaît sur le réseau, le hub shall passer la présence à Présents.
- **E01-REQ-19 — Connexion internet :** IF la Freebox signale une perte de la connexion internet, THEN le hub shall ouvrir une alerte.
- **E01-REQ-20 — TV joignable :** Le hub shall publier le statut joignable ou injoignable de la TV, sans ouvrir d'alerte.
- **E01-REQ-21 — Freebox muette :** IF l'API de la Freebox ne répond plus, THEN le hub shall conserver la dernière présence connue.
- **E01-REQ-22 — Alerte Freebox muette :** IF l'API de la Freebox ne répond plus, THEN le hub shall ouvrir une alerte.
- **E01-REQ-23 — Redémarrage :** WHEN le hub redémarre, le hub shall restaurer la présence et les états connus sans envoyer de commande aux équipements.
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
| E01-REQ-17, 18 | Liste LAN simulée : dernier téléphone absent puis revenu | Absents après le délai, puis Présents | Test sur fausse Freebox |
| E01-REQ-17 | Téléphone absent moins longtemps que le délai | Présence inchangée | Test négatif |
| E01-REQ-19, 24 | Connexion internet coupée puis rétablie | Alerte ouverte une seule fois, puis résolue | Test sur fausse Freebox |
| E01-REQ-20 | TV éteinte | Statut « injoignable », aucune alerte | Test |
| E01-REQ-21, 22 | Freebox sans réponse | Présence conservée ; alerte ouverte | Test négatif |
| E01-REQ-23 | Redémarrage en Absents | Absents restauré ; aucun message vers les équipements | Test d'intégration |

Verify: le téléphone d'un administrateur quitte le Wi-Fi : Absents après le délai ; il revient : Présents ; après redémarrage du hub, la présence est conservée.

## References

- parent — _bmad-output/initiative-nestoria/tickets/epic-socle-du-hub/epic-socle-du-hub.md, section Requirements
- architecture — docs/architecture.md, section 2 (familles Freebox, Mode et présence)
- prd — _bmad-output/initiative-nestoria/prd-nestoria/prd-nestoria.md, sections UJ-2, UJ-6

## Notes

- Assumption: le délai anti faux positif reprend la valeur de Devices_Telephones, relevée au début de la story.
