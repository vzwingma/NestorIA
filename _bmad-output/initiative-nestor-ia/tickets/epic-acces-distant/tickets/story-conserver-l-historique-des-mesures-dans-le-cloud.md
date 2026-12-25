---
id: 6
type: story
title: "Conserver l'historique des mesures dans le cloud"
parent: epic-acces-distant
covers: [E05-REQ-36, E05-REQ-37, E05-REQ-38, E05-REQ-70, E05-REQ-71, E05-REQ-72, E05-REQ-73, E05-REQ-74, E05-REQ-75, E05-REQ-76, E05-REQ-77]
invariants: [INV-1, INV-3]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/epic-acces-distant.md, _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md, docs/architecture/adr/0025-historique-mongodb-atlas-tenu-par-le-hub.md, docs/hub/api.md, docs/hub/modele-donnees.md, deploy/pi/docker-compose.yml]
after: [3]
refined: false
hitl: true
risk: medium
---

# Conserver l'historique des mesures dans le cloud

> **Conception proposée le 25/12/2026, à valider par VinZ & Caro.** Aucun code avant leur accord.

## Description

Le hub relève les mesures de la maison et les envoie à MongoDB Atlas, qui les garde 5 ans. Un habitant relit une journée, une semaine, un mois ou une année par l'API du hub, sur le web ou la tablette, sans trou après une coupure d'internet. Une personne crée la base dans Atlas et règle son adresse dans Portainer.

## Requirements

- **E05-REQ-36 — Historique conservé :** WHEN une mesure change, NestorIA shall la conserver dans l'historique du cloud.
- **E05-REQ-37 — Historique consultable :** WHEN un habitant demande une période, à la maison ou à distance, le hub shall renvoyer les mesures de cette période.
- **E05-REQ-38 — Coupure rattrapée :** WHEN internet revient, le hub shall envoyer les mesures relevées pendant la coupure.
- **E05-REQ-70 — Trou visible :** IF aucune mesure n'est connue sur un intervalle, THEN NestorIA shall le signaler comme sans donnée.
- **E05-REQ-71 — Résumé par intervalle :** WHEN un habitant demande une période, NestorIA shall renvoyer la moyenne, le minimum et le maximum de chaque intervalle.
- **E05-REQ-72 — Droits de lecture :** IF un invité demande l'historique, ou un utilisateur celui des mesures techniques, THEN le hub shall refuser la demande.
- **E05-REQ-73 — Équipement muet :** WHEN un équipement devient injoignable, le hub shall marquer sa mesure comme inconnue à partir de cette heure.
- **E05-REQ-74 — Envoi sans doublon :** WHEN le hub renvoie une mesure déjà conservée, NestorIA shall n'en garder qu'une.
- **E05-REQ-75 — Durée de conservation :** WHEN une mesure atteint 5 ans, NestorIA shall l'effacer.
- **E05-REQ-76 — Historique injoignable :** IF la base de l'historique est injoignable, THEN le hub shall refuser la lecture avec le motif « historique_injoignable ».
- **E05-REQ-77 — Retard signalé :** IF des mesures attendent depuis 24 heures alors qu'internet fonctionne, THEN le hub shall ouvrir une alerte.

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord), `INV-3` (identité obligatoire)
- Must not change : l'API distante, les passerelles, les scénarios, `config/` et `deploy/aws/`.
- Must not change : une commande n'attend jamais l'historique ; sans la variable d'Atlas, le hub fonctionne comme avant.
- Non-goal : écrans et graphes (story 7 d'E06) ; Linky (E08) ; reprise de l'historique de Domoticz.
- Non-goal : présence, mode, phase et auteur des commandes, jamais envoyés à l'historique.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E05-REQ-36 | Porte ouverte puis refermée en 5 s ; température qui varie chaque minute | Deux points pour la porte ; un point par 5 minutes pour la température | Test d'intégration |
| E05-REQ-37, 71 | Un jour, une semaine, un mois, un an ; les deux jours de changement d'heure | Bornes à l'heure de Paris, moyenne pondérée par la durée, minimum et maximum justes | Test unitaire |
| E05-REQ-38 | Internet coupé 2 heures, hub redémarré pendant la coupure | Tous les points présents au retour, à leur heure de relevé | Test d'intégration, puis recette |
| E05-REQ-70 | Valeur stable 6 heures ; hub arrêté 6 heures | Valeur répétée ; puis `null` | Test unitaire |
| E05-REQ-72 | Administrateur, utilisateur, invité ; série du Raspberry Pi | Lecture admise, admise sauf Raspberry Pi, refusée | Test d'intégration |
| E05-REQ-73 | Équipement injoignable ; capteur de climat muet depuis 3 heures | `null` à partir de là | Test unitaire |
| E05-REQ-74 | Mêmes points envoyés deux fois | Aucun point en double | Test unitaire |
| E05-REQ-75 | Base neuve | Index d'effacement à 5 ans sur `jour` | Test d'intégration ; contrôle dans Atlas |
| E05-REQ-76 | Lecture pendant une coupure | 503 `historique_injoignable` en 6 s au plus ; les commandes marchent | Test d'intégration |
| E05-REQ-77 | Atlas refuse le hub 24 heures, internet en marche | Alerte `historique_en_retard`, résolue au rattrapage | Test d'intégration, horloge simulée |

Verify: une semaine de température du salon se relit sur le web et la tablette, y compris les heures où internet était coupé, et suit la courbe de Domoticz.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/epic-acces-distant.md, section Requirements
- architecture — _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md, section Story 6 (AD-70 à AD-78)
- adr — docs/architecture/adr/0025-historique-mongodb-atlas-tenu-par-le-hub.md

## Notes

- Decision: 2026-12-25 (VinZ & Caro) — base MongoDB Atlas, sur leur compte existant ; tout garder, notamment pour les suggestions de l'IA ; lecture sur le web et la tablette seulement, rien pour les invités ; pas de reprise de Domoticz.
- Assumption: le hub parle à Atlas sans passer par AWS (AD-70) ; projet Atlas et cluster gratuit réservés à NestorIA (AD-71) ; conservation de 5 ans. À confirmer par VinZ & Caro.
- Assumption: E05-REQ-37 vise désormais tout habitant, pas seulement l'administrateur, pour suivre les profils de la story 9 d'E06.
