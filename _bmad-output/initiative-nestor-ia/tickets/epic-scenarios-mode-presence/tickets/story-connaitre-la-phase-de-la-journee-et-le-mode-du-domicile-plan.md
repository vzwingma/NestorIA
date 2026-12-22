---
title: 'Connaître la phase de la journée et le mode du domicile'
type: feature
ticket: '1'
created: '2026-12-22'
status: done
baseline_revision: '39b8ab15f9671d46653459e81fc48c432697e201'
route: full
route_source: auto
risk: medium
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/tickets/story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E03-REQ-01 à 18, 47, 48, 49 ; INV-1, INV-3, INV-6, INV-11 ; OKR-1

**Problem:** le hub ne connaît ni la phase de la journée, ni le mode, ni le réglage Été, que les scénarios suivants liront.

**Approach:** construire la conception validée par VinZ & Caro le 22/12/2026 (arch-epic E03, AD-1 à AD-8). Elle fait foi pour les routes, les réponses, `config/phases.yaml`, les horaires, `etats.json` et `NESTOR_IA_POSITION`. Lancement approuvé par l'utilisateur (« Oui lance la 3.1 »).

## Boundaries & Constraints

**Always:** INV-1 (aucun appel réseau), INV-3, INV-6 (chaque demande de mode ou d'Été est journalisée, refus compris), INV-11. Toute route ajoutée : OpenAPI, requête Bruno, test d'intégration, parcours Playwright. Un test qui reproduit un script dzVents le cite (`Scene_*.lua`, `Device_Mode_Domicile.lua`, `JoursFeries_API.lua`). La position n'est jamais écrite dans l'API ni les logs. Français.

**Never:** commander un équipement (le paquet `phases` n'importe ni `pilotage`, ni `z2m`, ni `deconz`) ; moteur de scénarios, rejeu, chauffage, volets, lumières (stories 3.2 et 3.4) ; nouvelle dépendance Go ; changer la présence, ses règles ou ses alertes.

</frozen-after-approval>

## Code Map

- `composants/hub/internal/phases/` (nouveau) : jours fériés, coucher du soleil (NOAA), calcul de phase, moteur (phase, mode, été). Importe `modele` et `etats` seulement ; heure et synchronisation injectées (`horloge.Synchronisee`).
- `internal/modele/` : ajouter `statut.go` (type `Statut` commun, AD-8) et le type du calendrier. La PR 66 (story 1.4, ouverte) crée le même `statut.go` : reprendre exactement `git show origin/claude/project-thread-nba147:composants/hub/internal/modele/statut.go` sans `Equipements`, `ComptageEquipements` ni rien d'autre de 1.4, avec `Telephones *Telephones` facultatif, `Mesure`, et ajouter `Prochaine *Prochaine` (`valeur`, `prevueLe`). `presence` garde des alias (`type Statut = modele.Statut`).
- `internal/config/config.go` : `Charger` lit un 5e fichier `phases.yaml` après `mesures.yaml` via `lire` (YAML strict, fichier et ligne), dans l'empreinte. Modèle : `config/mesures.go`.
- `internal/etats/etats.go` : `Contenu` gagne `Phase`, `Mode`, `Ete` (`Valeur`). `Modifier` réécrit le fichier : n'écrire que sur changement.
- `internal/api/api.go`, `surveillance.go` : `listerStatuts` réunit présence, mode, été, phase. Routes `PUT /api/v1/statuts/mode`, `PUT /api/v1/statuts/ete`, `GET /api/v1/configuration/jours-feries`. Réutiliser `lireDemande`/`corpsMax` (ici corps `{"valeur": "..."}`), `refus`, `journal.Pret` (AD-14), `journaliser`. Rôle : `rev.Role != jeton.RoleAdmin` → 403 `role_insuffisant`.
- `internal/api/openapi.yaml` : routes, schémas, `telephones` non obligatoire, `cle` étendue, motif `role_insuffisant`, `phases.yaml` dans l'énumération des fichiers.
- `cmd/nestor-ia-hub/main.go` + `surveillance.go` : `NESTOR_IA_POSITION` (lue avant tout démarrage), moteur lancé dans le `WaitGroup` existant ; `config verifier` couvre phases.yaml. Embarquer `time/tzdata`.
- `config/phases.yaml`, `tests/config/phases.yaml` : contenu de l'arch-epic. `deploy/pi/docker-compose.yml` : `NESTOR_IA_POSITION: ${NESTOR_IA_POSITION:-}` commentée.
- `internal/integration/` (harnais, `surveillance_test.go`, `api_test.go`, `contrat_test.go`), `tests/bruno/`, `tests/playwright/tests/` (`piloter-equipement-simule.spec.ts:53` liste les fichiers de config ; `suivre-la-maison.spec.ts` les statuts).
- Docs : `docs/hub/api.md`, `docs/hub/modele-donnees.md`, `composants/hub/README.md`, `deploy/pi/README.md` si elle liste les variables.
- Diagrammes : `docs/.archify/architecture-hub/candidate.json` (module `phases` ; liens `api`→`phases`, `phases`→`etats`, `phases`→`modele` ; `meta.repository.revision`) et `docs/.archify/erd-modele/candidate.json` (`statut.prochaine`, entité `phase`), comme prévu et validé dans l'arch-epic.

## Tasks & Acceptance

**Execution:**
- [x] `internal/modele` -- `Statut` commun et types du calendrier.
- [x] `internal/phases` -- fériés (Pâques), soleil, calcul, moteur, avec tests sur table et sur année entière ; test d'architecture des imports.
- [x] `internal/config` + `config/phases.yaml` + `tests/config/phases.yaml` -- chargement et refus, tests négatifs.
- [x] `internal/etats`, `internal/presence` -- nouveaux champs, alias de type.
- [x] `internal/api` + `openapi.yaml` -- trois routes et statuts.
- [x] `cmd/nestor-ia-hub`, `deploy/pi` -- position, moteur.
- [x] intégration, Bruno, Playwright.
- [x] docs, diagrammes, `graphify update .` (`GRAPHIFY_OUT=docs/graphify`).

**Acceptance Criteria:**
- E03-REQ-01, 02 : WHEN l'horaire d'une phase est atteint, the système shall publier cette phase sous 10 s.
- E03-REQ-03, 04, 47 : WHILE le jour est samedi, dimanche ou férié, the système shall appliquer `repos` ; les 11 fériés calculés sont publiés par année (2000 à 2099, sinon 422 `valeur_invalide`).
- E03-REQ-05 : the Soirée shall commencer au coucher plus un décalage allant de `hiver` (jour le plus court) à `ete` (jour le plus long) selon la durée du jour, au plus tard 15 min avant la Nuit.
- E03-REQ-06, 07 : WHEN le mode ou l'Été change, the système shall avancer au besoin, jamais reculer dans le cycle (Petit matin → Petit matin).
- E03-REQ-08 : the statut `phase` shall annoncer la suivante et son heure.
- E03-REQ-09, 18 : WHEN le hub redémarre, the système shall retrouver mode, Été et phase sans commander d'équipement.
- E03-REQ-10 : WHILE l'horloge n'a jamais été synchronisée depuis le démarrage, the phase shall valoir `inconnue`, sans `prochaine`.
- E03-REQ-11 : the horaires shall s'appliquer en heure locale les jours de changement d'heure, une seule fois chacun.
- E03-REQ-12 : IF `phases.yaml` ou `NESTOR_IA_POSITION` est invalide, THEN the hub shall refuser de démarrer en nommant fichier, ligne ou variable.
- E03-REQ-13 à 17, 48, 49 : réponses 200, 400, 401, 403, 413, 422, 503 et journal selon l'arch-epic ; redemander la valeur en cours répond 200 sans changer `depuis`.

## Implementation Notes

- `config/phases.yaml` : `vacances` et `ete` sont obligatoires sur la Journée (l'arch-epic ne le précisait pas).
- `depuis` est absent pour un mode ou un Été jamais choisi (premier démarrage, horloge peut-être fausse).
- La phase conservée ne vaut que si `depuis` tombe entre le Petit matin du cycle et le suivant : la borne haute couvre une horloge recalée en arrière.
- La lecture de `GET /statuts` recalcule aussi la phase, pour que `valeur` et `prochaine` restent cohérentes.
- Références de coucher du soleil : PyEphem 4.2.1 (`internal/phases/testdata/`), pire écart 33 s.
- Reste à faire : revue, `meta.repository.revision` du diagramme après commit, publication Pages (`outils/publier-pages.ps1`), push du wiki, variable `NESTOR_IA_POSITION` dans Portainer, recette sur le Pi.
- Fusion avec la PR 66 (story 1.4) : conflits attendus sur `modele/statut.go`, `config.go`, `openapi.yaml`, les tests qui comptent les fichiers de configuration.

## Vérification de conception

- Archify `code-analysis check` : 0 erreur ; 7 arêtes non déclarées et 4 modules non cartographiés, identiques avant (39b8ab1) et après. Aucun écart de conception nouveau.
- Graphify : appelants des symboles modifiés conformes (`Routes`, `Charger`, `main`) ; modèle de données aligné sur `erd-modele`.
- Diagrammes mis à jour comme prévu par l'arch-epic (module `phases`, `statut.prochaine`, entité `phase`) ; `graphify update .` lancé.

## Plan Change Log

- 2026-12-22 : recette sur le Pi (`GET /api/v1/statuts`) : phase `soiree` depuis 16 h 57, `nuit` prévue à 23 h, mode `normal`, Été `inactif`. Story passée à `done`.

- 2026-12-22 (demande de VinZ & Caro) : `NESTOR_IA_POSITION` renommée `NESTOR_IA_POS_LONG_LAT`, valeur `longitude,latitude` (auparavant `latitude,longitude`).

## Review Triage Log

Revue rapide (2026-12-22), 5 constats :

- `vacances`/`ete` non bornés (Journée sautée si après la Nuit) : corrigé (refus à partir de 22:00) avec cas de test.
- Phase non relue après redémarrage (E03-REQ-09) : test complété.
- `NESTOR_IA_JETON_ENFANT` non documenté dans `playwright.config.ts` : corrigé.
- `meta.repository.revision` du diagramme : mise à jour après le commit du code.
- Ligne de journal d'un refus 403 sans `valeur` : écarté, le rôle est vérifié avant de lire le corps ; E03-REQ-17 reste satisfaite.

## Design Notes

- Phase conservée = `etats.Valeur` : elle vaut pour le cycle en cours si `depuis` n'est pas antérieur à son Petit matin ; pas de champ de plus.
- Décalage : `hiver + (ete − hiver) × (L − Lmin)/(Lmax − Lmin)`, L = durée du jour à la position, Lmin et Lmax aux solstices de l'année, borné.
- Journée : l'horaire le plus tardif entre `ouvre`/`repos`, `vacances` et `ete` applicables.
- Position absente : `46.6,2.4` avec avertissement ; hors métropole (lat 41 à 51.5, lon −5.5 à 9.8) ou illisible : refus ; arrondie à 0,1°.

## Verification

**Commands** (depuis `composants/hub`) :
- `gofmt -l .` -- aucune sortie
- `go vet ./...` -- sans erreur
- `go test -race ./...` -- tout passe
- `go run ./cmd/nestor-ia-hub config verifier --config ../../config` -- configuration valide

**Manual checks:**
- La pile Docker sans internet (Bruno, Playwright) tourne dans la CI de la PR.
