---
id: 1
type: story
title: "Relever et conserver la consommation Linky"
parent: epic-energie-linky
covers: [E08-REQ-01, E08-REQ-02, E08-REQ-03, E08-REQ-04, E08-REQ-05, E08-REQ-06, E08-REQ-07, E08-REQ-08, E08-REQ-09]
okrs: [OKR-1]
invariants: [INV-1, INV-3]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-energie-linky/epic-energie-linky.md, _bmad-output/initiative-nestor-ia/tickets/epic-energie-linky/arch-epic-energie-linky/arch-epic-energie-linky.md, docs/architecture/adr/0026-releve-linky-par-le-hub.md, docs/architecture/adr/0025-historique-mongodb-atlas-tenu-par-le-hub.md, docs/hub/api.md, docs/hub/modele-donnees.md, deploy/pi/docker-compose.yml]
after: ["5.6"]
refined: true
hitl: true
risk: medium
---

# Relever et conserver la consommation Linky

> **Conception validée par VinZ & Caro le 31/12/2026.**

## Description

Chaque matin, le hub demande à Conso API la consommation des 7 derniers jours et la range dans MongoDB Atlas. Les premiers jours, il reprend aussi les totaux des années passées, un lot par jour. Une route rend les kWh et les euros d'une période. Une personne coupe le plugin de Domoticz et règle le jeton dans Portainer.

## Requirements

E08-REQ-01 à 09, dans la [fiche de l'epic](../epic-energie-linky.md#requirements).

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord), `INV-3` (identité obligatoire)
- Must not change : la route `/historique`, la collection `mesures`, l'API distante, `deploy/aws/`.
- Must not change : sans jeton ou sans base, le hub fonctionne comme avant et n'envoie aucune requête à Conso API.
- Non-goal : écrans (story 2) ; alerte de journée inhabituelle (story 3) ; puissance maximale ; production ; heures creuses.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E08-REQ-01 | Réponse réelle anonymisée de 3 jours | 5 248, 6 159 et 5 071 Wh | Test unitaire |
| E08-REQ-01 | Jours de 23 et 25 heures | 92 et 100 quarts d'heure, total juste | Test unitaire |
| E08-REQ-02 | Erreurs répétées, 10 redémarrages dans la journée | 3 requêtes au plus, jamais deux à la fois | Test d'intégration, faux Conso API |
| E08-REQ-02 | Base injoignable | Aucune requête | Test d'intégration |
| E08-REQ-03 | 4 jours de panne, puis 12 jours | Tout revient en un relevé ; puis un lot de 7 jours par jour | Test d'intégration, horloge simulée |
| E08-REQ-04 | Première mise en service | Un lot de totaux par jour, puis arrêt à la limite d'Enedis | Test d'intégration, horloge simulée |
| E08-REQ-05 | Changement de prix en cours de mois ; date sans tarif | Chaque jour à son prix ; `null` | Test unitaire |
| E08-REQ-06 | Jour, semaine, mois, année | Sommes justes, bornes à l'heure de Paris | Test d'intégration |
| E08-REQ-07 | Administrateur, utilisateur, invité | Admis, admis, 403 | Test négatif |
| E08-REQ-08 | Réponse 401 ; 3 jours sans donnée | `linky_refuse` ; `linky_en_retard` ; résolues au retour | Test d'intégration, horloge simulée |
| E08-REQ-09 | Tous les logs et erreurs d'un cycle | Ni jeton, ni numéro de compteur entier | Test |

Verify: après une semaine, chaque total est égal à celui du site d'Enedis.

## References

- conception — _bmad-output/initiative-nestor-ia/tickets/epic-energie-linky/arch-epic-energie-linky/arch-epic-energie-linky.md, AD-1 à AD-7
- contrat constaté — https://github.com/vzwingma/domotique/blob/master/docs/plans/011_reports/PHASE_0_CONTRAT_CONSO_API_V2.md

## Notes

- Constat (VinZ & Caro, 31/12/2026) : une requête `consommation_quotidienne` du 01/01/2025 au 01/01/2026 rend l'année entière, date de fin exclue.
- Replan (31/12/2026) : VinZ & Caro donnent les prix du kWh depuis septembre 2024, sans l'abonnement. `abonnementAnEur` devient facultatif ; `abonnementEur` vaut `null` pour les périodes où il n'est pas connu.
