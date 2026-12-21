---
id: 2
type: story
title: "Piloter des groupes natifs"
parent: epic-socle-du-hub
covers: [E01-REQ-12, E01-REQ-13, E01-REQ-14, E01-REQ-15]
okrs: [OKR-1]
invariants: [INV-1, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md, _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, docs/architecture/architecture.md]
after: [1, 6]
refined: true
hitl: false
risk: medium
---

# Piloter des groupes natifs

## Description

Les groupes et groupes de groupes remplacent les dispositifs virtuels de Domoticz (scripts Groupes_Lampes, Groupes_Volets, Devices_Lampes_Groupe) : un administrateur commande un groupe et chaque membre suit.

## Requirements

- **E01-REQ-12 — Commande de groupe :** WHEN un administrateur commande un groupe, le hub shall appliquer la commande à chaque équipement final une seule fois, groupes imbriqués compris.
- **E01-REQ-12 — Journal de groupe :** WHEN le hub exécute une commande de groupe, le hub shall journaliser une ligne par équipement et une ligne pour le groupe, reliées par un `commandeId`.
- **E01-REQ-13 — Groupe circulaire :** IF un groupe se contient lui-même, directement ou par imbrication, THEN le hub shall refuser de démarrer en nommant le cycle.
- **E01-REQ-14 — État du groupe :** WHEN l'état d'un membre change, le hub shall recalculer l'état du groupe sans commander les autres membres.
- **E01-REQ-15 — Membre en échec :** IF un membre ne répond pas, THEN le hub shall commander les autres membres et répondre 207 avec le résultat de chacun.
- **E01-REQ-15 — Lumière coupée au mur :** IF une lumière `murale` est injoignable, THEN le hub shall la signaler `coupee_au_mur` sans mettre la commande du groupe en échec.
- **E01-REQ-12 — Niveau :** WHEN un groupe reçoit « allumer », chaque lumière shall revenir à son niveau mémorisé ; WHEN il reçoit un niveau, chaque lumière variable shall le prendre.

## Invariants & Boundaries

- Livrables de test (E01-REQ-46 à 48) : chaque route ajoutée a sa requête Bruno, ses tests d'intégration d'API et un parcours Playwright.
- Binding invariants : `INV-1` (local d'abord), `INV-6` (journal complet)
- Must not change : les commandes unitaires et leurs lignes de journal.
- Groupes de la maison : « Lumières Salon » (cuisine comprise), « Lumières Bébé » (lumière et veilleuse), « Toutes lumières » (tout, veilleuse et prise TV D. comprises).
- « Prise Lumière TV D. » et « Prise Veilleuse Bébé » sont des `lumiere_switch`.
- Hors périmètre : volets (E02) ; emplacement du journal (E12).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E01-REQ-12 | « Toutes les lumières » contient « lumières du salon » ; commande éteindre | Les 3 lumières simulées sont éteintes ; 1 + 3 lignes de journal avec le même `commandeId` | Test d'intégration |
| E01-REQ-13 | A contient B, B contient A | Démarrage refusé, cycle A → B → A nommé | Test négatif |
| E01-REQ-14 | Une lumière du salon allumée seule | `marche` vrai et `mixte` ; aucun message vers les autres lumières | Test d'intégration |
| E01-REQ-15 | Une lumière simulée coupée, commande du groupe | 207 ; les autres changent d'état ; la lumière en échec est listée | Test négatif |
| E01-REQ-15 | Une lumière murale coupée au mur | 200 ; résultat `coupee_au_mur` | Test d'intégration |

Verify: « Toutes les lumières » éteint les 3 lumières simulées ; une lumière allumée seule met le groupe à jour sans toucher aux autres.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, section Requirements
- architecture — arch-epic-socle-du-hub, section « Story 2 : piloter des groupes » (AD-18 à AD-22)
