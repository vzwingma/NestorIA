---
title: 'Éclairer la maison selon la phase et la présence'
type: feature
ticket: '2'
created: '2026-12-23'
status: done
baseline_revision: '1ae9e2650b652afec8a5fcbed934976cd7895cc1'
route: full
route_source: auto
risk: high
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/epic-scenarios-mode-presence.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md
  - docs/architecture/adr/0011-scenarios-declares-dans-la-configuration.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E03-REQ-19 à 30, E03-REQ-50 à 57, INV-1, INV-3, INV-6, INV-11, OKR-1, OKR-2

**Problem:** l'éclairage automatique est encore écrit en dzVents dans Domoticz ; le hub connaît la phase et la présence mais n'allume ni n'éteint rien.

**Approach:** six scénarios dans `config/scenarios.yaml`, un paquet `scenarios` qui les lance et passe par `commandes`, deux routes, le journal. La conception est la section « Story 2 » de l'arch-epic (AD-9 à AD-18), validée par la fusion de la PR 86 : elle fait foi pour le YAML, l'API, le journal et les situations.

## Boundaries & Constraints

**Always:** INV-1 (aucun appel internet), INV-3 (toute route exige un jeton ; le PUT exige le rôle admin), INV-6 (chaque déclenchement planifié d'un scénario actif et chaque commande journalisés), INV-11 (déterministe). `scenarios` n'importe ni `phases`, ni `presence`, ni un adaptateur. `phases` calcule tous les instants.

**Never:** volets, chauffage, scènes (story 4) ; toute cible autre qu'une lumière ou un groupe de lumières ; rattraper une heure passée pendant un arrêt ; modifier le calcul de la phase, le mode, l'Été, la présence ou les routes de commande existantes ; synoptique web (E06).

</frozen-after-approval>

## Code Map

- `composants/hub/internal/config/config.go` -- `Charger`, `lire` (YAML strict, lignes), `verifierIdentite`, `Erreur` ; `phases.go` : `lireHeure` (refuse 02 h). Charger les scénarios après les groupes et les phases ; le fichier entre dans l'empreinte.
- `composants/hub/internal/phases/{moteur,calcul,soleil}.go` -- `Moteur`, `cycleDe`, `coucher`, `partDeLEte` ; le lever manque.
- `composants/hub/internal/commandes/commandes.go` -- `Controler`, `Executer`, `ExecuterGroupe` (copie l'entrée sur chaque ligne de membre).
- `composants/hub/internal/etats/etats.go` -- `Contenu`, `Depot` ; y ajouter la table `scenarios`.
- `composants/hub/internal/journal/journal.go` -- `Entree`, `NatureRegle`, `Dernieres`.
- `composants/hub/internal/api/{api,phases}.go` -- `Routes`, `choisir` (modèle du PUT), `lireJournal` ; `openapi.yaml` (liste des fichiers de configuration à étendre).
- `composants/hub/cmd/nestor-ia-hub/{main,surveillance}.go` -- `servir`, `demarrerSurveillance` ; arrêt avant la fermeture des passerelles.
- `composants/hub/internal/presence` -- `Statuts` (clé `presence`), valeur conservée au démarrage.
- `composants/hub/internal/integration/harnais_test.go`, `tests/config/`, `tests/bruno/`, `tests/playwright/tests/` -- preuves par route.

## Design Notes

- Heures manquées sans écriture périodique : la table garde, par scénario, `vuDepuis` (première apparition ou réactivation) et la dernière exécution. Au démarrage, puis heure sûre : chaque échéance postérieure au plus récent des deux, sur les dernières 24 h, donne une ligne `manque`.
- Échéance d'une phase : celle du cycle ; pour la phase en cours, son `depuis` publié. Soirée et Nuit ne dépendent ni du mode ni de l'Été.
- Lumière murale seule visée et injoignable : comme dans un groupe, pas un échec.

## Tasks & Acceptance

**Execution:**
- [x] `composants/hub/internal/modele/scenario.go`, `internal/config/scenarios.go` (+ tests), `config/scenarios.yaml`, `tests/config/scenarios.yaml` -- types, lecture, refus au démarrage -- E03-REQ-19, 55
- [x] `composants/hub/internal/phases/echeances.go`, `soleil.go` (+ tests) -- échéances phase, heure, lever ; condition `avant` ; phases du cycle -- E03-REQ-21, 27, 57
- [x] `composants/hub/internal/scenarios/` (+ tests citant `Devices_Lampes.lua`, `Scene_3_Soiree.lua`, `Scene_4_Nuit.lua`), `internal/etats`, `internal/journal` -- moteur -- E03-REQ-20 à 30, 52, 54, 56
- [x] `composants/hub/internal/api/scenarios.go`, `api.go`, `openapi.yaml`, `cmd/nestor-ia-hub/` -- GET, PUT, `?type=` du journal, câblage -- E03-REQ-50, 51, 53, 57
- [x] `composants/hub/internal/integration/scenarios_test.go`, `tests/bruno/scenarios/`, `tests/playwright/tests/eclairer-selon-les-scenarios.spec.ts` -- preuves
- [x] `docs/hub/`, `composants/hub/README.md`, ADR-0011 (Accepté) et index, `docs/.archify/{architecture-hub,erd-modele}`, `docs/graphify/` -- documentation

**Acceptance Criteria:**
- Les cas du tableau Verification de la fiche passent, E03-REQ-19 à 30 et 50 à 57.
- `config verifier` accepte `config/` ; `go test -race ./...` passe.

## Implementation Notes

- 2026-12-23 : plan non soumis à une approbation séparée ; VinZ & Caro ont demandé « construit ici » sur la conception validée, sans choix nouveau.
- 2026-12-23 : implémenté directement (sans sous-agent). Tests du hub (`go test -race ./...`), `config verifier` sur les deux configurations : OK. La pile Docker sans internet n'a pas pu être construite ici (le `go mod download` de l'image échoue derrière le proxy) : elle passe par la CI.
- `tests/config` gagne une lumière simulée, « Lampe de lecture », que seuls les scénarios visent.

## Vérification de conception

- Archify `architecture-hub` : module `scenarios` et ses liens déclarés ; aucun écart nouveau. Restent les 12 arêtes non déclarées et 6 modules non cartographiés préexistants.
- Archify `erd-modele` : entités `scenario` et `scenario.actions`.
- Graphify : graphe reconstruit.

## Review Triage Log

| Constat | Verdict | Suite |
| --- | --- | --- |
| `scenarioId` venu de l'URL non borné au journal | high : ligne géante, journal illisible au redémarrage | corrigé |
| Réactivation sans heure sûre : fausses lignes `manque` | medium | corrigé, testé |
| Déclenchement noté après l'exécution, pas avant | low : coupure pendant l'exécution notée `manque`, jamais relancée | rejeté (un motif et une écriture de plus) |
| Lumière murale visée seule et injoignable : ligne de commande en `echec` | low : aucune action de la maison ne vise seule une telle lumière | rejeté |
| Motif `annulee` non documenté | low | corrigé |
| Pas de requête Bruno pour `?type=` | low | corrigé |
| Vérifications de la fiche moins profondes (coupée au mur, membre nommé) | low | assertions ajoutées ; cas 28 et 54 couverts par les tests du moteur |
| Wiki et bascule Domoticz non tracés | medium | commit de wiki préparé ; étapes dans la PR |

## Recette sur le Pi (2026-12-23)

Confirmée par VinZ & Caro : six scénarios `actif`, lampes du soir à la Soirée, extinction de 23 h. Ils clôturent la story sans attendre la semaine d'essai de la fiche ; les extinctions de 1 h, 3 h, du matin et au départ n'ont pas encore été constatées sur le Pi.
