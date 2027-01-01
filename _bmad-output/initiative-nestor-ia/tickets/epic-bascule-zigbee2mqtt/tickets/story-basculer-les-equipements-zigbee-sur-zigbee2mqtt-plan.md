---
title: 'Basculer les équipements Zigbee sur Zigbee2MQTT, lot 1 : hub prêt'
type: feature
ticket: '1'
created: '2026-12-23'
status: blocked
blocked_at: '2027-01-01'
blocked_reason: 'Bascule suspendue par VinZ & Caro (ADR-0031) ; lot 1 livré par la PR 104'
baseline_revision: '8128ef994568376de9b0ec0971cdf8a663f6ef10'
route: full
route_source: auto
risk: high
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-bascule-zigbee2mqtt/epic-bascule-zigbee2mqtt.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-bascule-zigbee2mqtt/arch-epic-bascule-zigbee2mqtt/arch-epic-bascule-zigbee2mqtt.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E04-REQ-03 à 13, E04-REQ-16, INV-1, INV-6, OKR-1, OKR-5

**Problem:** l'adaptateur Zigbee2MQTT sait commander, mais une panne du broker empêche tout le hub de démarrer, et il ne donne ni santé, ni carte, ni hors inventaire, ni appuis de bouton, ni sauvegarde.

**Approach:** compléter le hub selon AD-4, AD-5, AD-6, AD-9 et AD-10, et le prouver sur simulateur. Aucun équipement réel ne change de passerelle.

## Boundaries & Constraints

**Always:** règles d'alerte du socle inchangées ; l'adaptateur deCONZ reste ; chaque commande d'un appui est journalisée.

**Never:** modifier `config/`, `deploy/pi/docker-compose.yml` ou la maison (lots 2 et 3) ; ouvrir l'appairage (story 2) ; ajouter une route.

## I/O & Edge-Case Matrix

| Scénario | Entrée | Attendu |
| --- | --- | --- |
| Démarrage sans broker | port fermé | adaptateur créé tout de suite, équipements injoignables, commande refusée ; reprise seule au retour |
| État retenu | `last_seen` vieux de 30 h | état relu, heure à 30 h |
| Appui | `single`, `double` ; `hold` ; appui retenu | scénario lancé ; ignoré ; ignoré |
| Inverser un groupe | une lampe sur deux allumée ; allumée mais injoignable | tout éteint ; ne compte pas |
| Zigbee2MQTT arrêté 6 min | `bridge/state` offline | une alerte `zigbee2mqtt`, aucune par équipement, résolue au retour |
| Mosquitto arrêté 6 min | liaison perdue | une alerte `mosquitto`, aucune pour Zigbee2MQTT |
| Carte | réponse ; aucune réponse en 3 min | forme actuelle ; carte précédente gardée, nouvel essai à 3 h UTC |
| Hors inventaire | équipement appairé non déclaré | publié, sans commande possible |
| Sauvegarde | archive reçue ; Zigbee2MQTT muet | `zigbee2mqtt.zip` dans l'archive ; le reste déposé, `sauvegarde_en_echec` ouverte, nouvel essai dans une heure |

</frozen-after-approval>

## Code Map

- `composants/hub/internal/z2m/z2m.go` -- `Nouveau`, `abonner`, `recevoir`, `majEtat`, `couper` : connexion, session, états.
- `composants/hub/internal/deconz/sante.go` -- modèle de `Repond`, `Sante`, `Maillage`.
- `composants/hub/internal/supervision/supervision.go` -- `suivies`, `Controler`, `releverMaillages`, `Carte`.
- `composants/hub/internal/scenarios/scenarios.go`, `internal/modele/scenario.go`, `internal/config/scenarios.go`, `internal/phases/echeances.go` -- déclencheurs et actions.
- `composants/hub/internal/sauvegarde/`, `cmd/nestor-ia-hub/{main,sauvegarde,scenarios,surveillance}.go` -- archive et câblage.
- `composants/hub/internal/simulateur/simulateur.go`, `tests/` -- preuves.

## Design Notes

- Le broker est une passerelle de plus pour la supervision, dont `zigbee2mqtt` dépend : muette, elle suspend le contrôle de Zigbee2MQTT.
- Un message retenu met à jour l'état mais ne rend pas l'équipement disponible ; sa disponibilité vient de `/availability`.
- `sauvegarde tester` demande aussi l'archive Zigbee : sinon elle remplacerait celle du jour par une archive sans réseau Zigbee.

## Tasks & Acceptance

**Execution:**
- [x] `internal/z2m/` -- connexion en arrière-plan, `last_seen`, santé, carte, hors inventaire, appuis, archive (+ tests)
- [x] `internal/supervision/` -- mesures `mosquitto` et `zigbee2mqtt`, pas de cascade (+ tests)
- [x] `internal/{modele,config,phases,scenarios}` -- déclencheur `bouton`, action `inverser` (+ tests)
- [x] `internal/sauvegarde/`, `cmd/nestor-ia-hub/` -- `zigbee2mqtt.zip`, câblage (+ tests)
- [x] `internal/simulateur/`, `tests/`, `internal/api/openapi.yaml`, `internal/integration/` -- preuves
- [x] `docs/` -- documentation, graphe

**Acceptance Criteria:**
- Chaque ligne de la matrice a un test qui passe ; `go test -race ./...` et `config verifier` passent.
- `git diff` ne touche ni `config/` ni `deploy/pi/docker-compose.yml`.

## Implementation Notes

- 2026-12-23 : plan non soumis à une approbation séparée. VinZ & Caro ont demandé d'avancer sur l'implémentation, avec une fusion la semaine du 5 janvier.

- Implémenté directement. Essai manuel sur un vrai Mosquitto 2.0.18 avec les binaires du hub et du simulateur : démarrage sans broker, arrivée, arrêt et retour du broker, hub redémarré avec un appui retenu (aucune commande), mort brutale du simulateur. La pile Docker sans internet passe par la CI (Docker absent ici).
- Le test de la configuration de bascule (E04-REQ-01, 02) et les recettes (E04-REQ-14, 15, 17, 18) appartiennent aux lots 2 et 3.

## Vérification de conception

- Archify `architecture-hub` : aucune erreur, aucune arête non déclarée nouvelle (12 avant, 12 après), aucun module non cartographié nouveau (6 avant, 6 après).
- Modèle de données : `bouton`, `appui` et `inverser` s'ajoutent aux scénarios, comme prévu par AD-6. `erd-modele` n'est pas modifié : il attend la validation de la conception (PR 100).
- Graphify : graphe reconstruit.

## Review Triage Log

| Constat | Verdict | Suite |
| --- | --- | --- |
| Alerte `sauvegarde_en_echec` refermée par un essai raté ou un redémarrage | medium | corrigé : seule une sauvegarde complète la résout ; testé |
| Une archive sans réseau Zigbee masque la dernière complète à la restauration | high | corrigé : l'archive du mois attend une sauvegarde complète, la restauration reprend le réseau de la dernière archive qui l'a et le dit ; testé |
| `sauvegarde tester`, Zigbee2MQTT arrêté, remplace l'archive du jour | low : l'erreur est affichée, l'archive du mois est gardée | rejeté |
| Zigbee2MQTT jamais annoncé au broker : équipements `inconnue`, pas `injoignable` | low : seulement avec un broker vide ; l'alerte `zigbee2mqtt` s'ouvre | rejeté |
| Équipement renommé dans Zigbee2MQTT annoncé joignable | medium | corrigé : injoignable, et hors inventaire sous son nouveau nom ; testé |
| Commande d'un volet pendant une panne non prouvée | medium | test d'intégration ajouté |
| `docs/hub/api.md` : heure de l'état, `uniqueid` | low | corrigé |
| Conception non validée | hors code : VinZ & Caro ont demandé l'implémentation ; fusion après leur relecture, semaine du 5 janvier | signalé dans la PR |
| `erd-modele` sans `inverser` ni `bouton` | hors code : après validation de la PR 100 | signalé dans la PR |
| Publication du graphe Graphify | à faire après la fusion | signalé dans la PR |

## Verification

- `cd composants/hub && go vet ./... && go test -race ./...`
- `cd composants/hub && go run ./cmd/nestor-ia-hub config verifier --config ../../config`, puis `--config ../../tests/config`
