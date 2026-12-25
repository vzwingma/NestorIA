---
type: epic
title: "Un invité pilote la maison depuis son téléphone, sans rien installer"
parent: initiative-nestor-ia
covers: [E07, CAP-3, CAP-6]
okrs: [OKR-4]
invariants: [INV-2, INV-3, INV-6, INV-10]
sources:
  - _bmad-output/initiative-nestor-ia/initiative-nestor-ia.md
  - _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md
  - docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md
companions:
  - arch-epic-pass-invite/arch-epic-pass-invite.md
after: []
refined: true
risk: high
---

# Un invité pilote la maison depuis son téléphone, sans rien installer

> **Conception validée par VinZ & Caro le 25/12/2026 : QR code seul.** La story 2 (Google) se construira à leur demande.

## Description

Un administrateur crée un invité depuis la version web, sur un ordinateur ou la tablette. Un QR code s'affiche. L'invité le scanne avec l'appareil photo de son téléphone : une page web s'ouvre, déjà reliée à la maison avec les droits du profil invité. Un invité régulier peut ensuite enregistrer son compte Google, pour retrouver son accès sans nouveau QR code.

## Outcome

Un invité allume une lampe moins d'une minute après la demande, sans application, sans mot de passe et sans aide.

## Requirements

- **E07-REQ-01 — Créer un invité :** WHEN un administrateur crée un invité depuis la version web, le hub shall fournir un code à usage unique, affiché en QR code.
- **E07-REQ-02 — Réservé à l'administrateur :** IF une personne qui n'est pas administrateur crée, liste ou retire un invité, THEN le hub shall refuser la demande.
- **E07-REQ-03 — Entrer sans installer :** WHEN un téléphone ouvre le lien d'un QR code valide, la page web shall s'ouvrir reliée à la maison, avec le rôle invité.
- **E07-REQ-04 — Code périmé :** IF un code a déjà servi ou a plus de 5 minutes, THEN le hub shall le refuser.
- **E07-REQ-05 — Droits de l'invité :** Le hub shall appliquer à un pass invité le rôle `invite`, et aucun autre.
- **E07-REQ-06 — Fin de l'accès :** WHEN la durée choisie est écoulée, le hub shall refuser les requêtes de l'invité.
- **E07-REQ-07 — Retirer un invité :** WHEN un administrateur retire un invité, le hub shall refuser ses requêtes suivantes.
- **E07-REQ-08 — Page de téléphone :** WHILE la personne a le rôle invité, la version web shall garder la mise en page du téléphone, quelle que soit la taille de l'écran.
- **E07-REQ-09 — Pass faux ou inconnu :** IF une requête d'invité arrive sans pass signé par le hub, THEN l'API distante shall la refuser sans interroger la maison.
- **E07-REQ-10 — Journal :** WHEN un invité commande un équipement, le hub shall journaliser l'identifiant de l'invité, son rôle et l'origine « distante ».
- **E07-REQ-11 — Invité présent :** WHILE l'accès d'un invité déclaré présent est actif, le hub shall refuser le passage en Absents.
- **E07-REQ-12 — Enregistrer Google :** WHERE l'invité est régulier, la page web shall proposer d'enregistrer son compte Google.
- **E07-REQ-13 — Revenir avec Google :** WHEN un invité régulier se connecte avec le compte Google enregistré, NestorIA shall lui rendre son accès sans nouveau QR code.
- **E07-REQ-14 — Compte Google non enregistré :** IF un compte Google qui n'est rattaché à aucun invité actif se présente, THEN NestorIA shall lui refuser tout accès.

## Story Coverage Matrix

| Story | Chunky Vertical Slice | Requirements Covered | Binding Invariants | OKRs Moved |
| --- | --- | --- | --- | --- |
| **S1** | Accueillir un invité avec un QR code | E07-REQ-01 à 11 | INV-2, INV-3, INV-6, INV-10 | OKR-4 |
| **S2** | Garder l'accès d'un invité régulier avec son compte Google | E07-REQ-12 à 14 | INV-3, INV-6 | — |

## Done when

- Un téléphone qui n'a jamais vu NestorIA, Android puis iPhone, scanne le QR code et commande une vraie lampe.
- Le même QR code, scanné par un second téléphone, est refusé ; l'invité retiré ne peut plus rien faire.
- Un invité régulier efface les données de son navigateur et retrouve son accès avec Google.

## Boundaries

- Non-goal : accès d'un invité quand internet est coupé.
- Non-goal : périmètre par pièce ou équipement ; l'invité a tout ce que permet son rôle (E06 AD-61 à AD-66).
- Non-goal : créer un invité depuis l'APK du téléphone.
- Non-goal : appairage des téléphones de la famille ; owner: epic-acces-distant (story 4).
- Touch point : rôle invité et ses écrans, livrés par E06 (story 9).

## References

- conception — _bmad-output/initiative-nestor-ia/tickets/epic-pass-invite/arch-epic-pass-invite/arch-epic-pass-invite.md
- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md, sections INV-10, UJ-8, OQ-11
- adr — docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md, section Pass invité

## Notes

- Decision: 2026-12-25 (VinZ & Caro) — la création et l'enrôlement d'un invité se font sur le web ou la tablette, depuis un profil administrateur, qui affiche un QR code. L'invité le scanne avec l'appareil photo de son téléphone, et une page web s'ouvre avec le profil invité, commandes comprises.
- Decision: 2026-12-25 (VinZ & Caro) — en bonus, proposer aux invités réguliers d'enregistrer leur compte Google.
- Assumption: le périmètre choisi par invité, prévu au PRD, est abandonné : VinZ & Caro demandent « le profil invité ». À confirmer par la validation.
- Assumption: durées, présence et invité régulier : proposés dans la conception (AD-5, AD-6, AD-8) ; validés le 25/12/2026.
