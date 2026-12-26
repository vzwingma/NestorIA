---
id: 3
type: story
title: "Piloter la maison de l'extérieur, sur téléphone et sur le web"
parent: epic-application-v1
covers: [E06-REQ-23, E06-REQ-24, E06-REQ-25, E06-REQ-41, E06-REQ-42, E06-REQ-46]
okrs: [OKR-3]
invariants: [INV-1, INV-2, INV-3, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md, _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md, docs/exploitation/deploiement.md]
after: [1, "5.3"]
refined: true
hitl: true
risk: medium
---

# Piloter la maison de l'extérieur, sur téléphone et sur le web

> **Conception validée par VinZ & Caro le 24/12/2026**, mise à jour du hub pendant l'absence comprise.

## Description

Un administrateur ouvre la même application en 4G, dans un navigateur ou sur la tablette, et retrouve la maison. À la maison, le téléphone garde l'accès direct au hub, sans internet. Une personne met à jour les droits AWS de la CI et installe le nouvel APK.

## Requirements

- **E06-REQ-23 — À la maison ou dehors :** WHEN le hub n'est pas joignable en local, l'application shall utiliser l'accès distant sans demander de choix.
- **E06-REQ-24 — Compte Google :** WHEN un administrateur se connecte pour l'accès distant, l'application shall utiliser son compte Google dans le navigateur du téléphone.
- **E06-REQ-25 — Version web :** WHEN un administrateur ouvre la version web, NestorIA shall lui donner les écrans de l'application par l'accès distant.
- **E06-REQ-41 — Tablette :** WHEN un administrateur installe la version web sur la tablette, la version web shall s'ouvrir en plein écran, comme une application.
- **E06-REQ-42 — Tablette, en local ou à distance :** WHILE la tablette est sur le Wi-Fi de la maison, la version web shall utiliser l'accès local, et sinon l'accès distant, sans demander de choix.
- **E06-REQ-46 — Accès visible :** L'application shall indiquer quand elle passe par l'accès distant et, IF la maison ne répond pas, THEN la cause connue.

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord), `INV-2` (aucun port entrant), `INV-3` (identité obligatoire), `INV-6` (journal complet)
- Must not change : l'accès local du téléphone par QR code, et son fonctionnement sans internet.
- Must not change : les écrans de la story 1, hors connexion, bandeau et Réglages.
- Non-goal : appairage par QR code à l'écran et compte propre à la tablette (story 4) ; notifications (story 5) ; mode hors ligne du web ; nom de domaine.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E06-REQ-23 | Hub joignable, puis coupé, puis revenu | Local, distant, puis local, sans question ; aucune commande envoyée deux fois | Playwright ; Wi-Fi et 4G au retour |
| AD-15 | Un autre appareil répond à l'adresse du hub | Aucun jeton envoyé ; accès distant utilisé | Test unitaire |
| E06-REQ-24 | Connexion Google ; compte inconnu ; retour après 1 h | Accueil affiché ; phrase de refus ; jeton renouvelé sans question | Playwright avec faux Cognito, puis contrôle sur téléphone |
| E06-REQ-25 | Version web dans un navigateur, hors de la maison | Mêmes écrans, mêmes commandes confirmées | Playwright, puis contrôle à distance |
| AD-18 | Site ouvert depuis une autre page, script étranger injecté | Affichage et exécution refusés | Contrôle des en-têtes |
| E06-REQ-41 | Installation sur la tablette Android 12 | Icône, plein écran, connexion conservée après fermeture | Contrôle sur la tablette |
| E06-REQ-42 | Tablette sur le Wi-Fi, puis en partage de connexion | Accès local, puis distant | Contrôle au retour (étape C) |
| E06-REQ-46 | Hub coupé d'internet, hub ancien, appareil sans réseau | Trois phrases différentes ; aucune lecture automatique avec un hub ancien | Playwright |
| OKR-3 | 100 commandes de lumière en 4G | p95 appui → état affiché < 2 s | Mesure à la recette |

Verify: en 4G, le téléphone, le navigateur d'un PC et la tablette montrent la maison et allument une vraie lumière, visible dans Domoticz Ext ; de retour sur le Wi-Fi, internet coupé, le téléphone la commande encore.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, section Requirements
- conception — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, section Story 3 (AD-15 à AD-20)
- accès distant — _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md, section Story 3

## Notes

- Decision: 2026-12-24 (VinZ & Caro) — travail à distance ; priorité aux applications mobile et web.
- Decision: 2026-12-24 (VinZ & Caro) — sur écran large en paysage (web et tablette Galaxy Tab S6), le plan est à gauche sur les deux tiers et la pièce choisie dans un panneau à droite ; la mire de connexion n'est plus en pleine largeur.
- Assumption: la connexion, le web et l'installation sur la tablette arrivent en étape A, sans toucher au Pi ; la maison s'affiche à partir de l'étape B ; l'accès local de la tablette attend le retour.
- Assumption: la tablette porte le compte de la personne qui s'y connecte, jusqu'à la story 4.
