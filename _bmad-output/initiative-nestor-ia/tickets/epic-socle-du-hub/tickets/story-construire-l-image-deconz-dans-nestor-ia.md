---
id: 11
type: story
title: "Construire l'image deCONZ dans NestorIA"
parent: epic-socle-du-hub
covers: [E01-REQ-92, E01-REQ-93, E01-REQ-94, E01-REQ-95, E01-REQ-96, E01-REQ-97]
okrs: [OKR-5]
invariants: [INV-7, INV-9]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/story-11-image-deconz.md]
after: [10]
refined: false
hitl: true
risk: medium
---

# Construire l'image deCONZ dans NestorIA

## Description

L'image deCONZ du Raspberry Pi est fabriquée, testée et signée par la CI de NestorIA, avec le plugin compilé dans le fork. Elle contient la dernière version stable de deCONZ et la carte du réseau Zigbee (`GET /topology`), rien d'autre. Chaque nouvelle version stable est proposée seule ; VinZ & Caro décident de son installation.

## Requirements

- **E01-REQ-92 — Version stable :** L'image deCONZ shall contenir une version stable publiée de deCONZ, avec `GET /topology` pour seul ajout au code.
- **E01-REQ-93 — Nouvelle version proposée :** WHEN une nouvelle version stable de deCONZ paraît, la CI shall ouvrir une PR de montée de version en une semaine au plus.
- **E01-REQ-94 — Essai avant fusion :** La CI shall refuser une PR dont l'image ne se construit pas, ne démarre pas ou ne répond pas à `GET /topology`.
- **E01-REQ-95 — Correctifs du système :** WHEN Debian corrige un paquet de l'image, la CI shall proposer une image à jour en une semaine au plus.
- **E01-REQ-96 — Image signée :** La CI shall signer l'image deCONZ avant de proposer son empreinte à la pile.
- **E01-REQ-97 — Installation décidée :** Le Raspberry Pi shall changer d'image deCONZ seulement après la fusion, par décision humaine, de la PR qui change l'empreinte.

## Invariants & Boundaries

- `INV-7` — Image signée ; `INV-9` — Gestion de l'obsolescence.
- Non-goal : changer le hub, l'API, la configuration ou les appairages ; suivre les versions bêta ; mettre à jour le micrologiciel de la ConBee.
- Non-goal : la bascule de pile (story 10).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E01-REQ-92 | Image construite | `/config` donne la version stable demandée ; le correctif ne touche que les fichiers de `/topology` | Test de la CI, relecture |
| E01-REQ-93 | Version fixée à une version plus ancienne, puis tâche lancée à la main | PR vers la dernière version stable, jamais vers une bêta | Essai sur GitHub |
| E01-REQ-94 | Correctif retiré d'une PR d'essai | CI rouge : `/topology` n'existe pas | Essai sur GitHub |
| E01-REQ-95 | Paquets Debian plus récents | Nouvelle image, PR d'empreinte | Essai sur GitHub |
| E01-REQ-96 | Image publiée | `cosign verify` réussit avec l'identité du workflow | CI |
| E01-REQ-97 | Nouvelle image publiée, PR d'empreinte non fusionnée | Le Pi garde son image | Constat sur le Pi |

Verify: sur le Pi, après la première installation, les 17 équipements Zigbee répondent et la carte Zigbee s'affiche.

## References

- architecture — arch-epic-socle-du-hub/story-11-image-deconz.md, AD-54 à AD-59
- existant — https://github.com/vzwingma/deCONZ-rest-plugin/pull/1 (ajout de `/topology`)

## Notes

- Decision: 2027-01-02 (VinZ & Caro) — suivre les nouvelles versions de deCONZ, pas seulement les correctifs de sécurité ; mêmes règles de validation et de fusion que NestorIA.
- Decision: 2027-01-02 (VinZ & Caro, carte) — « Garder le fork » ; code dès maintenant, sans effet sur le Pi ; accord demandé avant chaque changement d'image sur le Pi.
- Story à inscrire dans `epic-socle-du-hub.md` et `tickets.toml` après la fusion de la story 10, qui modifie ces fichiers.
