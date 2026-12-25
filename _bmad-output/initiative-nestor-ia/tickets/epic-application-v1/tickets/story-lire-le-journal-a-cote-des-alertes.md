---
id: 10
type: story
title: "Lire le journal à côté des alertes"
parent: epic-application-v1
covers: [E06-REQ-97, E06-REQ-98, E06-REQ-99, E06-REQ-100]
okrs: [OKR-5]
invariants: [INV-3, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md, docs/hub/api.md]
after: [2, 9]
refined: true
hitl: false
risk: low
---

# Lire le journal à côté des alertes

> **Conception validée par VinZ & Caro le 25/12/2026.**

## Description

Sur le web et la tablette, l'écran « Alertes » de l'administrateur a deux panneaux : les alertes à gauche, le journal du hub à droite. Le journal dit qui a commandé quoi, ce qu'ont fait les scénarios et ce qui a échoué.

## Requirements

- **E06-REQ-97 — Journal à côté des alertes :** WHERE l'écran est large et en paysage, WHEN un administrateur ouvre l'onglet « Alertes », l'application shall afficher les alertes à gauche et le journal du hub à droite.
- **E06-REQ-98 — Une ligne lisible :** L'application shall écrire pour chaque ligne du journal l'heure, ce qui a été demandé, le résultat et qui l'a demandé, avec les noms de la maison.
- **E06-REQ-99 — Journal sans adresse ni compte à distance :** WHEN le journal est lu par AWS, le hub shall en retirer les adresses, les identifiants d'appareil et les identifiants de compte.
- **E06-REQ-100 — Journal illisible :** IF le journal ne peut pas être lu, THEN l'application shall le dire dans le panneau de droite et garder les alertes à gauche.

## Invariants & Boundaries

- Binding invariants : `INV-3` (identité obligatoire), `INV-6` (journal complet)
- Must not change : l'écran Alertes sur téléphone, sur écran étroit et pour l'utilisateur ; le fichier du journal ; AWS.
- Non-goal : noter au journal la présence, la phase ou les interrupteurs muraux ; recherche et export.
- Touch point : interrupteur des écrans techniques (story 2, AD-29) ; rôles (story 9).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E06-REQ-97 | Administrateur, écran large | Alertes à gauche, journal à droite | Playwright |
| E06-REQ-97 | Écran étroit ; utilisateur ; interrupteur coupé | Alertes seules, aucune requête refusée | Playwright |
| E06-REQ-98 | Commande, groupe, scénario, échec, action inconnue | Une phrase avec les noms ; un groupe sur une ligne | Test unitaire |
| E06-REQ-99 | Même journal lu en local et à distance | À distance, ni adresse, ni appareil, ni `sujet` | Test d'intégration |
| E06-REQ-100 | Le hub refuse ou ne répond pas au journal | Message à droite, alertes à gauche | Playwright |

Verify: sur le site web, une lampe allumée apparaît dans le journal avec « Vous » et son résultat.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, section Requirements
- conception — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, section Story 10 (AD-71 à AD-74)
- maquette — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/mockups/alertes-et-journal.png

## Notes

- Decision: 2026-12-25 (VinZ & Caro) — alertes à gauche et journal à droite sur l'écran Alertes de l'administrateur, version web.
- Decision: 2026-12-25 (VinZ & Caro, sur carte) — le panneau de droite est le journal du hub, pas les alertes terminées.
