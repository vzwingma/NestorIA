---
id: 12
type: story
title: "Piloter un groupe de volets ou de lumières"
parent: epic-application-v1
covers: [E06-REQ-111, E06-REQ-112, E06-REQ-113, E06-REQ-114, E06-REQ-115, E06-REQ-116]
okrs: [OKR-4]
invariants: [INV-3, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md]
after: [1]
refined: true
hitl: false
risk: low
---

# Piloter un groupe de volets ou de lumières

> **Conception validée par VinZ & Caro** (réponses du 28/12/2026, « construit » le 31/12/2026).

## Description

Sur la vue Maison, la tuile d'un groupe montre ses volets et dit quand il est mixte. Son panneau commande tout le groupe et donne l'état de chaque membre.

## Requirements

- **E06-REQ-111 — Chaque volet sur la tuile :** WHERE une tuile représente un groupe de volets, l'application shall montrer l'icône d'état de chacun de ses volets.
- **E06-REQ-112 — Groupe mixte écrit :** WHILE les membres disponibles d'un groupe diffèrent (ouverture, position ou allumage), l'application shall écrire « Mixte » sur sa tuile.
  Précision du 02/01/2027 : des positions de volets à 1 % près sont la même valeur.
- **E06-REQ-113 — Piloter un groupe comme une unité :** WHEN une personne fait un appui long sur un groupe, l'application shall ouvrir son panneau et envoyer la valeur choisie à tout le groupe.
- **E06-REQ-114 — Membres visibles :** WHILE le panneau d'un groupe est ouvert, l'application shall afficher au-dessus de la commande le nombre de membres pilotés et l'état de chacun.
- **E06-REQ-115 — Actions sur tout le groupe :** Le panneau d'un groupe shall proposer « Tout fermer », « Tout entrouvrir » et « Tout ouvrir » pour des volets, « Tout éteindre » et « Tout allumer » pour des lumières.
- **E06-REQ-116 — Pas de devinette :** WHEN une personne fait un appui simple sur un groupe mixte, l'application shall ouvrir son panneau sans rien commander.

## Invariants & Boundaries

- Binding invariants : `INV-3` (identité obligatoire), `INV-6` (journal complet, tenu par le hub)
- Must not change : le hub, l'API, la configuration ; l'appui simple sur un groupe non mixte ; « Tout éteindre » et « Fermer les volets ».
- Non-goal : créer ou modifier des groupes ; deviner l'action d'un groupe mixte.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E06-REQ-111, 112 | Volets ouvert et fermé ; positions 90 et 10 % | Une icône par volet ; « Mixte : … » | Test unitaire, Playwright |
| E06-REQ-113, 115 | Appui long, « Tout fermer » | Une commande de groupe, position 0 | Playwright |
| E06-REQ-114 | Membre coupé au mur | Listé, non compté | Test unitaire, capture |
| E06-REQ-116 | Appui simple sur un groupe mixte | Panneau ouvert, aucune commande | Playwright |

## References

- conception — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, section Story 12 (AD-92 à AD-95)

## Notes

- Decision: 2026-12-28 (VinZ & Caro, sur carte) — groupe de volets mixte : un appui ouvre le panneau, au lieu de l'action « la plus probable » demandée d'abord.
- Decision: 2026-12-28 (VinZ & Caro) — même règle pour les lumières ; un appui qui commande un groupe se fait sans confirmation.
