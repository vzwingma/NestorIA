---
title: 'Corriger les constats de la revue deCONZ (story 1.5)'
type: bugfix
ticket: ''
created: '2026-12-21'
status: in-review
baseline_revision: '0a11ef362e51e68cc500efe51e9479caa0581a4a'
route: full
route_source: auto
risk: high
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 1
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-les-vrais-equipements-zigbee-par-deconz.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md
  - composants/hub/README.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E01-REQ-35, E01-REQ-36, E01-REQ-38, E01-REQ-39, E01-REQ-51, E01-REQ-52, E01-REQ-61, INV-1, INV-3, INV-6, OKR-1, OKR-3.

**Problem:** Des commandes deCONZ concurrentes ou interrompues peuvent produire un état ou un accusé trompeur. Plusieurs tests peuvent passer sans exercer le comportement annoncé ou échouer selon l'ordre d'exécution.

**Approach:** Appliquer les corrections encore pertinentes de la [revue](https://github.com/vzwingma/NestorIA/commit/17c803b3dfe6de19fb36ccf1ab6ddcebc9fa6554) sur le socle 1.6 ; associer un test de régression à chaque groupe de défauts.

## Boundaries & Constraints

**Always:** INV-1, INV-3, INV-6 ; préserver AD-3, AD-4, AD-5, AD-6, AD-13, et le journal durci par la 1.6.

**Never:** changer l'API, le modèle public, Zigbee2MQTT, Domoticz ou le statut `done` de la 1.5 ; changer le traitement d'une mesure dont la ressource disparaît sans décision ; envoyer de commandes au Pi ; inclure la relance historique d'Archify dans le lot.

## I/O & Edge-Case Matrix

| ID | Scénario | Entrée / état | Résultat observable | Erreur |
| --- | --- | --- | --- | --- |
| E01-REQ-35 | Commande remplacée | Deux commandes opposées ; le premier `PUT` est retardé | L'ancienne commande ne peut pas écraser la nouvelle par inversion des envois | `409` pour l'attente remplacée |
| E01-REQ-36 | Flux perdu pendant le `PUT` | La passerelle n'a pas encore renvoyé sa réponse REST | Pas d'accusé ni de succès sur un état en cache | `503` |
| E01-REQ-35, E01-REQ-61 | Accusé événementiel | État concordant dans un instantané REST ou événement antérieur à l'envoi | Aucun accusé ; une lumière variable est confirmée à son niveau attendu | `504` sans confirmation |
| E01-REQ-35, E01-REQ-38 | État inchangé ou retour REST invalide | Réponse à la commande synchrone, sans événement | Confirmer seulement sur un succès deCONZ valide ; ne suivre aucune redirection | `503` pour un refus ou une réponse invalide |
| E01-REQ-36, E01-REQ-39, E01-REQ-51, E01-REQ-52 | Flux chargé ou reconnexion | Inventaire relu pendant les événements, activité datée, nouvelle mesure | Les événements restent traités ; la mesure la plus récente prévaut, sans pression | Les échecs de session gardent la sémantique AD-4 |

</frozen-after-approval>

## Code Map

- `composants/hub/internal/deconz/deconz.go`, `client.go`, `conversion.go` : émission REST, `attente.depuis` de la 1.6, boucle WebSocket, relecture, conversions. Conserver la monotonicité de `misAJour` ; distinguer celle-ci de la fraîcheur par ressource.
- `composants/hub/internal/deconz/faux/`, `deconz_test.go`, `releve_test.go`, `composants/hub/internal/integration/deconz_test.go` : réglages et journal du faux pour observer les étapes sans temporisations arbitraires. Utiliser le relevé pour contrôler l'activité datée, sans identifier un équipement par son libellé.
- `composants/hub/cmd/nestor-ia-hub/main_test.go`, `composants/hub/internal/integration/api_test.go`, `tests/bruno/equipements/lister-equipements.bru`, `tests/playwright/tests/deconz/piloter-equipement-deconz.spec.ts` : démarrage sans MQTT, couverture d'inventaire, filtre Salon et double trace.

## Tasks & Acceptance

**Execution:**
- [x] `composants/hub/internal/deconz/client.go` et `conversion.go` — refuser les redirections et valider les confirmations métier ; couvrir le rallumage au niveau mémorisé, le refus HTTP 200 et l'état inchangé.
- [x] `composants/hub/internal/deconz/deconz.go` et tests spécialisés — ordonner les envois par équipement, départager coupure et remplacement, séparer instantané et accusé ; recharger sans bloquer le flux, préserver l'ordre des données datées et vérifier les événements d'activité.
- [x] `composants/hub/internal/deconz/faux/` et tests Go d'intégration — rendre déterministes inscription, attente et erreurs de goroutine ; vérifier ports distincts, relecture des nouvelles mesures, ajout à chaud, journal du remplacement et durée jusqu'à l'accusé.
- [x] `composants/hub/cmd/nestor-ia-hub/main_test.go`, `composants/hub/internal/integration/api_test.go`, `tests/bruno/`, `tests/playwright/` — exercer deCONZ sans MQTT, attendre la mesure MQTT quand elle est requise, vérifier les UUID, le salon de l'environnement et les deux nouvelles entrées de journal.

**Acceptance Criteria:**
- INV-6: WHEN une commande est confirmée ou remplacée, le journal contient son résultat, son auteur et son origine.
- E01-REQ-39: WHEN Bruno demande le salon de son environnement, la réponse contient les équipements attendus.
- OKR-3: WHEN le faux retarde l'événement après le retour REST, `delaiMs` inclut cette attente ; la mesure réelle ≤ 160 ms reste une validation sur Pi, distincte de cette régression automatisée.
- OKR-3: WHEN le faux répond sans retard injecté, le parcours automatisé vérifie une borne de non-régression de la latence deCONZ distincte de la mesure matérielle.

## Implementation Notes

- Le créneau par équipement est libéré à la fin du `PUT`, avant l'attente de l'accusé. Une prise ou une lumière indépendante ne partage pas ce créneau.
- La fraîcheur est suivie par ressource et par capacité. `misAJour` reste monotone par équipement et prend aussi en compte `attr.lastseen`. La valeur d'une ressource disparue reste traitée comme avant.
- Les parcours sans retard utilisent une borne de 500 ms. Le test Go avec un événement retardé de 250 ms vérifie le même `delaiMs` dans la réponse et le journal.

## Plan Change Log

## Review Triage Log

| Constat | Verdict | Route | Preuve |
| --- | --- | --- | --- |
| Faux succès si le cache précède une commande remplacée (`deconz.go`, `envoyer` et `accuse`) | high | intent_gap | Un allumage peut avoir reçu un succès REST sans que le flux ait encore publié son nouvel état. L'extinction suivante lit l'ancien `on=false`, active `dejaAtteint` puis répond sur le seul succès REST. Il faut décider quoi faire quand l'état avant le nouveau `PUT` n'est plus certain. |
| Événement reçu entre la pose du seuil et l'envoi HTTP (`deconz.go`, `envoyer`) | medium | defer | Le seuil local précède le début du transport ; un événement indépendant peut arriver dans cet intervalle. Le même intervalle existait dans `0a11ef3` dès l'inscription de l'attente ; la correction le réduit, sans introduire d'identifiant de commande (limite AD-13). |
| Traitement tardif d'un `PUT` après son échéance (`deconz.go`, `Commander`) | medium | defer | Le créneau ordonne les envois locaux. Après une expiration HTTP, la passerelle peut encore traiter l'ancien `PUT` ; elle ne confirme pas son annulation. L'absence de cette garantie est antérieure à la correction. |
| `delaiMs` inclut la fin du REST si l'événement le précède (`api.go`, `commander`) | medium | defer | L'API horodate le retour du pilote, et le pilote attend un REST valide avant de rendre le résultat. La référence faisait déjà ce calcul et attendait aussi le retour REST ; le test ajouté couvre l'ordre inverse. |
| Contrôles du graphe interactif disparus (`docs/graphify/graph.html`) | low | patch | Le rendu régénéré ne reprend ni `Hulls` ni `Group by first word` présents dans la référence ; préserver ces contrôles dans le rendu final. |
| Publication de la page Diagrammes et du wiki en attente | low | defer | Le HTML Graphify a changé ; la publication est une opération distincte, à effectuer après résolution de la revue. Rien n'a été poussé. |

Revue suspendue avant livraison : arbitrer avec Sofia la preuve requise après une commande remplacée dont l'effet reste inconnu, puis faire valider ce cas. Les résultats automatisés ci-dessous ne couvrent pas ce scénario. Le diff actuel est conservé localement ; la story d'origine reste `done`.

## Design Notes

Sérialiser les émissions REST, pas les attentes WebSocket. Ne pas tenir le verrou global pendant le réseau. Une commande en file déjà remplacée n'est pas envoyée ; un `PUT` déjà parti termine son émission bornée avant le suivant. Un instantané met à jour l'état sans confirmer une commande. Aucune nouvelle dépendance, route ni contrat de déploiement.

## Verification

- Depuis `composants/hub` : `go vet ./...` et `go test ./...` sur Linux ; exécuter aussi les tests ciblés de concurrence avec `-race`.
- CI du hub : pile Docker isolée, exécution de `tests/parcours.sh` (intégration, Bruno, Playwright). Ne pas assouplir la règle Defender pour valider.
- Revue BMAD : vérifier Graphify et le contrôle de conception du diff de correction avec l'outillage autorisé ; signaler ce qui reste non vérifiable, sans ajuster les diagrammes pour masquer un écart.

Résultats sur le diff final : `go vet ./...` et `go test -count=1 ./...` réussis sur une copie Linux propre ; tests ciblés de concurrence réussis avec `-race -count=2` (deCONZ et intégration). Le parcours officiel `tests/parcours.sh` réussit dans la pile Docker sans internet : intégration Go externe, 18/18 requêtes et 31/31 assertions Bruno, 11/11 tests Playwright. Aucune commande ni nouvelle mesure sur le Pi.

## Vérification de conception

- Graphify : graphe régénéré ; `demarrerPasserelles` reste l'appelant de production hors diff. Le démarrage sans MQTT et le passage par le pilote dans l'API sont exercés sans modification de ces appelants. Aucune publication.
- Archify sous Linux, même diagramme sur `0a11ef3` et sur le diff final : 0 → 0 erreur, 7 → 7 arêtes non déclarées, 3 → 3 modules non cartographiés ; aucun écart de conception. Un signal informatif de complexité concerne le canal de contrôle du faux.
- ERD : aucun changement d'entité, d'adresse ou de contrat public ; diagrammes de conception inchangés.
