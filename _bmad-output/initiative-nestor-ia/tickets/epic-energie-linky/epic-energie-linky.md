---
type: epic
title: "Suivre la consommation d'électricité et son coût"
parent: initiative-nestor-ia
covers: [E08, CAP-8]
okrs: [OKR-1]
invariants: [INV-1, INV-3]
sources:
  - _bmad-output/initiative-nestor-ia/initiative-nestor-ia.md
  - _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md
  - docs/architecture/adr/0025-historique-mongodb-atlas-tenu-par-le-hub.md
companions:
  - arch-epic-energie-linky/arch-epic-energie-linky.md
after: []
refined: true
risk: medium
---

# Suivre la consommation d'électricité et son coût

> **Conception validée par VinZ & Caro le 31/12/2026.** Aucun code avant leur accord.

## Description

Chaque matin, le hub relève la consommation de la veille auprès d'Enedis, par Conso API, et la range avec le reste de l'historique. Sur le web et la tablette, la famille voit ses kWh et ses euros par heure, jour, mois et année, et compare avec l'an dernier.

## Outcome

Le Linky ne retient plus Domoticz : la consommation se lit dans NestorIA, avec trois ans de recul si Enedis les fournit.

## Requirements

- **E08-REQ-01 — Relevé quotidien :** WHEN les mesures de la veille sont publiées, le hub shall relever la consommation par quart d'heure et la conserver.
- **E08-REQ-02 — Trois requêtes au plus :** Le hub shall envoyer au plus 3 requêtes par jour à Conso API, reprises et redémarrages compris.
- **E08-REQ-03 — Jour manqué rattrapé :** WHEN un relevé réussit après une panne, le hub shall compléter les jours manquants.
- **E08-REQ-04 — Reprise du passé :** WHEN le Linky est réglé pour la première fois, le hub shall reprendre les totaux par jour qu'Enedis conserve, un lot par jour.
- **E08-REQ-05 — Coût :** WHERE un tarif couvre la date, le hub shall calculer le coût en euros, abonnement à part.
- **E08-REQ-06 — Lecture :** WHEN un habitant demande une période, le hub shall renvoyer les kWh et les euros de chaque intervalle.
- **E08-REQ-07 — Droits :** IF un invité demande la consommation, THEN le hub shall refuser la demande.
- **E08-REQ-08 — Relevé en panne :** IF Conso API refuse le jeton, ou si aucun jour nouveau n'arrive depuis 3 jours, THEN le hub shall ouvrir une alerte.
- **E08-REQ-09 — Secrets :** Le hub shall garder le jeton et le numéro de compteur hors des logs, de l'API et de la base.
- **E08-REQ-10 — Graphes :** WHERE l'écran est large, WHEN un habitant choisit « Électricité », l'application shall afficher sa consommation et son coût pour la période.
- **E08-REQ-11 — Comparer :** WHEN une personne active la comparaison, l'application shall afficher la même période de l'année précédente.
- **E08-REQ-12 — Jour sans donnée :** IF un jour n'a pas de mesure, THEN l'application shall le signaler et l'exclure de la comparaison.
- **E08-REQ-13 — Journée inhabituelle :** IF la consommation d'une journée sort de l'ordinaire, THEN NestorIA shall prévenir les habitants.

## Story Coverage Matrix

| Story | Chunky Vertical Slice | Requirements Covered | Binding Invariants | OKRs Moved |
| --- | --- | --- | --- | --- |
| **S1** | Relever et conserver la consommation Linky | E08-REQ-01 à 09 | INV-1, INV-3 | OKR-1 |
| **S2** | Voir la consommation et son coût en graphes | E08-REQ-10 à 12 | INV-3 | OKR-1 |
| **S3** | Prévenir d'une journée inhabituelle (backlog, non conçue) | E08-REQ-13 | — | — |

## Done when

- Une semaine de consommation dans NestorIA donne les mêmes totaux que le site d'Enedis.
- Le plugin Linky de Domoticz est coupé.
- Le mois en cours se compare au même mois de l'an dernier, en kWh.

## Boundaries

- Non-goal : temps réel ; Enedis publie la veille, et il n'y a pas de module sur le compteur.
- Non-goal : production solaire, que le PRD citait ; la maison n'a pas de panneaux.
- Non-goal : heures creuses ; le contrat est au tarif de base.
- Non-goal : téléphone et invité.
- Touch point : écran « Historique » ; owner: epic-application-v1 (story 7).

## References

- conception — _bmad-output/initiative-nestor-ia/tickets/epic-energie-linky/arch-epic-energie-linky/arch-epic-energie-linky.md
- adr — docs/architecture/adr/0026-releve-linky-par-le-hub.md
- plugin actuel — https://github.com/vzwingma/DomoticzLinky

## Notes

- Decision: 2026-12-31 (VinZ & Caro) — tarif de base, coût en euros voulu ; web et tablette seulement ; reprise du passé si elle tient dans 3 requêtes par jour ; consultation d'abord.
- Decision: 2026-12-31 (VinZ & Caro) — d'accord avec le relevé par le hub, la base MongoDB commune, l'arrêt du plugin Domoticz et l'absence de production solaire.
- Decision: 2026-12-31 (VinZ & Caro) — l'alerte d'une journée hors de l'ordinaire reste une idée au backlog : story 3.
- Decision: 2026-12-31 (VinZ & Caro) — conception validée ; tarif depuis le 1er octobre : 0,22861 € TTC par kWh et 187,12 € TTC d'abonnement par an, publiables dans le dépôt.
- Assumption: ce 1er octobre est celui de 2026 ; avant cette date, des kWh sans euros, faute des anciens prix.
