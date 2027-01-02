---
title: 'Fiabiliser le pilotage local du hub'
type: feature
ticket: 6
created: '2026-12-21'
status: done
baseline_revision: '733ac24db1fe1e3b9e6eb02c4b2fdb744cd6ea2a'
route: full
route_source: auto
risk: medium
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md
  - docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md
  - docs/hub/api.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E01-REQ-57 à E01-REQ-76, INV-1, INV-3, INV-6, INV-7, OKR-3

**Problem:** Le hub perd le résultat d'une commande à l'arrêt, reste sourd ou bloqué après une coupure du broker, et accepte des requêtes, durées et fichiers mal formés.

**Approach:** Appliquer la section « Story 6 » de l'arch-epic (AD-11 à AD-17), validée par VinZ & Caro le 21/12/2026 avec le format du journal inchangé.

## Boundaries & Constraints

**Always:** INV-1 (aucun accès internet), INV-3 (jeton sur chaque route), INV-6 (journal complet, dans la limite acceptée par AD-14), INV-7 (déploiement par images). Motifs existants, format du journal et jetons déjà émis inchangés. Chaque réponse ajoutée a sa requête Bruno, son test d'intégration et son parcours Playwright, sauf `journal_indisponible`, impossible à provoquer dans la pile e2e.

**Never:** groupes (story 1.2) ; vivacité, rotation du journal, authentification Mosquitto, rôle `enfant` (E05) ; nouveau module ou nouvelle dépendance.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E01-REQ-57 | Arrêt | SIGTERM pendant une commande en attente | réponse 200, résultat au journal, sortie sans erreur | attente ≤ délai d'accusé + 3 s |
| E01-REQ-58 | Retour du broker | broker relancé sans message retenu | équipement disponible au message suivant ; commande 200 | — |
| E01-REQ-59 | Broker coupé | commande | 503 `injoignable`, rien publié à la reprise | commande en attente : 503 |
| E01-REQ-60 | Abonnement muet ou refusé | délai dépassé | erreur consignée, équipements injoignables, nouvel essai | — |
| E01-REQ-61 | État ancien ou retenu | reçu avant l'envoi | pas un accusé : 504 `sans_accuse` | — |
| E01-REQ-62 | Horloge en retard | émission à +3 min ; +10 min | accepté ; refusé ; expiration stricte | — |
| E01-REQ-63 | Texte long | chemin de 5 000 caractères | 200 caractères au journal | — |
| E01-REQ-64 | Dernière ligne coupée | ouverture puis écriture | ligne ignorée, entrée relue intacte | — |
| E01-REQ-65 | Journal en panne | commande | 503 `journal_indisponible`, aucune publication | entrée en échec gardée et réécrite |
| E01-REQ-66 | Écriture de la clé en échec | — | aucun fichier laissé, erreur | clé existante jamais écrasée |
| E01-REQ-67 | Délai d'accusé | `2`, `0s`, `20s` | démarrage refusé, variable nommée | — |
| E01-REQ-68 | Validité négative | `jeton emettre` | refusée | — |
| E01-REQ-69 | Méthode non prévue | `POST /pieces` | 405, `Allow` ; sans jeton 401 | — |
| E01-REQ-70, 71 | Corps de 5 Ko ; `{…}{…}` | commande | 413 ; 400 ; rien publié | journal `refus` |
| E01-REQ-72 | Équipements vides ; même nom | démarrage | refusé, fichier et nom cités | — |
| E01-REQ-73, 74 | Dépôt | CI | un `openapi.yaml` ; actions épinglées | test en échec sinon |
| E01-REQ-75, 76 | `Arreter` deux fois ; `-h` | — | aucune panique ; aide, code 0 | — |

</frozen-after-approval>

## Code Map

- `composants/hub/cmd/nestor-ia-hub/main.go` -- `servir` (rend la main avant la fin de `Shutdown`), `drapeaux` (erreur de durée ignorée), `executer` (aide).
- `composants/hub/internal/z2m/z2m.go` -- `abonner`, `toutInjoignable`, `majEtat`, `Commander` ; modèle : `deconnecter` et `coupe` de `deconz.go`.
- `composants/hub/internal/deconz/deconz.go` -- `traiter`, `relire`, `appliquer` : heure de réception pour l'accusé seulement.
- `composants/hub/internal/journal/journal.go` -- `Ouvrir`, `relire`, `Ecrire` ; ajouter `Pret`.
- `composants/hub/internal/jeton/jeton.go` -- `Generer`, `Emettre`, `Verifier`.
- `composants/hub/internal/api/api.go` -- `Handler`, `commander` ; ne pas déclarer de route sans méthode à côté de `GET /equipements/{id}` (panique de ServeMux).
- `composants/hub/internal/integration/contrat_test.go` -- `TestBrunoParRoute` refuse une requête hors contrat : admettre celles qui attendent 405.

## Tasks & Acceptance

**Execution:**
- [x] `composants/hub/internal/journal/` -- bornes, réparation, entrée gardée, contrôle préalable (+ tests) -- AD-14, AD-15
- [x] `composants/hub/internal/jeton/` -- horloge, clé atomique, validité (+ tests) -- AD-16, AD-17
- [x] `composants/hub/internal/z2m/`, `internal/deconz/` -- connexion et accusé (+ tests) -- AD-12, AD-13
- [x] `composants/hub/internal/api/` -- 405, 413, 400, 503, OpenAPI (+ tests) -- E01-REQ-65, 69 à 71
- [x] `composants/hub/internal/config/`, `internal/simulateur/` -- équipements, arrêt répété (+ tests) -- E01-REQ-72, 75
- [x] `composants/hub/cmd/nestor-ia-hub/` -- arrêt, délai, aide (+ tests) -- AD-11, E01-REQ-67, 76
- [x] `tests/bruno/`, `tests/playwright/` -- 405, 413, 400
- [x] `.github/workflows/hub.yml`, `deploy/pi/docker-compose.yml`, `docs/` -- action épinglée, délai d'arrêt, contrat unique, documentation -- E01-REQ-73, 74

**Acceptance Criteria:**
- OKR-3: WHEN 50 commands run in the e2e stack, the hub shall keep a p95 of 160 ms or less.
- Trous de la revue de la story 1 : jeton sans sujet, sans appareil ou de rôle inconnu, 504 `sans_accuse`, 503 `annulee`, compaction du journal et sous-commandes sont chacun couverts par un test.

## Implementation Notes

- 405 : un second routeur, sans méthode, retrouve la route et l'en-tête `Allow` ; ServeMux refuse les deux formes dans le même routeur.
- `main` (PR 47) est fusionné dans la branche : le diff de la story se lit depuis `origin/main`, pas depuis `baseline_revision`.
- La pile Docker, Bruno et Playwright n'ont pas été lancés en session : ils le sont par la CI de la PR 46.
- 2026-12-21 : vérification sur le Pi faite par VinZ & Caro. Story passée à `done`.

## Vérification de conception

- Archify, erreurs : 0 avant (`733ac24`), 0 après. Liens non déclarés : 7 avant, les mêmes 7 après. Modules non cartographiés : 3 avant, les mêmes 3 après.
- Modèle de données : aucune structure ajoutée ; `config/` ne change pas ; deux contrôles de démarrage de plus (nom unique, au moins un équipement), décrits dans `docs/hub/modele-donnees.md`.
- Aucun écart de conception. `meta.repository.revision` du diagramme du hub mis à jour, son contenu inchangé.

### Contre-vérification de la campagne — 2027-01-02

- Graphify : le graphe courant a servi à suivre les appelants de l'arrêt HTTP, des callbacks Zigbee2MQTT et du simulateur. Aucune modification de code ni de diagramme dans ce sous-lot.
- Archify : comparaison de la base de conception `733ac24` et de la livraison `0a11ef3` avec le même outil. Les archives sans `.git` sont détectées avec la racine `.` et ne raccordent aucune source du diagramme. En rétablissant le préfixe `composants/hub` dans les deux graphes analysés, on retrouve 9 composants raccordés sur 13, **0 erreur, les mêmes 7 liens non déclarés** (`api → config`, `deconz → modele`, `pilotage → modele`, `sim → config/deconz/z2m`, `z2m → modele`) et **les mêmes 3 modules non cartographiés** (`cmd/nestor-ia-hub`, `internal/deconz/faux`, `internal/simulateur`). Pas de nouveau lien ni module à inscrire au diagramme.
- Référence de la campagne `a81de2f` : 0 erreur, 0 lien non déclaré, 8 modules non cartographiés. Il s'agit d'un état ultérieur, pas d'un delta imputable à S6. Pas de structure de données ajoutée dans ce sous-lot ; le risque sur l'ordre d'arrêt relève du contrat AD-11, indépendamment de la carte des dépendances.

## Plan Change Log

## Review Triage Log

| Constat | Verdict | Preuve et suite | Voie |
|---|---|---|---|
| api.go, corps de plus de 4 096 octets mal formé → 400 | medium | Le décodeur s'arrêtait à l'erreur JSON avant la borne. Corps lu en entier d'abord ; cas ajouté à `TestCorpsMalFormes`. | patch |
| journal.go, commande évincée par des refus pendant une panne | medium | `enAttente[1:]` retirait la plus ancienne. Le refus excédentaire n'est plus gardé, les commandes le sont ; test adapté. | patch |
| journal.go, entrées en échec non reprises à l'arrêt | medium | `Fermer` n'appelait pas `vider`. Dernier essai ajouté, avec test. | patch |
| z2m.go, perte signalée après la reconnexion | high | paho 1.5.2 lance `reconnect` et `OnConnectionLost` sans ordre : tout restait injoignable jusqu'à la coupure suivante. `perdre` ignore une perte si la liaison est rouverte ; test ajouté. | patch |
| deconz.go, heure prise après la relecture synchrone | low | Réel mais seulement si un équipement est ajouté ou retiré de deCONZ au moment d'une commande ; corriger demande une seconde goroutine de lecture. Rejeté. | reject |
| deconz_test.go, accusé postérieur non testé | medium | Retirer `depuis` ne cassait aucun test. `TestAccusePosterieurALEnvoi` ajouté. | patch |
| main.go, `id -h` et `version -h` sans aide | low | Vérifié ; correction directe, `TestAide` étendu. | patch |
| main.go, WriteTimeout de 15 s sous le plus long délai admis | low | Vérifié pour un délai proche de 15 s ; délai d'écriture porté à 28 s. | patch |
| deploiement.md non mis à jour | low | L'arch-epic le cite ; règle sur `stop_grace_period` ajoutée, mode d'emploi au wiki. | patch |
| candidate.json, révision non mise à jour | low | Règle d'AGENTS.md ; révision mise à jour. | patch |

## Verification

**Commands:**
- `cd composants/hub && gofmt -l . && go vet ./... && go test -race -count=1 ./...` -- expected: aucune sortie de gofmt, tests verts
- `cd composants/hub && go run ./cmd/nestor-ia-hub config verifier --config ../../config` (et `../../tests/config`) -- expected: valide
- Pile Docker sans internet (`docs/exploitation/deploiement.md#tests-de-bout-en-bout`), exécutée par la CI -- expected: verte

## Code Review

### 2027-01-02

Sous-lot arrêt, MQTT, accusés, délai CLI et simulateur de la PR 48 (`0a11ef3^1..0a11ef3`, 9 fichiers). Les quatre lentilles ont répondu ; constats revérifiés sur `a81de2f`. **1 décision rendue, 9 correctifs proposés, 4 reports ou renvois (dont le REPLAN), 2 constats écartés.** Le journal, les jetons, l'API et les contrats ont un sous-lot distinct.

Le [run Hub à `a81de2f`](https://github.com/vzwingma/NestorIA/actions/runs/53273939553) confirme les tests Go d'intégration et de contrat, ainsi que les trois lots Docker sans internet. La relance locale ciblée s'est arrêtée avant les assertions : Windows a refusé l'exécution des binaires de test (`Access is denied`), même avec `GOTMPDIR=C:\Temp`. Le test local de SIGTERM est de toute façon ignoré sous Windows. Aucun essai sur le Pi.

- [x] [Review][Decision] Préserver la trace des commandes admises à l'arrêt (élevé) — VinZ a retenu l'option 1 : arrêter l'admission au signal et annuler puis attendre les commandes admises avant de fermer le journal, dans un budget compatible avec Docker. AD-11 prévoit une grâce de `delaiAccuse + 3 s` (5 s par défaut), alors que la lecture HTTP peut durer 10 s. Après `Close`, le hub attend les goroutines d'arrêt du serveur, pas les handlers ; une commande admise peut donc se terminer sans que son résultat soit inscrit dans le journal (`composants/hub/cmd/nestor-ia-hub/main.go:317–323,405–453`, `composants/hub/internal/api/commandes.go:144–171`).
- [ ] [Review][Patch] Lier l'envoi MQTT à la session qui a confirmé l'abonnement : Paho peut rouvrir le transport avant le nouveau SUBACK, et une commande invalidée entre le contrôle et `Publish` peut partir sur la nouvelle liaison (élevé ; ce n'est pas un rejeu par le broker) [composants/hub/internal/z2m/z2m.go:426]
- [ ] [Review][Patch] Empêcher les callbacks d'une session MQTT révolue de modifier l'état, la disponibilité ou un accusé après reconnexion, même si Paho les a déjà planifiés (élevé) [composants/hub/internal/z2m/z2m.go:305]
- [ ] [Review][Patch] Invalider les attentes et remettre l'état injoignable à la fermeture explicite, sans qu'un abonnement tardif les réactive [composants/hub/internal/z2m/z2m.go:182]
- [ ] [Review][Patch] Donner au drapeau `--delai-accuse` valide la même priorité sur une variable d'environnement illisible que sur une variable hors bornes ; vérifier le refus sans surcharge [composants/hub/cmd/nestor-ia-hub/main.go:122]
- [ ] [Review][Patch] Inclure l'attente de la file interne de `Publish` et de son token dans le budget de commande et terminer sur coupure : Paho 1.5.2 utilise 30 s par défaut pour l'entrée dans la file si `WriteTimeout` n'est pas réglé. La borne vient du code de Paho ; mesurer le délai effectif avec le double prévu en S1 [composants/hub/internal/z2m/z2m.go:448]
- [ ] [Review][Patch] Prouver que SIGTERM laisse aboutir et journaliser un accusé valide au-delà de l'ancienne grâce, dans une pile au budget d'arrêt cohérent, sans essai sur le Pi [composants/hub/cmd/nestor-ia-hub/main_test.go:243]
- [ ] [Review][Patch] Partir d'un vrai état `offline` dans le test de reconnexion et vérifier le retour à `inconnue` au SUBACK puis à `disponible` au premier état sans annonce `online` [composants/hub/internal/z2m/connexion_test.go:81]
- [ ] [Review][Patch] Observer la reprise avec un abonné prêt et des charges distinctes ; vérifier le refus HTTP pendant la coupure et l'absence de publication de la commande refusée [composants/hub/internal/z2m/connexion_test.go:109]
- [ ] [Review][Patch] Prouver que le premier arrêt coupe réellement un simulateur connecté et que le second le laisse à l'arrêt [composants/hub/internal/simulateur/simulateur_test.go:10]
- [x] [Review][Defer] Faire cadrer la nouvelle garantie d'arrêt par Sofia [composants/hub/cmd/nestor-ia-hub/main.go:405] — le REPLAN doit préciser la frontière d'admission, l'annulation et l'attente des commandes admises, ainsi que le budget Docker. Validation de conception par VinZ & Caro avant toute implémentation ; l'orientation n'est pas l'autorisation de coder.
- [x] [Review][Defer] Ordre et horodatage des callbacks MQTT au sein d'une même session [composants/hub/internal/z2m/z2m.go:305] — déjà ouvert dans le [plan S1](story-piloter-en-local-un-equipement-simule-plan.md#code-review) ; vérifier aussi le cas d'un callback d'état ancien exécuté après le début de l'envoi. Distinct des callbacks qui traversent une reconnexion.
- [x] [Review][Defer] Écart entre le seuil local d'accusé et l'envoi effectif [composants/hub/internal/z2m/z2m.go:441] — déjà ouvert pour MQTT dans le plan S1 ; pour deCONZ la fenêtre transport et la limite d'attribution AD-13 sont déjà suivies par S5/S7. Pas de nouvel écart de contrat.
- [x] [Review][Defer] Mesure du p95 spécifique à deCONZ [tests/playwright/tests/deconz/piloter-equipement-deconz.spec.ts:21] — la série E2E de S6 porte sur le simulateur MQTT. Rattacher la mesure logicielle et la vérification de `delaiMs` au suivi S5/S1, sans en déduire un délai de basculement physique.

#### Rejected

- Accusé deCONZ faussé par un événement attendu derrière une relecture REST : faux sur `a81de2f`, la lecture WebSocket est séparée et horodatée ; `TestRelectureNeBloquePasLeFlux` vérifie cette séparation.
- Confirmation de commande par un instantané REST retardé après une coupure : faux sur `a81de2f`, la relecture ne sert pas d'accusé ; `TestReprisePendantCommandeSansAccuse` vérifie cette barrière.
