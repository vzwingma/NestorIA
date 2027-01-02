---
title: 'Piloter les vrais équipements Zigbee par deCONZ'
type: feature
ticket: 5
created: '2026-12-20'
status: done
baseline_revision: 'e8836062c91b67f7566ac55690f60e171099d18d'
route: full
route_source: auto
risk: medium
review: quick
review_source: pinned
lenses_ran: [quick]
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md
  - docs/architecture/adr/0006-deconz-transitoire.md
  - docs/hub/modele-donnees.md
  - docs/hub/api.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E01-REQ-35, E01-REQ-36, E01-REQ-38, E01-REQ-39, E01-REQ-51, E01-REQ-52, INV-1, INV-3, INV-6, OKR-1, OKR-3

**Problem:** Le hub ne pilote que des équipements simulés ; les 16 vrais équipements Zigbee restent sous Domoticz seul.

**Approach:** Adaptateur deCONZ isolé (REST pour commander, WebSocket pour l'état et l'accusé) derrière l'interface `Pilote`, selon l'arch-epic AD-1 à AD-10 validé par VinZ & Caro le 19/12/2026 ; inventaire réel dans `config/`, simulé dans `tests/config/`.

## Boundaries & Constraints

**Always:** INV-1 (aucun accès internet), INV-3 (jeton sur chaque route), INV-6 (chaque commande journalisée). Code deCONZ seulement dans `internal/deconz/` et `internal/deconz/faux/`, importé seulement par `cmd/` (AD-10). Client deCONZ limité à `GET` et `PUT …/lights/<id>/state` (AD-5). Clé deCONZ remplacée par `***` dans toute erreur et tout log (AD-6). Une route = OpenAPI + Bruno + test d'intégration + Playwright.

**Never:** groupes natifs (story 1.2), Freebox (1.3), supervision, `/topology`, pile, LQI (1.4) ; écriture de configuration, appairage ou groupe deCONZ ; modification des scripts Domoticz ; règle exécutée par le hub ; retrait de l'adaptateur `z2m`.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E01-REQ-35 | Allumer une lumière variable | `marche: true`, niveau mémorisé 40 | PUT `{on:true, bri:102}` ; 200 après l'événement WebSocket `on:true` ; journal `succes` | — |
| E01-REQ-35 | Pas d'événement | WebSocket muet 2 s | 504 `sans_accuse` | journal `echec` |
| E01-REQ-35 | Ressource injoignable | deCONZ répond `reachable:false` ou erreur | 503 `injoignable` | journal `echec` |
| E01-REQ-36 | Changement venu de Domoticz | événement `changed` `on:false` | état du hub `marche:false` sous 2 s | — |
| E01-REQ-36 | Flux coupé | WebSocket fermé | équipements `deconz` injoignables ; reconnexion 1 s → 30 s ; relecture `/lights`, `/sensors` | commande pendant la coupure : 503 |
| E01-REQ-38 | Session de tests | toutes les requêtes reçues par le faux deCONZ | uniquement GET et PUT `/lights/<id>/state` | test en échec sinon |
| E01-REQ-51 | Capteur climat | ressources `…-01-0402`, `-0405` | un équipement : `temperature`, `humidite` (÷100) ; `mesure` de sa pièce dans `/pieces` | — |
| E01-REQ-52 | Pression | ressource `…-01-0403` | ignorée, absente de l'état et des hors inventaire | — |
| E01-REQ-39 | Équipement non déclaré | ressource deCONZ sans entrée YAML | listée par `GET /api/v1/equipements/hors-inventaire` | aucune commande possible |
| INV-6 | Clé dans une erreur | URL d'erreur `net/http` | message avec `***` | — |

</frozen-after-approval>

## Code Map

- `composants/hub/internal/api/api.go` -- `Pilote`, `Routes()`, `commander` (mappe `z2m.Err*` lignes ~248-258), `listerPieces` : ajouter `mesure`, route hors inventaire, erreurs depuis `modele`.
- `composants/hub/internal/modele/modele.go` -- `Equipement.Adresse` (chaîne) ; ajouter `ErrInjoignable/ErrSansAccuse/ErrRemplacee`, type `Inconnu`.
- `composants/hub/internal/z2m/z2m.go` -- modèle d'adaptateur (attentes, remplacement, règle de mémoire `VersZ2M`) ; ses erreurs deviennent des alias de `modele`. Ne pas changer son comportement.
- `composants/hub/internal/config/config.go` -- `adresse.nom` en dur, `ProtocoleZ2M` seul : passer à un registre de protocoles (nom, clé d'adresse, validation).
- `composants/hub/cmd/nestor-ia-hub/main.go` -- `servir` : démarrer un adaptateur par protocole présent, aiguilleur, enregistrer `deconz` ; variables `NESTOR_IA_DECONZ_URL`, `NESTOR_IA_DECONZ_CLE`.
- `composants/hub/cmd/nestor-ia-sim/main.go` -- ajouter le mode `deconz` (faux deCONZ).
- `composants/hub/internal/integration/harnais_test.go` -- `dossierConfig` → `tests/config` ; démarrer le faux deCONZ en mémoire ; couverture de routes vérifiée par `operationsNonCouvertes`.
- `composants/hub/internal/api/openapi.yaml`, `docs/hub/openapi.yaml` -- contrat.
- `composants/hub/Dockerfile` -- copier aussi `tests/config` dans `/config-tests`.
- `deploy/pi/docker-compose.yml`, `deploy/pi/docker-compose.e2e.yml` -- pile Pi = hub seul ; Mosquitto, sim, faux deCONZ en e2e.
- `config/*.yaml`, `tests/config/*.yaml` -- inventaire réel (16 équipements, 6 pièces, UUID v7) ; équipements `sim_` + quelques `deconz` simulés.
- `tests/bruno/`, `tests/playwright/tests/` -- sous-dossiers `deconz/` pour ce qui est propre à deCONZ.
- `docs/hub/modele-donnees.md`, `docs/hub/api.md`, `docs/exploitation/deploiement.md` -- mise à jour.

## Tasks & Acceptance

**Execution:**
- [x] `composants/hub/internal/modele/` -- erreurs de pilotage et type `Inconnu` partagés -- AD-1.
- [x] `composants/hub/internal/config/config.go` (+ tests) -- registre de protocoles, adresse générique -- AD-10.
- [x] `composants/hub/internal/pilotage/multi.go` (+ tests) -- aiguilleur `Pilote` par protocole, `HorsInventaire` agrégé -- AD-1.
- [x] `composants/hub/internal/deconz/` (+ tests unitaires) -- client REST (masque la clé), WebSocket `github.com/coder/websocket` v1.8.17, état, accusé, reconnexion, rattachement par préfixe, conversions -- AD-2 à AD-6.
- [x] `composants/hub/internal/deconz/faux/` -- faux deCONZ REST + WebSocket, journal des requêtes, données fixes -- AD-9.
- [x] `composants/hub/internal/deconz/isolation_test.go` -- `go list -deps` : seul `cmd/` importe `deconz` -- AD-10.
- [x] `composants/hub/internal/api/` -- `mesure` dans `/pieces`, route hors inventaire, OpenAPI -- AD-1, E01-REQ-39, 51.
- [x] `composants/hub/cmd/` -- câblage hub et mode `deconz` du simulateur.
- [x] `config/`, `tests/config/`, `Dockerfile`, `deploy/pi/` -- AD-7, AD-8.
- [x] `composants/hub/internal/integration/` -- tests de la matrice sur le faux deCONZ, dont le contrôle E01-REQ-38 en fin de suite.
- [x] `tests/bruno/deconz/`, `tests/playwright/tests/deconz/` -- requêtes et parcours des routes ajoutées et d'une commande deCONZ.
- [x] `docs/` -- modèle, API, déploiement (étape humaine : clé deCONZ, relevé `lights.json` / `sensors.json`).

**Acceptance Criteria:**
- AD-10: The `deconz` package shall be imported only by `cmd/nestor-ia-hub` and `cmd/nestor-ia-sim`.
- OKR-3: WHEN 20 commands run on the Prise Veilleuse Bébé on the Pi, the hub shall report a p95 `delaiMs` of 160 ms or less (manual check after deployment).
- E01-REQ-35: WHEN an administrator turns on a real light from the hub API on the Pi, the light shall turn on (manual check).

## Implementation Notes

- Accusé deCONZ (AD-3) : l'état attendu est un ensemble (`marche: true` ; `marche: true` + `niveau: n` pour un niveau ; `marche: false`), confirmé par le premier événement `changed` qui porte l'une de ces capacités et rend l'état conforme. deCONZ n'émettant pas d'événement quand rien ne change, une commande vers un état déjà atteint est confirmée par la réponse au PUT (sinon 504 à chaque commande redondante). À vérifier sur le Pi avec le vrai deCONZ.
- Disponibilité deCONZ : `inconnue` avant la première connexion ; `injoignable` si le flux est coupé, si une ressource rattachée a `reachable: false` ou si aucune ressource ne porte l'adresse. Le hub démarre même si deCONZ est absent (reconnexion 1 s → 30 s) ; il refuse de démarrer sans `NESTOR_IA_DECONZ_CLE`.
- Hors inventaire : un élément par adresse (MAC + endpoint) ; ignorés : `ZHAPressure`, `Configuration tool`, `Daylight`, `CLIP*`, ressources sans `uniqueid`. `vuLe` = première vue depuis le démarrage.
- Mesure de pièce : celle du premier capteur climat déclaré de la pièce qui a publié une valeur.
- Faux deCONZ : REST et WebSocket sur le même port (annoncé en `websocketport`) ; canal `/controle` (réglages muet, refus et coupure du flux, délai, erreur PUT ; changement de ressource ; journal) hors du journal des requêtes, utilisé par les tests d'intégration en mémoire comme dans la pile e2e (`NESTOR_IA_DECONZ_URL`).
- Image `sim` : ne contient plus que `/config-tests` (le simulateur ne joue que la maison simulée) ; l'image `hub` contient `/config` et `/config-tests`. Revu le 21/12/2026 (revue de la PR 35, AD-7) : l'image publiée `hub` ne contient plus que `/config` ; la nouvelle cible `hub-tests` (jamais publiée) ajoute `/config-tests` pour la pile e2e. Les requêtes Bruno deCONZ prennent leurs équipements dans l'environnement (`local` ou `pi`).
- Inventaire réel : UUID v7 neufs ; noms repris des libellés Domoticz (« Temp+H Salon »…) ; Lumière Salon et Lumière Cuisine `murale`. La forme réelle des capteurs climat (une ressource par grandeur sur une même MAC + endpoint) reste à confirmer par le relevé `sensors.json` du Pi (étape humaine documentée).
- `outils/mesure_latence_hub.py` inchangé : sa valeur par défaut vise la lumière simulée, absente du Pi ; la doc passe `--equipement` (Prise Veilleuse Bébé).
- CI : `config verifier` aussi sur `tests/config` ; journaux du service `deconz` en cas d'échec e2e.

## Plan Change Log

## Review Triage Log

Passe 1 (quick) : 7 réelles (medium 3, low 4), 1 rejetée (hors code).

| Constat | Verdict | Route | Preuve / action |
|---|---|---|---|
| Tests d'intégration importent `deconz` ; `TestIsolation` sans `-test` ne le voit pas ; liste de retrait du README incomplète (AD-10) | medium | patch | vérifié dans `harnais_test.go`, `api_test.go` ; câblage deCONZ regroupé dans un seul fichier de test, contrôle `-test`, README complété |
| Tests deCONZ sans citation dzVents (`getLevelFromState`, `Devices_TempHumidity.lua`) | low | patch | règle `composants/hub/README.md` ; citations ajoutées |
| `misAJour` peut reculer pour un capteur à plusieurs ressources | low | patch | `appliquer` écrase ; garder la plus récente |
| Commande en vol à la coupure du flux : 504 au lieu de 503 | medium | patch | `deconnecter` ne libère pas `attentes` ; libération en `ErrInjoignable` |
| Raccourci « déjà atteint » sur un état périmé | medium | patch | contrôle refait sous verrou après le PUT |
| URL WebSocket IPv6 et port 0 | low | patch | `net.JoinHostPort`, erreur si port absent |
| `exec.Command("go")` (Sonar S4036) | low | patch | binaire pris dans `runtime.GOROOT()` |
| Vérifications manuelles sur le Pi non faites | false | rejet | prévues après déploiement, hors diff |

## Design Notes

Registre de protocoles (config ne connaît pas `uniqueid`) :

```go
config.EnregistrerProtocole(config.Protocole{Nom: "deconz", CleAdresse: "uniqueid", Valider: deconz.ValiderAdresse})
```

`adresse` se lit en `map[string]string` à une seule clé, celle du protocole. `zigbee2mqtt` s'enregistre de la même façon depuis `cmd/` pour garder un seul chemin. L'accusé suit le modèle de `z2m` (liste d'attentes, `remplace`, minuterie unique de 2 s) ; la règle de mémoire de `VersZ2M` est reprise telle quelle (`on` + `bri` mémorisé). Pas de factorisation commune `z2m`/`deconz` : l'isolation demandée prime sur la duplication de ~40 lignes.

## Verification

**Commands:**
- `cd composants/hub && go vet ./... && go test ./...` -- expected: tout vert, dont isolation et couverture des routes.
- `cd composants/hub && go run ./cmd/nestor-ia-hub config verifier --config ../../config` et `--config ../../tests/config` -- expected: configuration valide.
- Pile e2e (`docs/exploitation/deploiement.md#tests-de-bout-en-bout`) -- expected: Bruno et Playwright verts.

**Manual checks (if no CLI):**
- Sur le Pi : allumer une vraie lumière, l'éteindre depuis Domoticz (état suivi sous 2 s), mesure p95 sur la Prise Veilleuse Bébé.

## Vérification après déploiement (2026-12-21)

- Hub déployé sur le Pi (`0.1.0-20261221-d854e166`), connecté au flux deCONZ, 16 équipements ; vrais équipements pilotés (VinZ & Caro).
- OKR-3 sur la Prise Veilleuse Bébé, 100 commandes, 0 échec : client p95 18,2 ms (médiane 16,7, max 202,1) ; hub p95 7,8 ms (médiane 7,2, max 9,1). Cible ≤ 160 ms déclarée tenue par VinZ & Caro.
- Limite de la mesure : `delaiMs` s'arrête à la confirmation de deCONZ, qui précède très probablement le basculement physique de la prise. La comparaison avec Domoticz reste valable (sa mesure s'arrêtait à l'état rapporté par le logiciel).
- E01-REQ-36 : un changement fait dans Domoticz est vu par le hub en moins de 2 s (confirmé par VinZ & Caro). Story passée à `done`.

## Vérification de conception

- Graphify (`2027-01-02`, `a81de2f`) : mise à jour sans changement de topologie. La version du CLI ne propose pas `callers`/`importers` ; la requête et les imports Go montrent les points de câblage hors du sous-lot : commandes du hub et du simulateur. `pilotage.Multi` conserve l'interface de passerelle ; l'API lit la mesure via `Pilote.Etat`.
- Archify (`a81de2f`) : 0 erreur, 0 arête non déclarée, 8 modules non cartographiés, dont `cmd/nestor-ia-hub` et `internal/deconz/faux`. Le faux est prévu par AD-9 et AD-10 ; la base `e8836062` contient le hub, mais ni l'outil ni le diagramme de référence. Le delta n'est donc pas mesurable ; aucun diagramme n'a été modifié.
- Modèle : pas de changement de schéma ni de configuration dans ce sous-lot. Le rattachement MAC + endpoint, les conversions climat et l'exclusion de la pression restent conformes ; la péremption d'une grandeur après retrait d'une ressource soulève une décision, pas une modification de l'ERD.

Sous-lot API, inventaire et livraison (`2027-01-02`, `a81de2f`) :

- Graphify : aucun changement de topologie à la mise à jour ; le câblage reste dans `cmd`, l'API appelle l'aiguilleur et l'application consomme la projection de mesure.
- Archify : même arborescence de code et même référence qu'au premier sous-lot (0 erreur, 0 arête non déclarée, 8 modules non cartographiés) ; pas de diagramme sur la base pour comparer le delta.
- ERD : les UUID d'équipement, la référence UUID de pièce, le protocole et l'adresse objet correspondent à l'inventaire YAML. `mesure` et `hors-inventaire` sont des projections de l'API ; aucun écart de modèle constaté.

## Code Review

### 2027-01-02 — Adaptateur deCONZ, faux et aiguilleur

Revue complète du sous-lot #35 (`e8836062..4641846`, 12 fichiers, +2 499 lignes, hors relevés bruts), constats vérifiés sur `a81de2f` : **3 décisions rendues (2 REPLAN à préparer, 1 comportement conservé), 3 correctifs, 1 limite de protocole reportée, 19 constats non retenus sur la cible**. Le câblage, l'inventaire de production, les contrats et la livraison restent au sous-lot suivant.

- [x] [Review][Decision] Mesure d'un cluster retiré conservée avec une mesure récente (`composants/hub/internal/deconz/deconz.go:381`, `composants/hub/internal/api/api.go:426`) — choix retenu : ne plus publier la grandeur dont la source a disparu de l'inventaire relu, sans effacer les valeurs lors d'une simple coupure ni toucher au niveau mémorisé. REPLAN avec Sofia et validation de conception avant mise en œuvre.
- [x] [Review][Decision] Reprises identiques à 504 après la perte d'un événement (`composants/hub/internal/deconz/deconz.go:532`, `:869`) — choix retenu : garder le comportement prudent actuel. Sans nouvelle preuve, le même `PUT` peut ne produire aucun événement et rendre à nouveau `504 sans_accuse` ; aucune relecture automatique ajoutée.
- [x] [Review][Decision] Disponibilité perdue pendant une commande (`composants/hub/internal/deconz/deconz.go:512`, `:754`) — choix retenu : terminer la commande par `503 injoignable` lorsque deCONZ signale `reachable: false`, sans attendre le délai de `504`. REPLAN avec Sofia et validation de conception avant mise en œuvre.

- [ ] [Review][Patch] Préserver l'encodage de zone IPv6 dans les URL REST et WebSocket ; vérifier une URL IPv6 avec zone [`composants/hub/internal/deconz/deconz.go:121`, `:242`].
- [ ] [Review][Patch] Valider complètement `on` et `bri` avant toute mutation du faux ; une valeur de type inattendu peut faire paniquer la comparaison alors que le verrou est tenu [`composants/hub/internal/deconz/faux/faux.go:299`].
- [ ] [Review][Patch] Isoler les émissions différées du faux par session et réinitialisation ; une ancienne émission peut atteindre de nouveaux abonnés ou polluer l'état réinitialisé [`composants/hub/internal/deconz/faux/faux.go:96`, `:348`].

- [x] [Review][Defer] Un événement concordant n'identifie pas le client qui a causé l'état [`composants/hub/internal/deconz/deconz.go:506`] — deferred: limite documentée par AD-13, distincte d'un accusé fondé sur un état antérieur à l'envoi ; aucune modification de contrat dans cette revue.

**Non retenus sur la cible :** les PUT sont sérialisés côté hub par équipement ; le remplacement et la coupure du flux invalident la commande même pendant le PUT ; une relecture ne confirme plus la commande en cours ; le client refuse les redirections et les réponses REST 200 sans succès valide. Le test asynchrone est borné et rend les erreurs à la goroutine de test ; le relevé vérifie l'effet d'un événement d'activité sans état. Les cinq lacunes de preuve historiques sont désormais couvertes : refus REST 200, port WebSocket distinct, mesure relue après reconnexion, ajout et retrait hors inventaire, délai incluant l'accusé et égal au journal. La recette Pi ci-dessus établit le p95 **logiciel**, pas le délai physique ; elle n'a pas été rejouée.

**Vérification :** intégration deCONZ ciblée verte avec les faux locaux. Windows a refusé l'exécution des binaires de test `deconz` et `pilotage` ; le [run Hub de `a81de2f`](https://github.com/vzwingma/NestorIA/actions/runs/53273939553) confirme les suites Go et le contrat OpenAPI. Aucun appel ni changement sur le Pi.

Les trois correctifs restent ouverts dans ce plan : aucun n'est appliqué pendant la revue.

### 2027-01-02 — API, inventaire et livraison deCONZ

Revue complète des changements complémentaires de #35, #36 et #43 (52 fichiers distincts, +1 355 / −253 lignes) : **0 décision, 8 correctifs, 3 reports, 15 constats non retenus** sur `a81de2f`.

- [ ] [Review][Patch] Annoncer le port réellement alloué quand le faux deCONZ écoute sur `:0`, et le vérifier dans sa réponse `/config` [`composants/hub/cmd/nestor-ia-sim/main.go:134`].
- [ ] [Review][Patch] Attendre la fin de l'arrêt HTTP du faux dans le délai déjà prévu ; aujourd'hui le processus peut sortir juste après la fermeture du listener [`composants/hub/cmd/nestor-ia-sim/main.go:143`].
- [ ] [Review][Patch] Sortir avec succès pour `--help` et `deconz --help` ; `flag.ErrHelp` passe actuellement par le traitement générique des erreurs [`composants/hub/cmd/nestor-ia-sim/main.go:77`].
- [ ] [Review][Patch] Vérifier sur une référence d'inventaire validée les associations critiques adresse–libellé–pièce et les marquages muraux, plutôt que les seuls effectifs [`composants/hub/internal/deconz/isolation_test.go:81`].
- [ ] [Review][Patch] Vérifier que la mesure d'une pièce vient du second capteur si le premier est silencieux, sans mélange des grandeurs [`composants/hub/internal/api/api.go:426`].
- [ ] [Review][Patch] Vérifier hors ligne que les variables Bruno `pi` désignent les cibles de production attendues ; la CI n'utilise que `local` [`tests/bruno/environments/pi.bru:7`, `composants/hub/internal/integration/contrat_test.go:55`].
- [ ] [Review][Patch] Prouver sur le faux qu'une ressource publiée hors inventaire ne peut être commandée et qu'aucun PUT deCONZ n'est émis ; le parcours actuel n'exerce que la liste [`tests/playwright/tests/piloter-equipement-simule.spec.ts:96`].
- [ ] [Review][Patch] Vérifier l'identité et la forme de la mesure de pièce dans Bruno, qui ne vérifie que le statut 200 [`tests/bruno/equipements/lister-pieces.bru:17`].

- [x] [Review][Defer] Essayer une topologie deCONZ sans MQTT avec l'image de production exacte [`.github/workflows/hub.yml:297`] — `TestDemarrageDeconzSansMQTT` couvre déjà le processus Go ; compléter l'essai ARM64 consigné dans le plan de S1, sans créer un second contrôle parallèle.
- [x] [Review][Defer] Éprouver le défaut Pi et le `delaiMs` de l'outil de latence [`outils/mesure_latence_hub.py:52`] — regrouper avec l'action S1 concernant la validation des états confirmés, dans le même essai sur un double local.
- [x] [Review][Defer] `TestBrunoParRoute` rejette à tort la requête 405 en CRLF sous Windows [`composants/hub/internal/integration/contrat_test.go:51`] — filtre introduit par `45bd9309`, à traiter dans la revue de S6.

**Non retenus sur la cible :** les dépendances et l'enregistrement du harnais sont dans le premier sous-lot. AD-1 exige un équipement déclaré pour activer la passerelle. Les tests attendent maintenant les deux mesures MQTT, vérifient les UUID sans doublons et exigent deux commandes distinctes au journal, avec identité et origine. Les rôles de commande suivent le contrat partagé, sans restriction deCONZ propre. La coupure en vol et les événements d'activité sont couverts ; l'image de production n'embarque que `config/`. Le défaut de l'outil vise volontairement la prise du Pi, pas la simulation. La recette Pi historique reste la preuve du délai logiciel et du suivi d'un changement Domoticz, sans mesure de l'action physique.

**Vérification :** configuration et tests ciblés d'API sur faux locaux ; deux contrôles de fichiers ont échoué dans l'arborescence Windows : `TestBrunoParRoute` avec les fins de ligne CRLF, et `TestContratUnique` qui parcourt aussi les copies ignorées de `.local-checks/`. La [CI de `a81de2f`](https://github.com/vzwingma/NestorIA/actions/runs/53273939553) a validé le contrat, Bruno et Playwright. Aucun appel au Pi.

Les huit correctifs de ce sous-lot restent ouverts dans ce plan : aucun n'est appliqué pendant la revue.
