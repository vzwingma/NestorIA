---
type: epic
title: "Questionner et commander la maison en langage naturel"
parent: initiative-nestor-ia
covers: [E09, CAP-9]
okrs: [OKR-6]
invariants: [INV-1, INV-3, INV-4, INV-5, INV-6, INV-11]
sources:
  - _bmad-output/initiative-nestor-ia/initiative-nestor-ia.md
  - _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md
  - docs/architecture/adr/0028-agent-ia-dans-le-hub.md
companions:
  - arch-epic-assistant-ia/arch-epic-assistant-ia.md
  - arch-epic-essai-muse/arch-epic-essai-muse.md
  - arch-epic-commandes-muse/arch-epic-commandes-muse.md
after: []
refined: true
risk: high
---

# Questionner et commander la maison en langage naturel

> **Essai de Muse d'abord (story 4), conception validée par VinZ & Caro le 01/01/2027.** Les stories 1 à 3, avec Signal et Claude Haiku, sont en repli.

## Description

Un adulte écrit à la maison comme à une personne : « il fait combien dans la chambre ? », « éteins tout en bas et ferme les volets ». L'IA comprend, le hub exécute. Les lumières partent tout de suite ; les volets, le chauffage et les modes attendent un « oui ». L'échange passe d'abord par Signal, plus tard par l'application.

## Outcome

Au moins 85 % des demandes sont comprises sans reformulation (OKR-6), pour 4 € par mois au plus.

## Requirements

- **E09-REQ-01 — Question :** WHEN une personne pose une question sur la maison, l'assistant shall répondre à partir des données du hub.
- **E09-REQ-02 — Lumières :** WHEN une personne demande d'agir sur des lumières, le hub shall exécuter la demande sans confirmation.
- **E09-REQ-03 — Confirmation :** WHEN une demande vise un volet, le chauffage ou un mode, le hub shall attendre le « oui » de la personne qui l'a faite.
- **E09-REQ-04 — Délai :** IF aucune confirmation n'arrive en 15 minutes, THEN le hub shall annuler la proposition et le dire.
- **E09-REQ-05 — Trace :** Le hub shall journaliser chaque action, proposition, confirmation et annulation de l'assistant, avec son demandeur.
- **E09-REQ-06 — Information :** WHEN l'assistant a agi ou échoué, NestorIA shall en informer le demandeur et l'autre adulte.
- **E09-REQ-07 — Secours :** IF l'information ne peut pas partir par Signal, THEN NestorIA shall l'envoyer par Firebase.
- **E09-REQ-08 — Budget :** IF la dépense du mois atteint le plafond, THEN le hub shall couper l'assistant jusqu'au mois suivant et le dire.
- **E09-REQ-09 — Panne :** IF l'IA ne répond pas, THEN NestorIA shall le dire, sans rien exécuter.
- **E09-REQ-10 — Droits :** IF un invité s'adresse à l'assistant, THEN NestorIA shall refuser la demande.
- **E09-REQ-11 — Périmètre :** IF une demande sort des outils de l'assistant, THEN l'assistant shall dire qu'il ne sait pas la faire.
- **E09-REQ-12 — Confidentialité :** Le hub shall n'envoyer à l'IA ni nom de personne, ni numéro, ni identifiant de compte, ni adresse, hors de ce que la personne écrit elle-même.
- **E09-REQ-13 — Application :** WHEN une personne écrit à l'assistant dans l'application, NestorIA shall lui répondre avec les mêmes règles que par Signal.

Essai de Muse :

- **E09-REQ-14 — Question par Muse :** WHEN une personne interroge la maison par Muse, NestorIA shall fournir à Muse l'état des équipements et des alertes de la maison, lu dans le hub.
- **E09-REQ-15 — Lecture seule :** NestorIA shall n'offrir à Muse aucun moyen d'agir sur la maison pendant l'essai.
- **E09-REQ-16 — Identité :** IF une demande de Muse ne vient pas d'un adulte connecté avec son compte, THEN NestorIA shall la refuser.
- **E09-REQ-17 — Données retenues :** NestorIA shall ne transmettre à Muse ni présence, ni mode, ni électricité, ni état technique, ni journal, ni donnée de compte.
- **E09-REQ-18 — Trace des lectures :** NestorIA shall garder 30 jours la trace de chaque lecture de Muse, sans la question ni la réponse.
- **E09-REQ-19 — Maison absente :** IF le hub ne répond pas, THEN NestorIA shall le dire à Muse, sans donner d'ancienne valeur.
- **E09-REQ-20 — Droits plafonnés :** NestorIA shall traiter toute demande de Muse avec au plus le rôle « utilisateur », quel que soit le compte, et le hub shall l'appliquer lui-même.
- **E09-REQ-21 — Droits par famille :** WHERE Muse peut commander, NestorIA shall exiger un droit propre à la famille commandée.

Commandes par Muse (conception validée le 02/01/2027) :

- **E09-REQ-22 — Familles :** WHEN Muse demande une commande, le hub shall vérifier que la cible et la capacité appartiennent à la famille du droit accordé.
- **E09-REQ-23 — Cibles :** NestorIA shall désigner à Muse les lumières, les volets et leurs groupes par leur identifiant.
- **E09-REQ-24 — Lumières par Muse :** WHEN une personne demande par Muse d'agir sur des lumières, le hub shall exécuter la demande sans confirmation et rendre l'état obtenu.
- **E09-REQ-25 — Volets par Muse :** WHEN une personne demande par Muse d'agir sur des volets, le hub shall ne rien bouger avant qu'elle donne, sous 15 minutes, le code que NestorIA a envoyé sur son téléphone.
- **E09-REQ-26 — Annonce :** WHEN Muse a fait agir la maison, NestorIA shall le notifier aux deux adultes.
- **E09-REQ-27 — Arrêt des commandes :** WHERE les commandes par Muse sont coupées, NestorIA shall ne garder que la lecture.

## Story Coverage Matrix

| Story | Chunky Vertical Slice | Requirements Covered | Binding Invariants | OKRs Moved |
| --- | --- | --- | --- | --- |
| **S4** (d'abord) | Essayer Muse en lecture seule | E09-REQ-14 à 19 | INV-2, INV-3, INV-4, INV-6 | OKR-6 |
| **S5** | Commander les lumières et les volets par Muse | E09-REQ-21 à 27 | INV-3, INV-4, INV-5, INV-6 | OKR-6 |
| **S1** | Questionner la maison par Signal | E09-REQ-01, 08 à 12 | INV-1, INV-3, INV-4 | OKR-6 |
| **S2** | Commander la maison par Signal | E09-REQ-02 à 07 | INV-4, INV-5, INV-6, INV-11 | OKR-6 |
| **S3** | Parler à l'assistant dans l'application (à concevoir ensuite) | E09-REQ-13 | INV-3 | OKR-6 |

## Done when

- Un mois d'usage : au moins 85 % des demandes comprises sans reformulation, et 4 € au plus.
- Aucun volet, chauffage ou mode n'a changé sans un « oui » au journal.

## Boundaries

- Non-goal : suggestions, anticipation, calendrier et météo (E10).
- Non-goal : activer ou désactiver un scénario, modifier la configuration, gérer les invités ou les téléphones.
- Touch point : conversation Signal ; owner: epic-signal.

## References

- conception — _bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/arch-epic-assistant-ia/arch-epic-assistant-ia.md
- conception de l'essai — _bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/arch-epic-essai-muse/arch-epic-essai-muse.md
- adr — docs/architecture/adr/0028-agent-ia-dans-le-hub.md
- adr — docs/architecture/adr/0030-muse-par-un-mcp-en-lecture-seule.md

## Notes

- Decision: 2027-01-01 (VinZ & Caro) — 4 € par mois au plus ; lumières sans confirmation, confirmation pour les volets, le chauffage et les modes ; tout est tracé et annoncé, par Signal ou Firebase.
- Decision: 2027-01-01 (VinZ & Caro) — commencer par l'IA et la communication par Signal ; l'application vient ensuite.
- Replan: 2027-01-01 (VinZ & Caro) — essayer Muse dans WhatsApp, en lecture seule, avant de construire Signal et Claude Haiku.
- Replan: 2027-01-02 (VinZ & Caro) — concevoir tout de suite les commandes par Muse, sans attendre la fin de la semaine d'essai : lumières sans confirmation, volets confirmés dans NestorIA, chambre A incluse.
- Decision: 2027-01-02 (VinZ & Caro) — confirmer les volets par un code notifié sur le téléphone et tapé dans Muse, à la place d'un écran de l'application ; lumières et volets livrés ensemble (S6 réunie à S5).
- Replan: si Signal et Claude Haiku sont repris, la confirmation des volets, du chauffage et des modes remplace « une commande directe vaut confirmation » (PRD, INV-5, OQ-12 et UJ-7).
