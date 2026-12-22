---
id: 7
type: story
title: "Fiabiliser la confirmation des commandes deCONZ"
parent: epic-socle-du-hub
covers: [E01-REQ-35, E01-REQ-36, E01-REQ-61]
okrs: [OKR-3]
invariants: [INV-1, INV-3, INV-6]
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md
  - _bmad-output/initiative-nestor-ia/plan-1-5-corrections-revue.md
  - docs/hub/api.md
after: [5, 6]
refined: true
hitl: false
risk: high
---

# Fiabiliser la confirmation des commandes deCONZ

## Description

Le hub ne confirme plus une commande deCONZ à partir d'un état rendu incertain par une commande précédente. Le pilotage et le journal conservent leurs contrats.

## Requirements

- **E01-REQ-35 — État incertain :** WHEN un `PUT` déjà entamé est remplacé ou expire sans confirmation, le hub shall rendre l'état de l'équipement incertain.
- **E01-REQ-35 — Envoi non commencé :** IF la commande est remplacée ou expire avant le `PUT`, THEN le hub shall laisser inchangée la confiance dans l'état.
- **E01-REQ-35 — Succès REST nécessaire :** Le hub shall confirmer une commande deCONZ uniquement après un `PUT` réussi.
- **E01-REQ-61 — Preuve complète :** WHILE l'état était incertain au début du `PUT`, le hub shall exiger des événements WebSocket couvrant toutes les valeurs demandées.
- **E01-REQ-61 — Événement postérieur :** Le hub shall écarter de l'accusé tout événement reçu avant le début de l'envoi.
- **E01-REQ-35 — Succès REST insuffisant :** IF un `PUT` réussi manque encore d'accusé à l'échéance, THEN le hub shall renvoyer `504 sans_accuse`.
- **E01-REQ-36 — Fraîcheur des preuves :** Le hub shall exclure les événements reçus avant la mise en incertitude ou la fin locale des `PUT` concernés.
- **E01-REQ-36 — Confiance rétablie par le flux :** WHEN les événements admissibles de la ressource couvrent toutes les valeurs potentiellement modifiées, le hub shall rétablir la confiance.
- **E01-REQ-36 — Confiance rétablie par relecture :** WHEN une relecture admissible au sens d'AD-3 couvre toutes les valeurs potentiellement modifiées, le hub shall rétablir la confiance.
- **E01-REQ-61 — Pas d'accusé par relecture :** WHILE une commande attend son événement, le hub shall ignorer les instantanés REST comme preuve d'accusé.
- **E01-REQ-35 (OKR-3) — Aucun aller-retour ajouté :** WHILE l'état est fiable, le hub shall piloter deCONZ sans relecture REST supplémentaire.

## Invariants & Boundaries

- `INV-1` — Local d'abord ; `INV-3` — Identité obligatoire ; `INV-6` — Journal complet.
- L'incertitude reste interne, par équipement ; elle ne change ni sa disponibilité à elle seule ni le contrat de `delaiMs`. Aucun changement d'API, de modèle, de déploiement, de Zigbee2MQTT, de Domoticz ou du traitement des capteurs disparus.
- Conserver les corrections déjà contrôlées dans le plan de revue et le statut `done` de la story 1.5. Pas de commande sur le Pi dans cette story.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E01-REQ-35, 61 ; INV-6 | Cache éteint ; allumage envoyé, puis remplacé ; extinction acceptée en REST, sans événement | `409 remplacee` pour l'allumage, `504 sans_accuse` pour l'extinction ; pour les deux, résultat, auteur, origine et nature au journal | Intégration avec faux deCONZ |
| E01-REQ-35, 61 | Même enchaînement ; événement `on=false` avant l'envoi, puis après son début mais avant le retour REST | Le premier événement est ignoré ; le second permet `200` seulement si le REST réussit | Intégration avec faux deCONZ |
| E01-REQ-35, 61 | Expiration après début du `PUT` ; une commande suivante attend `on` et `bri` | Un champ fourni uniquement par le cache ne suffit pas ; les deux champs confirmés par des événements successifs suffisent | Test de régression |
| E01-REQ-35 (OKR-3) | Commande annulée avant envoi par remplacement ou expiration, sur un état fiable | Aucun `PUT` pour cette commande ; le raccourci « déjà atteint » reste disponible sans lecture supplémentaire | Journal du faux deCONZ |
| E01-REQ-36, 61 | Relecture lancée trop tôt, observation partielle, puis observation fraîche couvrant toutes les valeurs affectées | Seule la preuve complète rétablit la confiance ; la relecture ne confirme pas la commande en cours et ne change pas ses conditions d'accusé | Test de régression, événements et relectures |
| E01-REQ-35, 36 | Un événement `on=false` arrive pendant que le `PUT on=true` remplacé est encore en vol ; l'extinction suivante obtient le succès REST sans événement | L'événement ne rétablit pas la confiance ; l'extinction renvoie `504 sans_accuse` | Test de régression avec faux deCONZ |
| E01-REQ-36 | Le flux se coupe pendant l'attente sur un état incertain | `503 injoignable` ; rouvrir le flux ne suffit pas, la disponibilité revient après la relecture d'AD-4 | Intégration avec faux deCONZ |
| INV-3 | Commande sans jeton sur un équipement deCONZ | `401` ; aucun `PUT` vers deCONZ | Parcours hors ligne et journal du faux |
| OKR-3 | Confirmation nominale par le faux deCONZ sans retard injecté | `delaiMs` reste sous la borne de non-régression de 500 ms, sans assimiler ce résultat à la mesure sur le Pi | Parcours hors ligne |

Verify: exécuter les scénarios d'allumage remplacé dans la pile Docker hors ligne et distinguer au journal les réponses `409`, `504` et `200`.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, section Requirements
- architecture — _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md, sections État incertain après une commande deCONZ, AD-3, AD-4 et AD-13
- revue — _bmad-output/initiative-nestor-ia/plan-1-5-corrections-revue.md, section Review Triage Log
- contrat — docs/hub/api.md, sections Commander, Erreurs et Entrée du journal

## Notes

- Risque élevé : un faux succès masque l'état réel de la lumière. En plus des critères, exécuter les tests de concurrence ciblés sous `-race`.
- Decision: 2026-12-22 (VinZ & Caro, REPLAN de revue) — attendre la fin locale des anciens envois pour rétablir la confiance, y compris via le flux ; ne pas déplacer le seuil d'accusé du `PUT` courant.
- Reprendre sur `fix/story-1.5-deconz`, avec les corrections déjà présentes dans `18f70ce` ; le statut `done` de la 1.5 ne veut pas dire que ce lot est dans `main`. Le seuil de la 1.6 reste le début de l'envoi (AD-13), pas le retour du `PUT`.
