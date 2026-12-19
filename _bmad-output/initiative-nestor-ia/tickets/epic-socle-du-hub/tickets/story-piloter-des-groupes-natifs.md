---
id: 2
type: story
title: "Piloter des groupes natifs"
parent: epic-socle-du-hub
covers: [E01-REQ-12, E01-REQ-13, E01-REQ-14, E01-REQ-15]
okrs: [OKR-1]
invariants: [INV-1, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, docs/architecture/architecture.md]
after: [1, 6]
refined: true
hitl: false
risk: medium
---

# Piloter des groupes natifs

## Description

Les groupes et groupes de groupes remplacent les dispositifs virtuels de Domoticz (scripts Groupes_Lampes, Groupes_Volets, Devices_Lampes_Groupe) : un administrateur commande un groupe et chaque membre suit.

## Requirements

- **E01-REQ-12 — Commande de groupe :** WHEN un administrateur commande un groupe, le hub shall appliquer la commande à chaque membre, groupes imbriqués compris.
- **E01-REQ-12 — Journal de groupe :** WHEN le hub exécute une commande de groupe, le hub shall journaliser une commande par membre, rattachée à la commande du groupe.
- **E01-REQ-13 — Groupe circulaire :** IF un groupe se contient lui-même, directement ou par imbrication, THEN le hub shall refuser de démarrer en nommant le cycle.
- **E01-REQ-14 — État du groupe :** WHEN l'état d'un membre change, le hub shall recalculer l'état du groupe sans commander les autres membres.
- **E01-REQ-15 — Membre en échec :** IF un membre ne répond pas, THEN le hub shall commander les autres membres.
- **E01-REQ-15 — Échec signalé :** IF un membre ne répond pas, THEN le hub shall renvoyer la liste des membres en échec.

## Invariants & Boundaries

- Livrables de test (E01-REQ-46 à 48, mis en place par la story 1) : chaque route ajoutée ou changée a sa requête Bruno, ses tests d'intégration d'API et un parcours Playwright.
- Binding invariants : `INV-1` (local d'abord), `INV-6` (journal complet)
- Must not change : les commandes unitaires de la story 1.
- Assumption: l'état d'un groupe de lumières est « allumé » si au moins un membre l'est, comme Devices_Lampes_Groupe ; à confirmer pendant la story.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E01-REQ-12 | « Toutes les lumières » contient « lumières du salon » ; commande éteindre | Les 3 lumières simulées sont éteintes ; 1 + 3 lignes de journal | Test d'intégration |
| E01-REQ-13 | A contient B, B contient A | Démarrage refusé, cycle A → B → A nommé | Test négatif |
| E01-REQ-14 | Une lumière du salon allumée seule | État du groupe mis à jour ; aucun message vers les autres lumières | Test d'intégration |
| E01-REQ-15 | Une lumière simulée coupée, commande du groupe | Les autres changent d'état ; réponse listant la lumière en échec | Test négatif |

Verify: « Toutes les lumières » éteint les 3 lumières simulées ; une lumière allumée seule met le groupe à jour sans toucher aux autres.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, section Requirements
- architecture — docs/architecture/architecture.md, section 2 (famille Groupes)
