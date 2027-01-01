---
id: 4
type: story
title: "Essayer Muse en lecture seule"
parent: epic-assistant-ia
covers: [E09-REQ-14, E09-REQ-15, E09-REQ-16, E09-REQ-17, E09-REQ-18, E09-REQ-19]
okrs: [OKR-6]
invariants: [INV-2, INV-3, INV-4, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/epic-assistant-ia.md, _bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/arch-epic-essai-muse/arch-epic-essai-muse.md, docs/architecture/adr/0030-muse-par-un-mcp-en-lecture-seule.md, deploy/aws/distant.yaml, composants/cloud/contrat-distant.yaml]
after: ["5.3"]
refined: true
hitl: true
risk: medium
---

# Essayer Muse en lecture seule

> **Conception validée par VinZ & Caro le 01/01/2027**, avec moins de données que proposé : ni électricité, ni états techniques, ni alerte « maison vide ».

## Description

Chaque adulte connecte Muse à NestorIA avec son compte Google, puis pose ses questions dans WhatsApp. Une fonction AWS donne à Muse une seule lecture : les lumières, les volets, les ouvertures, les températures, le chauffage et les alertes de la maison. Rien ne peut être commandé. L'essai dure une semaine.

## Requirements

E09-REQ-14 à 19, dans la [fiche de l'epic](../epic-assistant-ia.md#requirements).

## Invariants & Boundaries

- Binding invariants : `INV-2` (aucun port ouvert), `INV-3` (identité obligatoire), `INV-4` (l'IA passe par des outils), `INV-6` (trace)
- Must not change : le hub, l'application, les routes `/api/v1` et `/invite`, le client Cognito de l'application.
- Must not change : sans `NESTOR_IA_MUSE`, la pile AWS reste celle d'avant.
- Non-goal : commander quoi que ce soit ; électricité, présence, mode et états techniques ; message envoyé par la maison.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E09-REQ-14 | Client MCP officiel, faux hub | Un outil listé, valeurs du hub rendues | Test d'intégration |
| E09-REQ-15 | Arguments quelconques, chemins injectés | Seul `GET /maison` part | Test négatif |
| E09-REQ-16 | Sans jeton ; jeton de l'application ; compte hors du groupe | 401 ; 401 ; 403 | Test et contrôle du modèle AWS |
| E09-REQ-16 | Jeton de Muse sur `/api/v1` | 401 | Contrôle du modèle AWS, puis essai réel |
| E09-REQ-17 | Réponse complète du hub, champ inconnu ajouté | Ni présence, ni mode, ni alerte technique ou « maison vide », ni identifiant, ni champ inconnu | Test unitaire |
| E09-REQ-18 | Une lecture, un échec | Une ligne chacun, sans question ni réponse | Test unitaire |
| E09-REQ-19 | Hub absent ou lent | « La maison ne répond pas », sans valeur | Test d'intégration |

Verify: pendant une semaine, 85 % de 20 questions reçoivent une réponse juste dans WhatsApp, sur les deux téléphones.

## References

- conception — _bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/arch-epic-essai-muse/arch-epic-essai-muse.md, AD-13 à AD-20

## Notes

- Decision: 2027-01-01 (VinZ & Caro) — essayer Muse en lecture seule avant de construire Signal et Claude Haiku.
- Decision: 2027-01-01 (VinZ & Caro) — « d'abord avec les fenêtres, les volets et les ouvertures, les alertes ; mais pas l'électricité ou les états détaillés des équipements techniques ».
- Decision: 2027-01-01 (VinZ & Caro) — « oui pas d'alerte "maison vide" » ; « oui, lumières, températures et chauffage ».
- Constat: 2027-01-01 (VinZ & Caro) — Muse fonctionne dans leur WhatsApp, en France.
