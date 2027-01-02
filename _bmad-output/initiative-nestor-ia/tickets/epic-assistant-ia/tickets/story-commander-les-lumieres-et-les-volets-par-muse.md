---
id: 5
type: story
title: "Commander les lumières et les volets par Muse"
parent: epic-assistant-ia
covers: [E09-REQ-21, E09-REQ-22, E09-REQ-23, E09-REQ-24, E09-REQ-25, E09-REQ-26, E09-REQ-27]
okrs: [OKR-6]
invariants: [INV-3, INV-4, INV-5, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/epic-assistant-ia.md, _bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/arch-epic-commandes-muse/arch-epic-commandes-muse.md, docs/architecture/adr/0033-muse-commande-lumieres-et-volets.md, docs/hub/api.md]
after: [4]
refined: true
hitl: true
risk: high
---

# Commander les lumières et les volets par Muse

> **Conception validée par VinZ & Caro le 02/01/2027**, avec un code notifié pour les volets.

## Description

Un adulte écrit « allume le salon » à Muse, et la lumière s'allume. Il écrit « ferme les volets du salon » : Muse annonce les changements, NestorIA envoie un code sur son téléphone, il le tape dans Muse et les volets bougent. Les deux adultes sont prévenus de chaque action.

## Requirements

E09-REQ-21 à 27, dans la [fiche de l'epic](../epic-assistant-ia.md#requirements).

## Invariants & Boundaries

- Binding invariants : `INV-3` (identité obligatoire), `INV-4` (l'IA passe par des outils), `INV-5` (confirmation), `INV-6` (trace)
- Must not change : les commandes de l'application, du Wi-Fi et des invités.
- Must not change : sans `NESTOR_IA_MUSE_COMMANDES`, Muse reste en lecture seule.
- Non-goal : prises, chauffage, modes, scénarios, invités ; écran dans l'application.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E09-REQ-21, 22 | Droit absent, autre famille, prise, volet par la route ordinaire, toute autre route | 403, rien n'est envoyé, refus au journal | Test unitaire |
| E09-REQ-22 | 21e commande en 10 minutes | 429 | Test unitaire |
| E09-REQ-23 | `lire_maison` avec et sans droits | Identifiants présents seulement avec le droit | Test unitaire (AWS) |
| E09-REQ-24 | Lumière, groupe de lumières | Exécutés tout de suite, état rendu | Test unitaire |
| E09-REQ-25 | Demande, puis code juste | Le volet ne bouge qu'après le code, une seule fois | Test unitaire et d'intégration |
| E09-REQ-25 | Code de l'autre adulte, trois codes faux, expiration, remplacement, aucun téléphone | Rien ne bouge | Test unitaire |
| E09-REQ-26 | Action faite | Une annonce par adulte, entrée `ia` au journal, sans le code | Test unitaire |
| E09-REQ-27 | Variable absente | Ni droits, ni outils de commande | Contrôle du modèle AWS |

Verify: par Muse, une lumière s'allume tout de suite ; un volet ne bouge qu'avec le code reçu sur le téléphone ; les deux adultes sont prévenus.

## References

- conception — _bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/arch-epic-commandes-muse/arch-epic-commandes-muse.md, AD-25 à AD-32

## Notes

- Decision: 2027-01-02 (VinZ & Caro) — lumières sans confirmation, volets avec un code notifié, chambre A incluse, aucun APK, lumières et volets livrés ensemble.
