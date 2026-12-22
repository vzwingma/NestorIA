---
id: 4
type: story
title: "Superviser les équipements, la carte Zigbee et le Raspberry Pi"
parent: epic-socle-du-hub
covers: [E01-REQ-25, E01-REQ-26, E01-REQ-27, E01-REQ-28, E01-REQ-29, E01-REQ-30, E01-REQ-31, E01-REQ-37, E01-REQ-40, E01-REQ-41, E01-REQ-42, E01-REQ-43, E01-REQ-50, E01-REQ-53, E01-REQ-55, E01-REQ-56, E01-REQ-77, E01-REQ-78]
okrs: [OKR-5]
invariants: [INV-1, INV-7]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md, docs/architecture/adr/0006-deconz-transitoire.md]
after: [1, 3, 5]
refined: true
hitl: true
risk: high
---

# Superviser les équipements, la carte Zigbee et le Raspberry Pi

## Description

Le hub reprend Zigbee_health et Zigbee_map : il signale sous 1 h un équipement muet, injoignable, à pile ou lien faible, publie la carte par pièce et la carte du maillage, et surveille le Raspberry Pi, avec les alertes de la story 3. Il suit aussi le NAS et y sauvegarde chaque jour ses données. Conception : arch-epic, section Story 4 (AD-32 à AD-42), validée le 22/12/2026. Étape humaine : lancer le relevé mémoire de 24 h sur le Pi et en écrire la conclusion avec le constructeur.

## Requirements

- **E01-REQ-25 (OKR-5) — Équipement muet :** IF un capteur périodique n'émet rien pendant 24 h, ou un contact pendant 7 jours, THEN le hub shall ouvrir une alerte.
- **E01-REQ-26 (OKR-5) — Équipement injoignable :** IF la passerelle Zigbee signale un capteur injoignable sur deux contrôles de suite, THEN le hub shall ouvrir une alerte.
- **E01-REQ-26 (OKR-5) — Lumière hors réseau :** IF une lumière non murale reste hors réseau plus de 24 h, THEN le hub shall ouvrir une alerte.
- **E01-REQ-27 (OKR-5) — Pile faible :** IF la pile d'un équipement passe sous 20 %, THEN le hub shall ouvrir une alerte, résolue à 25 % ou plus.
- **E01-REQ-28 (OKR-5) — Lien faible :** IF le meilleur lien d'un équipement dans le maillage passe sous un LQI de 100, THEN le hub shall ouvrir une alerte.
- **E01-REQ-03, 25 à 28, 41 — Bouton :** Le hub shall superviser l'interrupteur de la veilleuse bébé (type `bouton`, sans commande) : pile, lien, silence de 7 jours et présence sur la carte (AD-43).
- **E01-REQ-43 — Lumière murale :** WHILE une lumière déclarée murale est hors réseau, le hub shall l'afficher coupée au mur sans ouvrir d'alerte.
- **E01-REQ-37 — deCONZ muet :** IF l'API de deCONZ ne répond plus, THEN le hub shall ouvrir une alerte.
- **E01-REQ-41 — Carte par pièce :** Le hub shall publier, par pièce, chaque équipement Zigbee avec sa disponibilité, sa pile, sa dernière émission et son meilleur lien.
- **E01-REQ-40 — Carte du maillage :** WHEN deCONZ fournit la topologie, le hub shall publier les liens entre équipements avec leur LQI.
- **E01-REQ-42 — Topologie absente :** IF deCONZ ne fournit pas la topologie, THEN le hub shall publier la carte par pièce seule.
- **E01-REQ-53 — NAS joignable :** Le hub shall publier l'état joignable ou injoignable du NAS.
- **E01-REQ-56 — Alerte NAS :** IF le NAS ne répond plus depuis 5 min, THEN le hub shall ouvrir une alerte.
- **E01-REQ-55 — Sauvegarde :** Le hub shall copier chaque jour vers le NAS sa configuration et ses états persistants, secrets toujours chiffrés : archive envoyée par WebDAV, sans la clé des jetons (AD-37, AD-38).
- **E01-REQ-77 — Sauvegarde en échec :** IF aucune sauvegarde n'a réussi depuis 48 h, THEN le hub shall ouvrir une alerte.
- **E01-REQ-78 — Seuils configurables :** Le hub shall lire les seuils de supervision et l'heure de sauvegarde dans `config/supervision.yaml`.
- **E01-REQ-50 — Équipements connectés :** Le hub shall publier le nombre d'équipements connectés comme statut.
- **E01-REQ-29 — Santé du Pi :** Le hub shall relever chaque minute la mémoire, le processeur, la température et le disque du Raspberry Pi.
- **E01-REQ-30 — Pi saturé :** IF une mesure du Raspberry Pi dépasse son seuil, THEN le hub shall ouvrir une alerte.
- **E01-REQ-31 — Mesure mémoire :** WHEN le hub, Mosquitto (conteneur temporaire) et deCONZ tournent 24 h sur le Pi, le relevé shall donner le pic de mémoire de chaque service (AD-40).

## Invariants & Boundaries

- Livrables de test (E01-REQ-46 à 48, mis en place par la story 1) : chaque route ajoutée ou changée a sa requête Bruno, ses tests d'intégration d'API et un parcours Playwright.
- Binding invariants : `INV-1` (local d'abord), `INV-7` (déploiement industrialisé)
- Must not change : l'affichage des cartes revient à l'application (E06) ; ici, le hub publie les données par l'API locale.
- Le relevé de topologie reste quotidien ou à la demande, comme Zigbee_map aujourd'hui.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E01-REQ-25 | Capteur température simulé muet 24 h (horloge avancée) | Alerte « muet » ouverte, puis résolue au retour | Test |
| E01-REQ-26, 43 | Capteur hors ligne ; lumière murale hors réseau | Alerte pour le capteur ; aucune pour la lumière murale | Test |
| E01-REQ-27, 28 | Pile 19 % ; meilleur LQI 90 | Une alerte chacun | Test |
| E01-REQ-37 | deCONZ arrêté | Alerte « deCONZ muet » | Test sur faux deCONZ |
| E01-REQ-40, 41 | Réponses `/sensors`, `/lights`, `/topology` réelles enregistrées | Carte par pièce et liens avec LQI publiés | Test sur données enregistrées |
| E01-REQ-42 | `/topology` en 404 | Carte par pièce seule, sans erreur | Test négatif |
| E01-REQ-29, 30 | Seuil mémoire abaissé dans `tests/config/` | Alerte « Pi saturé » | Test |
| E01-REQ-29 | Mesures du Pi comparées à `free`, `df`, `vcgencmd` | Mêmes valeurs, à l'arrondi près | Manuel sur le Pi |
| E01-REQ-53, 56 | NAS éteint, puis rallumé | Statut « injoignable » et alerte ouverte, puis résolue | Test |
| E01-REQ-77 | NAS refusant l'écriture pendant 48 h (horloge avancée) | Alerte « sauvegarde en échec », puis résolue | Test sur faux NAS |
| E01-REQ-78 | Seuil absent ou hors bornes | Démarrage refusé, fichier et ligne nommés | Test |
| E01-REQ-55 | Sauvegarde du jour restaurée sur un Pi vierge | Hub redémarré avec la même configuration et la même présence, jetons à réémettre | Manuel sur le Pi |
| E01-REQ-31 | 24 h de fonctionnement | Pic mémoire par service et conclusion écrite | Relevé manuel |

Verify: une panne provoquée de chaque type ouvre une alerte en moins de 1 h puis se résout ; le relevé de 24 h conclut si le Pi 3 suffit.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, sections Requirements, Notes (seuils)
- adr — docs/architecture/adr/0006-deconz-transitoire.md
- existant — https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Zigbee_health.lua
- existant — https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Zigbee_map.lua

## Notes

- Open question: 2026-12-20 — la vivacité du hub (sonde de santé compatible INV-3) n'est couverte par aucune exigence ; décision reportée à E05 (Notes de l'epic). L'horloge au démarrage reste couverte par E01-REQ-54 (story 3).
- Decision: 2026-12-22 (VinZ & Caro ; REPLAN Sofia) — conception validée (AD-32 à AD-42) : sauvegarde WebDAV, NAS allumé en permanence, seuils du Pi 90 % mémoire, 90 % processeur, 75 °C, 85 % disque, tous les seuils dans `config/supervision.yaml`.
- Decision: le NAS se sauvegarde une fois par mois entre 5 h et 9 h (heure de Paris) ; la sauvegarde du hub part à 01:00 UTC, avant ce créneau été comme hiver.
- Decision: 2026-12-22 (VinZ & Caro) — le bouton de la veilleuse rejoint l'inventaire, supervisé seulement (AD-43) ; ses appuis restent gérés par deCONZ jusqu'à E04.
- Risque élevé : en plus des critères, comparer la mémoire libre du Pi avant et après l'installation du hub.
