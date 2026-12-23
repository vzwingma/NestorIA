---
id: 8
type: story
title: "Lire les logs du hub à l'œil"
parent: epic-socle-du-hub
covers: [E01-REQ-79, E01-REQ-80, E01-REQ-81, E01-REQ-82, E01-REQ-83, E01-REQ-84]
okrs: [OKR-5]
invariants: [INV-1, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md, docs/exploitation/deploiement.md]
after: [3, 4]
refined: false
hitl: false
risk: low
---

# Lire les logs du hub à l'œil

## Description

Dans Portainer, une panne se repère au premier regard et la journée de la maison se lit à la suite : heure de Paris, niveau, rubrique, phrase en français, noms des équipements ; alertes et commandes comprises.

## Requirements

- **E01-REQ-79 — Ligne lisible :** Le hub shall écrire chaque log sur une seule ligne : date et heure de Paris à la milliseconde, niveau, rubrique, phrase en français.
- **E01-REQ-80 — Niveau visible :** Le hub shall écrire le niveau (`INFO`, `WARN` ou `ERROR`) sur chaque ligne de log.
- **E01-REQ-81 — Noms :** WHEN une ligne de log cite un équipement, un groupe, une mesure ou un scénario, le hub shall donner son nom déclaré, pas son identifiant.
- **E01-REQ-82 — Alertes dans les logs :** WHEN une alerte s'ouvre ou se résout, le hub shall écrire une ligne de log : `WARN` à l'ouverture, `INFO` à la résolution.
- **E01-REQ-83 — Commandes dans les logs :** WHEN le hub journalise une commande ou un scénario, le hub shall écrire une ligne de log : cible, valeur, canal et résultat.
- **E01-REQ-84 — Texte étranger sûr :** IF un texte reçu d'un équipement ou d'un client contient un saut de ligne ou un caractère de contrôle, THEN le hub shall l'échapper dans les logs.

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord), `INV-6` (journal complet)
- Must not change : le journal (`journal.jsonl`, `GET /api/v1/journal`), son format et ses règles (AD-14) ; aucune route de l'API ne change.
- Must not change : les textes « hub démarré », « connecté au flux deCONZ », « connecté à la box Tydom », « accès distant : liaison ouverte », cités par le wiki et les recettes.
- Must not change : ni clé, ni jeton, ni mot de passe, ni adresse MAC, ni position de la maison dans les logs.
- Non-goal : changer le niveau à chaud, collecter les logs sur le NAS, harmoniser les logs AWS (E12) ; écran dans l'application (E06).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E01-REQ-79 | Événement à 13:07:44.324 UTC le 23/12, puis un jour d'été | `2026-12-23 14:07:44.324 INFO  Tydom`, puis la phrase alignée ; décalage de 2 h en été | Test unitaire |
| E01-REQ-80 | Une ligne de chaque niveau | `INFO`, `WARN`, `ERROR` dans la même colonne | Test unitaire |
| E01-REQ-81 | Commande refusée par la box, mesure `player` qui change | « Volet Salon G », « Player Freebox » ; aucun UUID, aucune clé technique | Test unitaire |
| E01-REQ-82 | Alerte ouverte, répétée, puis résolue | Une ligne `WARN`, rien à la répétition, une ligne `INFO` | Test unitaire |
| E01-REQ-83 | Commande de groupe avec un membre en échec | Une ligne pour le groupe, une pour le membre en échec, aucune pour les autres | Test d'intégration |
| E01-REQ-83 | Journal en erreur d'écriture | Une ligne `ERROR` ; commande refusée comme avant (AD-14) | Test négatif |
| E01-REQ-84 | Texte reçu contenant un saut de ligne et un code couleur | Une seule ligne, caractères échappés | Test négatif |

Verify: sur le Pi, une alerte provoquée donne une ligne `WARN` puis une ligne `INFO` à sa résolution ; une commande de groupe donne une ligne avec le nom du groupe ; aucune ligne ne montre d'identifiant à la place d'un nom.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, section Requirements (REQ-79 à 84)
- architecture — _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md, section Story 8 (AD-44 à AD-48)

## Notes

- Decision: 2026-12-23 (VinZ & Caro) — les logs servent d'abord à repérer une panne ou une alerte, puis à savoir ce qui s'est passé dans la maison ; ils sont lus dans Portainer ; format façon Logback, sans crochets autour de la rubrique.
- Decision: 2026-12-23 (VinZ & Caro) — périmètre « format seul » : le niveau à chaud attend E12.
- Contrainte : ne pas déployer avant la fin de l'essai de la story 2.1 (24/12/2026 au matin), une mise à jour du hub effaçant ses logs.
