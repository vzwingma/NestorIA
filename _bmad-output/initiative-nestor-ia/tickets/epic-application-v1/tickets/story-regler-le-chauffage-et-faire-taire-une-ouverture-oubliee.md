---
id: 6
type: story
title: "Régler le chauffage et faire taire une ouverture oubliée"
parent: epic-application-v1
covers: [E06-REQ-31, E06-REQ-33, E06-REQ-77, E06-REQ-78, E06-REQ-79, E06-REQ-80, E06-REQ-81, E06-REQ-82, E06-REQ-83, E06-REQ-84, E06-REQ-85, E06-REQ-86]
okrs: [OKR-4]
invariants: [INV-1, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/DESIGN.md, docs/hub/api.md]
after: [1, "2.2", "3.3"]
refined: true
hitl: true
risk: medium
---

# Régler le chauffage et faire taire une ouverture oubliée

> **Conception validée par VinZ & Caro le 25/12/2026**, avec l'onglet « Températures ». Livrée et vérifiée par VinZ & Caro le 25/12/2026.

## Description

Un administrateur règle la consigne du chauffage dans l'onglet « Températures », ou choisit le hors gel, et voit si le thermostat l'a prise. Il y lit aussi la température et l'humidité de chaque pièce. Il fait taire une ouverture oubliée d'un appui. Une personne met à jour le hub dans Portainer et installe le nouvel APK.

## Requirements

- **E06-REQ-31 — Chauffage :** WHEN un administrateur règle la consigne ou le hors gel, l'application shall afficher la valeur confirmée par le hub.
- **E06-REQ-33 — Laisser ouvert :** WHEN un administrateur choisit « Laisser ouvert » sur une ouverture oubliée, l'application shall faire taire ses rappels.
- **E06-REQ-77 — Un réglage, une commande :** WHEN un administrateur termine un réglage de la consigne, l'application shall envoyer une seule commande, avec la dernière valeur choisie.
- **E06-REQ-78 — Demande en attente :** WHILE le thermostat n'a pas confirmé une consigne, l'application shall afficher la valeur demandée et la valeur en place.
- **E06-REQ-79 — Demande sans suite :** IF le thermostat ne confirme pas une demande affichée, THEN l'application shall le dire et donner la consigne en place.
- **E06-REQ-80 — Limites du hub :** L'application shall régler la consigne entre les limites, au pas et au hors gel publiés par le hub.
- **E06-REQ-81 — Prochain réglage :** WHERE un scénario actif règle le chauffage, l'application shall afficher l'heure et la valeur du prochain réglage automatique.
- **E06-REQ-82 — Chauffage arrêté :** WHILE le thermostat est arrêté hors du hub, l'application shall avertir qu'une consigne peut rester sans effet.
- **E06-REQ-83 — Rappels arrêtés :** WHILE les rappels d'une ouverture sont arrêtés, l'application shall l'indiquer à la place du bouton.
- **E06-REQ-84 — Onglet Températures :** WHEN un administrateur ouvre l'onglet « Températures », l'application shall afficher le thermostat, puis la température et l'humidité de chaque pièce mesurée.
- **E06-REQ-85 — Températures sur le plan :** WHERE l'écran est large et en paysage, l'onglet « Températures » shall afficher les mesures sur le plan et le thermostat à droite.
- **E06-REQ-86 — Mesure ancienne :** IF un capteur est injoignable ou muet, THEN l'application shall estomper ses mesures et les marquer d'une icône, sur tous les écrans.

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord), `INV-6` (journal complet)
- Must not change : le contrôle, l'envoi et le journal d'une consigne dans le hub ; les règles des scénarios.
- Must not change : les réglages des lumières et des volets.
- Livrables de test (E01-REQ-46 à 48) : requête Bruno, test d'intégration et parcours Playwright pour le champ `limites`.
- Non-goal : arrêter ou relancer le chauffage, changer les valeurs des scénarios, chauffe-eau, graphe des températures (story 7).
- Non-goal : route et délais des rappels (story 3 d'E03) ; bouton dans une notification (story 5).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E06-REQ-31 | Consigne 19,5, puis hors gel | Cadran à 19,5, puis à 10, « Consigne confirmée » ; même valeur dans l'API | Playwright, fausse box |
| E06-REQ-77 | Six appuis rapides sur « + » ; curseur glissé ; onglet quitté avant 1 s | Une seule commande à chaque fois, dernière valeur | Playwright, journal du hub |
| E06-REQ-77 | Nouvelle valeur pendant un envoi | Elle part après la réponse ; elle est en place à la fin | Test unitaire |
| E06-REQ-78 | Thermostat simulé lent | « Demandée » 19,5, « réglé sur 21° », puis « Consigne » 19,5 | Playwright |
| E06-REQ-79 | Demande effacée sans confirmation | Phrase avec 19,5 et 21 | Test unitaire |
| E06-REQ-80 | Limites 12 à 25 ; hub sans `limites` | Cadran de 12 à 25 ; consigne lue, sans réglage | Test unitaire |
| E06-REQ-80 | Lecture du thermostat par l'API | `limites.consigne` : 10, 30, 0,5, hors gel 10 | Intégration, Bruno |
| E06-REQ-81 | Scénario à 23 h, valeur 19 ; scénario inactif ; hub sans `valeurRetenue` | « Réglage automatique à 23:00 : 19° » ; aucune ligne ; aucune ligne | Test unitaire |
| E06-REQ-82 | Régime `arret` | Avertissement, cadran utilisable | Test unitaire |
| E06-REQ-84 | Onglet sur téléphone ; pièce sans capteur | Thermostat, puis une tuile par pièce mesurée ; aucune tuile pour l'autre | Playwright |
| E06-REQ-85 | Même onglet à 1280 × 800 | Plan avec les mesures à gauche, thermostat à droite | Playwright |
| E06-REQ-86 | Capteur injoignable ou muet ; capteur sans mesure | Mesure estompée avec une icône ; « Inconnu » | Test unitaire, Playwright |
| AD-57 | Cinq onglets à 360 px de large | Aucun nom coupé | Playwright, puis contrôle sur les deux téléphones |
| E06-REQ-33, 83 | Ouverture oubliée, « Laisser ouvert » dans Alertes, puis dans la pièce | « Rappels arrêtés jusqu'à la fermeture » aux deux endroits ; plus de rappel | Playwright |
| E06-REQ-33 | Ouverture refermée juste avant l'appui | « Déjà refermé. », l'alerte passe aux terminées | Playwright |
| E06-REQ-08, 09 | Thermostat injoignable ; maison injoignable | Aucune commande possible | Playwright |
| INV-1 | Internet coupé, sur le Wi-Fi | Consigne envoyée et confirmée | Pile sans internet, puis contrôle au retour |

Verify: une consigne réglée dans l'application s'affiche sur le vrai thermostat, à distance puis internet coupé ; « Laisser ouvert » arrête les rappels d'une porte restée ouverte.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, section Requirements
- conception — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, section Story 6 (AD-51 à AD-57)
- chauffage — _bmad-output/initiative-nestor-ia/tickets/epic-tydom-natif/arch-epic-tydom-natif/arch-epic-tydom-natif.md, section Story 2 (AD-12 à AD-16)
- scénarios — _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md, sections Story 3 (en cours de conception) et Story 4 (AD-21, AD-23)

## Notes

- Decision: 2026-12-25 (VinZ & Caro) — conception validée avec un ajustement : un onglet « Températures » ; sur téléphone, le thermostat puis les tuiles des pièces ; sur le web et la tablette, le plan avec les mesures et le thermostat à droite. « Laisser ouvert » validé côté écran.
- Decision: 2026-12-23 (VinZ & Caro) — cadran de l'application actuelle, validé ; hors gel à 10 °C, consigne de 10 à 30 °C.
- Assumption: un réglage manuel tient jusqu'au prochain réglage automatique, comme validé pour la story 4 d'E03 ; l'écran l'annonce, il ne change pas cette règle.
- Assumption: la PR 108 n'est pas un préalable ; seule la ligne du prochain réglage l'attend.
- Question: le contrat des rappels est celui proposé par la story 3 d'E03, à valider avec elle.
