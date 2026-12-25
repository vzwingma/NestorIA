---
id: 1
type: story
title: "Accueillir un invité avec un QR code"
parent: epic-pass-invite
covers: [E07-REQ-01, E07-REQ-02, E07-REQ-03, E07-REQ-04, E07-REQ-05, E07-REQ-06, E07-REQ-07, E07-REQ-08, E07-REQ-09, E07-REQ-10, E07-REQ-11]
okrs: [OKR-4]
invariants: [INV-2, INV-3, INV-6, INV-10]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-pass-invite/epic-pass-invite.md, _bmad-output/initiative-nestor-ia/tickets/epic-pass-invite/arch-epic-pass-invite/arch-epic-pass-invite.md, docs/architecture/adr/0022-pass-invite-verifie-par-le-cloud-et-le-hub.md, docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md, docs/hub/api.md, docs/hub/modele-donnees.md]
after: ["5.3", "6.3", "6.9"]
refined: true
hitl: true
risk: high
---

# Accueillir un invité avec un QR code

> **Conception validée par VinZ & Caro le 25/12/2026.**

## Description

Un administrateur crée un invité depuis la version web, sur un ordinateur ou la tablette, et choisit la durée de son accès. Un QR code s'affiche 5 minutes. L'invité le scanne avec l'appareil photo de son téléphone : une page web s'ouvre, avec les écrans du téléphone et les droits du profil invité. L'administrateur voit la liste de ses invités et peut en retirer un.

## Requirements

E07-REQ-01 à 11, dans la [fiche de l'epic](../epic-pass-invite.md#requirements).

## Invariants & Boundaries

- Binding invariants : `INV-2` (aucun port entrant), `INV-3` (identité obligatoire), `INV-6` (journal complet), `INV-10` (invité présent, précisé par E07 AD-6)
- Must not change : les accès de la famille, Cognito et le portier, les droits du rôle `invite`.
- Non-goal : compte Google de l'invité (story 2) ; accès sans internet ; périmètre par pièce ; création depuis l'APK.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E07-REQ-01, 03 | Invité créé sur le web, code ouvert dans un autre navigateur | Maison affichée, lampe commandée | Playwright |
| E07-REQ-02 | Création, liste, retrait par un utilisateur puis un invité | 403 `role_insuffisant` | Test négatif |
| E07-REQ-04 | Code réutilisé, vieux de 5 min 1 s, falsifié | `code_invalide`, aucun pass | Test négatif |
| E07-REQ-05 | Pass d'invité sur chaque route du hub | Droits du tableau d'E06 story 9 | Test d'intégration |
| E07-REQ-05 | Pass présenté comme jeton d'appareil, et inversement | Refus | Test négatif |
| E07-REQ-06, 07 | Accès terminé ; invité retiré | Requête suivante refusée | Test d'intégration |
| E07-REQ-08 | Invité sur un écran de 1280 par 800 | Une colonne, 480 points au plus | Playwright |
| E07-REQ-09 | Pass à la signature fausse | Refus, aucun message envoyé au hub | Test de l'API distante |
| E07-REQ-10 | Commande d'un invité | `id` de l'invité, rôle `invite`, origine `distante` au journal | Test d'intégration |
| E07-REQ-11 | Dernier téléphone parti, invité présent actif, puis retiré | Présents, puis Absents | Test d'intégration |
| AD-3 | Code et pass échangés | Absents des journaux d'AWS et du hub | Test |

Verify: sur la vraie maison, un Android et un iPhone scannent chacun leur code et allument une lampe ; le même code, rescanné, est refusé.

## References

- conception — _bmad-output/initiative-nestor-ia/tickets/epic-pass-invite/arch-epic-pass-invite/arch-epic-pass-invite.md, AD-1 à AD-7
- adr — docs/architecture/adr/0022-pass-invite-verifie-par-le-cloud-et-le-hub.md

## Notes

- Decision: 2026-12-25 (VinZ & Caro) — parcours du QR code, dans leur message du jour ; il remplace leurs deux messages précédents, limités au Wi-Fi.
- Decision: 2026-12-25 (VinZ & Caro) — conception validée, durées et case « reste à la maison » comprises ; QR code seul, Google sur demande.
- Decision: 2026-12-25 (VinZ & Caro), après livraison — l'invité n'a pas l'onglet État ; dans Scénarios, seulement la phase en cours et la suivante ; sur un écran étroit, les blocs « Quand quelque chose change » prennent toute la largeur, pour tous.
