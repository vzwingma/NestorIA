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

- Graphify : graphe régénéré dans une copie de revue de `dff4b6f` (925 nœuds, 2 346 arêtes). La relecture est appelée au démarrage de la session et sur les événements d'inventaire, deux chemins dans le diff.
- Archify : comparaison de `e8836062` à `dff4b6f` non concluante ; Windows a refusé l'exécutable Go de l'analyse sur les deux révisions, même avec les caches hors du profil. Aucun chiffre d'écart nouveau ne peut en être déduit.
- ERD : pas d'écart relevé dans les entités `piece` et `equipement` ; l'adresse reste un objet dépendant du protocole. Aucun diagramme versionné modifié ni publié.

## Code Review

### 2026-12-21 — Source, puis tests

Base `e8836062`, source et tests `dff4b6f`. **1 décision, 26 corrections proposées, 1 report, 6 constats écartés.** Statut `done` inchangé.

#### Décision

- [ ] [Review][Decision] Ressource climat disparue — la relecture retire son association mais peut servir son ancienne valeur avec l'horodatage d'une autre mesure [composants/hub/internal/deconz/deconz.go:259]. Options : retirer la valeur dont la ressource a disparu, ou conserver la dernière valeur en l'identifiant comme telle. Recommandé : retirer la valeur ; le contrat actuel n'a ni horodatage ni indicateur de fraîcheur par valeur.

#### Corrections — source

- [ ] [Review][Patch] Ordonner les `PUT` par équipement : une commande déjà remplacée peut atteindre la passerelle après la nouvelle et en annuler l'effet [composants/hub/internal/deconz/deconz.go:477].
- [ ] [Review][Patch] Tenir compte d'une coupure ou d'un remplacement pendant le `PUT` : la branche « déjà atteint » peut retourner 200 après la coupure, et un `PUT` bloqué peut retourner 504 au lieu de 503 [composants/hub/internal/deconz/deconz.go:489].
- [ ] [Review][Patch] Séparer la mise à jour par REST de l'accusé WebSocket : une relecture d'inventaire peut terminer une commande sans l'événement requis par AD-3 [composants/hub/internal/deconz/deconz.go:301].
- [ ] [Review][Patch] Désactiver les redirections du client REST authentifié pour empêcher la transmission de la clé hors de la passerelle [composants/hub/internal/deconz/deconz.go:93].
- [ ] [Review][Patch] Valider l'enveloppe de succès deCONZ ; un HTTP 200 sans accusé valide ne doit pas confirmer une commande sans changement. Tester aussi un refus métier dans un HTTP 200 [composants/hub/internal/deconz/client.go:81].
- [ ] [Review][Patch] Ne pas écraser une mesure issue d'un instantané récent par un événement antérieur encore en attente de lecture [composants/hub/internal/deconz/deconz.go:368].
- [ ] [Review][Patch] Attendre le niveau demandé lors du rallumage d'une lumière variable, pas seulement `marche: true` [composants/hub/internal/deconz/conversion.go:141].
- [ ] [Review][Patch] Recharger l'inventaire sans bloquer les accusés et le ping sur la seule boucle de lecture du flux [composants/hub/internal/deconz/deconz.go:352].
- [ ] [Review][Patch] Traiter l'activité `attr.lastseen` du relevé deCONZ et vérifier son effet sur `misAJour` [composants/hub/internal/deconz/deconz.go:331].

#### Corrections — tests

- [ ] [Review][Patch] Remonter les erreurs du worker de test et borner l'attente : `t.Fatal` peut quitter la goroutine avant l'envoi sur `premiere` [composants/hub/internal/integration/deconz_test.go:269].
- [ ] [Review][Patch] Sélectionner le salon selon l'environnement Bruno et vérifier des équipements attendus, pas seulement HTTP 200 [tests/bruno/equipements/lister-equipements.bru:21].
- [ ] [Review][Patch] Exercer le démarrage du vrai binaire avec deCONZ seul, sans broker MQTT, comme sur le Pi [deploy/pi/docker-compose.e2e.yml:16].
- [ ] [Review][Patch] Exercer la connexion à un port WebSocket distinct du port REST [composants/hub/internal/deconz/deconz_test.go:366].
- [ ] [Review][Patch] Vérifier qu'une nouvelle valeur de capteur, pas seulement sa disponibilité, est relue après reconnexion [composants/hub/internal/integration/deconz_test.go:238].
- [ ] [Review][Patch] Vérifier une découverte hors inventaire pendant la session, sans redémarrage [composants/hub/internal/integration/deconz_test.go:295].
- [ ] [Review][Patch] Couvrir la non-régression du temps de réponse dans le trajet deCONZ simulé, séparément de la mesure matérielle du Pi [tests/playwright/tests/piloter-equipement-simule.spec.ts:69].
- [ ] [Review][Patch] Synchroniser les tests de remplacement et de coupure sur un `PUT` reçu mais pas encore confirmé, au lieu de temporisations fixes [composants/hub/internal/deconz/deconz_test.go:196].
- [ ] [Review][Patch] Vérifier l'horodatage exact du capteur et non sa seule année [composants/hub/internal/deconz/deconz_test.go:216].
- [ ] [Review][Patch] Attendre l'inscription du faux flux pour éviter de perdre le premier événement après la poignée de main [composants/hub/internal/deconz/faux/faux.go:305].
- [ ] [Review][Patch] Dissocier le test de rejeu du libellé du capteur en production [composants/hub/internal/deconz/releve_test.go:100].
- [ ] [Review][Patch] Attendre les mesures MQTT, pas seulement la disponibilité, avant de vérifier la projection de la pièce [composants/hub/internal/integration/api_test.go:32].
- [ ] [Review][Patch] Vérifier l'ensemble exact des UUID renvoyés, sans doublon, dans le test d'inventaire [composants/hub/internal/integration/api_test.go:66].
- [ ] [Review][Patch] Vérifier les deux nouvelles entrées de journal, avec leurs valeurs respectives, dans le parcours deCONZ [tests/playwright/tests/deconz/piloter-equipement-deconz.spec.ts:28].
- [ ] [Review][Patch] Couvrir un changement survenant entre l'instantané et la reprise de la lecture du flux [composants/hub/internal/deconz/deconz_test.go:162].
- [ ] [Review][Patch] Vérifier le refus `remplacee`, avec l'identité et l'origine, dans le journal [composants/hub/internal/integration/deconz_test.go:264].
- [ ] [Review][Patch] Vérifier que `delaiMs` inclut l'attente d'un événement volontairement retardé [composants/hub/internal/integration/deconz_test.go:163].

#### Report et constats écartés

- [x] [Review][Defer] Échec de persistance du journal après une commande [composants/hub/internal/api/api.go:127] — défaut préexistant déjà recensé dans le travail reporté de la story 1.1.
- Écarté : ajouter ici une restriction au rôle administrateur ; le contrat partagé n'a pas changé et la story ne déclare pas une exclusivité de rôle.
- Écarté : supprimer l'exception « déjà atteint » ; elle est explicitement prévue par le plan, sous réserve d'un `PUT` valide.
- Écarté : commander par UUID un élément hors inventaire dans ce parcours ; ces éléments ne reçoivent pas d'UUID commandable et la garde commune refuse déjà les UUID absents.
- Écarté : assouplir la comparaison du JSON brut du faux ; le sérialiseur utilisé ordonne les clés et le scénario exerce déjà les valeurs attendues.
- Écarté : exiger que la requête Bruno du capteur teste aussi la pièce ; les deux routes ont leurs requêtes et la mesure de pièce est exercée en intégration et Playwright.
- Écarté : rejeter la mesure du Pi faute de timestamp de commutation physique ; l'objectif mesuré est l'accusé logiciel et la limite physique est notée.
