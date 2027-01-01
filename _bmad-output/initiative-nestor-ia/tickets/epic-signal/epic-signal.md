---
type: epic
title: "Parler à la maison par Signal"
parent: initiative-nestor-ia
covers: [E11, CAP-10]
okrs: [OKR-6]
invariants: [INV-1, INV-2, INV-3, INV-6, INV-9]
sources:
  - _bmad-output/initiative-nestor-ia/initiative-nestor-ia.md
  - _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md
  - docs/architecture/adr/0029-signal-cli-sur-le-raspberry-pi.md
companions:
  - ../epic-assistant-ia/arch-epic-assistant-ia/arch-epic-assistant-ia.md
after: []
refined: true
risk: high
---

# Parler à la maison par Signal

> **En repli depuis le 01/01/2027.** VinZ & Caro essaient d'abord [Muse en lecture seule](../epic-assistant-ia/arch-epic-essai-muse/arch-epic-essai-muse.md). Aucun code écrit.

## Description

La maison a son propre compte Signal, avec le numéro dédié de VinZ & Caro. Chacun lui écrit depuis son téléphone, à la maison ou dehors, et elle répond. L'assistant IA (E09) se branche ensuite sur cette conversation.

## Outcome

Les deux adultes parlent à la maison dans l'application de messagerie qu'ils utilisent déjà, sans rien installer.

## Requirements

- **E11-REQ-01 — Réponse :** WHEN une personne associée écrit à la maison, NestorIA shall lui répondre dans la même conversation.
- **E11-REQ-02 — Association :** WHEN une personne envoie un code d'association valide, NestorIA shall relier son compte Signal à son profil.
- **E11-REQ-03 — Inconnus :** IF un expéditeur n'est pas associé, THEN NestorIA shall ignorer son message sans lui répondre.
- **E11-REQ-04 — Clé changée :** IF la clé de sécurité d'une personne associée change, THEN NestorIA shall refuser ses demandes jusqu'à une nouvelle association.
- **E11-REQ-05 — Message ancien :** IF un message a plus de 2 minutes à sa réception, THEN NestorIA shall ne rien exécuter et le dire.
- **E11-REQ-06 — Canal en panne :** IF Signal ne répond plus depuis 1 heure alors qu'internet marche, THEN le hub shall ouvrir une alerte.
- **E11-REQ-07 — Numéros :** NestorIA shall garder les numéros de téléphone hors du dépôt, des logs, du journal et de l'API.
- **E11-REQ-08 — Mémoire :** WHILE Signal est en service, le Raspberry Pi shall garder au moins 150 Mo de mémoire disponible.
- **E11-REQ-09 — Indépendance :** WHILE Signal est arrêté, le hub shall fonctionner comme avant.

## Story Coverage Matrix

| Story | Chunky Vertical Slice | Requirements Covered | Binding Invariants | OKRs Moved |
| --- | --- | --- | --- | --- |
| **S1** | Recevoir l'état de la maison par Signal | E11-REQ-01 à 09 | INV-1, INV-2, INV-3, INV-6, INV-9 | OKR-6 |

## Done when

- Chaque adulte écrit « maison » depuis son téléphone, hors du Wi-Fi, et reçoit l'état de la maison.
- La mémoire disponible du Raspberry Pi reste au-dessus de 150 Mo pendant 24 heures.

## Boundaries

- Non-goal : alertes par Signal ; elles restent sur Firebase ([ADR-0019](../../../../docs/architecture/adr/0019-notifications-envoyees-par-le-hub-firebase.md)).
- Non-goal : invités, groupes Signal, photos et messages vocaux.
- Touch point : commandes et questions ; owner: epic-assistant-ia.

## References

- conception — _bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/arch-epic-assistant-ia/arch-epic-assistant-ia.md, AD-1 à AD-5
- adr — docs/architecture/adr/0029-signal-cli-sur-le-raspberry-pi.md

## Notes

- Decision: 2027-01-01 (VinZ & Caro) — numéro dédié disponible ; commencer par l'IA et la communication par Signal, l'application ensuite.
