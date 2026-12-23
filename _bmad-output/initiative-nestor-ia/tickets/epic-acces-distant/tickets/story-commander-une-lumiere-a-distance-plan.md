---
title: 'Commander une lumière à distance'
type: feature
ticket: '1'
created: '2026-12-22'
status: done
baseline_revision: '76023289e2fe2ac495435f8b56f49bcad42d954d'
route: full
route_source: auto
risk: high
review: 'quick'
review_source: 'pinned'
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context:
  - '_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md'
  - '_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/contract.yaml'
  - '_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/tickets/story-commander-une-lumiere-a-distance.md'
  - 'composants/hub/README.md'
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E05-REQ-01 à E05-REQ-19, INV-1, INV-2, INV-3, INV-6, INV-7, OKR-3

**Problem:** La maison ne se commande que depuis son réseau local.

**Approach:** Réaliser la story 1 de la conception E05 (AD-1 à AD-11), validée par VinZ & Caro le 22/12/2026 (PR 63 fusionnée, qui vaut aussi accord pour construire).

## Boundaries & Constraints

**Always:** INV-1 (les commandes locales ne dépendent jamais d'AWS), INV-2 (aucun port entrant), INV-3 (identité obligatoire), INV-6 (journal complet), INV-7 (déploiement par la CI). Lumières seulement. Aucun nom, jeton, adresse MAC ou IP dans les messages. Aucune clé dans le dépôt, même de test.

**Never:** créer une ressource AWS depuis une session d'agent ; Google (5.2) ; groupes, état et supervision d'AWS à distance (5.3) ; appairage et HTTPS local (5.4) ; modifier les tests existants de l'API locale pour les faire passer.

## I/O & Edge-Case Matrix

La table « Verification » de la fiche fait foi (E05-REQ-01 à 19). Les refus et leurs statuts : tableau « Refus et échecs » de la conception et `contract.yaml`.

</frozen-after-approval>

## Code Map

- `composants/hub/internal/api/api.go` -- `commander`, `validerDemande`, `journalPret`, `refus` : logique à déplacer dans `internal/commandes`, réponses et journal inchangés.
- `composants/hub/internal/api/groupes.go` -- `commanderGroupe`, `resultatMembre` : second appelant à faire passer par `commandes`.
- `composants/hub/cmd/nestor-ia-hub/main.go` -- sous-commandes, options, `servir`, ordre d'arrêt (liaison fermée après la dernière commande, avant les passerelles).
- `composants/hub/cmd/nestor-ia-hub/surveillance.go` -- registre d'alertes, lancement des boucles, `configurerFreebox` comme modèle de lecture des variables.
- `composants/hub/internal/secrets` -- `Cle.Ecrire` / `Dechiffrer` pour `distant.cle`.
- `composants/hub/internal/alertes` -- ajouter `acces_distant_coupe`. `internal/modele/statut.go` : `Mesure` (forme commune, aucun champ neuf). `api/surveillance.go` concatène les mesures.
- `composants/hub/cmd/nestor-ia-sim/main.go`, `deploy/pi/docker-compose.e2e.yml`, `tests/parcours.sh` -- simulateurs et pile sans internet.
- `.github/workflows/hub.yml`, `sonar-project.properties`, `.github/dependabot.yml` -- CI à étendre à `composants/cloud`.

## Tasks & Acceptance

**Execution:**
- [x] `composants/hub/internal/commandes/` -- chemin de commande unique (contrôle, journal prêt, envoi, journal, motif ; « confirmée » ou « acceptée ») ; `api` l'appelle pour équipements et groupes -- AD-4
- [x] `composants/hub/internal/distant/`, `cmd/nestor-ia-hub` -- `distant preparer`, liaison MQTT TLS sortante, échéance, périmètre, rôle, réponses, reprise, mesure et alerte, variables `NESTOR_IA_DISTANT_*` ; compose du Pi -- AD-1, 3, 5, 7, 8, 11
- [x] `composants/cloud/` -- module Go : Lambda, groupe administrateurs, abonnement puis `SendDirectMessage`, délais journalisés, `contrat-distant.yaml`, tests avec faux AWS -- AD-2, AD-3
- [x] `deploy/aws/amorce.yaml`, `deploy/aws/distant.yaml` -- OIDC, IoT, Cognito, API Gateway (débit), Lambda, budget, étiquettes -- AD-6, 9, 10
- [x] `.github/workflows/hub.yml` -- tests du module cloud à chaque PR, déploiement après la publication, empreinte, saut sans échec tant que l'amorçage n'est pas fait -- AD-9
- [x] faux AWS (`nestor-ia-sim aws`), pile e2e, `tests/bruno/distant/` (hors CI) -- parcours sans internet
- [x] docs (`docs/hub`, `deploiement.md`, `AGENTS.md`), diagrammes `architecture-hub` et `erd-modele` comme prévu par la conception, `docs/graphify`, texte du wiki

**Acceptance Criteria:**
- E05-REQ-11: WHILE le faux AWS est absent, the hub shall confirmer les commandes locales.
- E05-REQ-17: WHEN une fusion ne change pas la partie AWS, the CI shall sauter le déploiement et le dire.

## Implementation Notes

- Collection Bruno de la recette dans `tests/bruno-distant/` et non `tests/bruno/distant/` : le test existant exige que chaque requête de `tests/bruno/` vise une route du hub, et la CI lance toute la collection.
- Sujet OIDC au format à identifiants numériques (dépôt créé après le 15/07/2026).
- Contrat distant : ajout du statut 500 et des motifs `annulee`, `erreur_interne`, que le hub peut rendre.
- Déploiement par `aws cloudformation`, sans outil SAM ; compartiment d'artefacts créé par l'amorçage.
- Non vérifié ici : pile e2e Docker complète (la CI la lance), aucun appel réel à AWS, délai réel.
- Texte du wiki préparé en correctif (`/mnt/project-files/wiki/wiki-story-5-1-acces-distant.patch`), à pousser.

## Plan Change Log

## Review Triage Log

| Constat | Verdict | Suite |
| --- | --- | --- |
| `internet_coupe` cherchée sans sa cible Freebox : suppression jamais appliquée | medium, confirmé dans `presence.go` | corrigé, test |
| Alerte ouverte dès le retour d'internet | low | corrigé : le délai repart |
| Alerte conservée après coupure de l'accès | low | corrigé au démarrage |
| Droits de la CI non limités à `nestor-ia-*` (API Gateway, Cognito, certificats IoT) | medium, confirmé | différé : ces ressources n'ont pas de nom choisi ; à arbitrer par VinZ & Caro |
| Sortie d'amorçage disant « variable » au lieu de « secret » | low | corrigé |
| Délai non journalisé sur les échecs | low | corrigé |
| E05-REQ-11 sans test | low | corrigé, test |
| Reprise de la liaison non testée | low | corrigé, test |
| Requêtes Bruno des refus absentes | low | corrigé |
| Liens `distant` vers `jeton`, `journal`, `modele` ajoutés au diagramme sans validation | low | retirés ; à arbitrer |
| Texte du wiki absent | low | préparé en correctif |

## Vérification de conception

- Archify (`--fail-on error`) : 0 erreur. Arêtes non déclarées : 7 à la base, 12 ici ; nouvelles : `distant` vers `jeton`, `journal`, `modele` ; `sim` vers `distant`, `secrets`. Modules non cartographiés : 4 à la base, 5 ici (`distant/faux`).
- Diagramme mis à jour seulement pour les modules et liens prévus par la conception ; le reste attend l'arbitrage de VinZ & Caro. `erd-modele` inchangé : ses valeurs d'énumération n'y sont pas détaillées.
- Graphe : appelants de `commandes` = `api` et `distant`, tous dans le diff.

## Design Notes

Le module cloud ne peut pas importer `internal/` du hub : les types des messages sont écrits des deux côtés et vérifiés par un même jeu d'exemples JSON.
Recette réelle du 2026-12-23 (VinZ & Caro, en 4G) : lumière allumée et éteinte à distance (459 ms, limite 2000 ms), hub arrêté → 503 `hub_injoignable`, demande sans jeton → 401. Non essayés en réel : refus d'un jeton expiré, d'un jeton d'identité et d'un compte hors du groupe `administrateurs`.

## Verification

**Commands:**
- `cd composants/hub && go test -race ./...` -- expected: tout passe
- `cd composants/cloud && go test -race ./...` -- expected: tout passe
- pile e2e (`docs/exploitation/deploiement.md#tests-de-bout-en-bout`) -- expected: parcours réussi
