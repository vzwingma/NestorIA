---
title: 'Story 1.10 : intégrer deCONZ à la pile NestorIA'
type: feature
ticket: '10'
created: '2027-01-02'
status: in-progress
baseline_revision: 'b610ed6607138dbb377b769ff8ea4dde3c9cd768'
route: full
route_source: auto
risk: medium
review: quick
review_source: auto
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md
  - docs/exploitation/deploiement.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E01-REQ-85 à E01-REQ-91, INV-1, INV-2, INV-9, OKR-5

**Problem:** deCONZ tourne encore dans la pile de Domoticz, et rien ne sauvegarde ses équipements appairés : une carte SD perdue oblige à tout réappairer.

**Approach:** appliquer la section « Story 10 » de l'arch-epic (AD-49 à AD-53), validée par VinZ & Caro le 02/01/2027 (« Sauvegarde maintenant, bascule au retour »). Deux PR : la sauvegarde (lot 1), puis la pile (lot 2), fusionnée avec eux.

## Boundaries & Constraints

**Always:** INV-1 ; dossier de deCONZ monté en lecture seule ; une base douteuse n'est jamais sauvegardée ; le reste de la sauvegarde part toujours.

**Never:** service `deconz` dans `deploy/pi/docker-compose.yml` au lot 1 ; export par l'API de deCONZ (archive ensuite lisible sans clé) ; écriture dans son dossier.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E01-REQ-90 | Sauvegarde | base au repos | `deconz-zll.db` dans l'archive, identique | — |
| E01-REQ-90 | Base en cours d'écriture | `zll.db-journal` présent, ou fichier modifié pendant la lecture | nouvelle lecture 5 s plus tard, 3 au plus | puis E01-REQ-91 |
| E01-REQ-91 | Base illisible | absente, sans droit, pas SQLite, format WAL | reste sauvegardé pour le jour, archive du mois intacte | `sauvegarde_en_echec`, nouvel essai après une heure |
| E01-REQ-90 | Restauration | dernière archive sans la base | base reprise de la plus récente qui l'a, signalée | archive illisible sautée |

</frozen-after-approval>

## Code Map

- `composants/hub/internal/deconz/base.go` (nouveau) -- `CopierBase` ; seul paquet qui connaît deCONZ (AD-10)
- `composants/hub/internal/sauvegarde/{archive,sauvegarde,restauration}.go` -- `Options.Deconz`, `lireReseaux`, `completerReseaux`, `Bilan.Anciens`
- `composants/hub/cmd/nestor-ia-hub/{main,sauvegarde}.go` -- `NESTOR_IA_DECONZ_DOSSIER`, branchement si un équipement utilise deCONZ
- `deploy/pi/docker-compose{,.e2e}.yml`, `tests/parcours.sh` -- dossier du Pi en lecture seule ; base d'essai dans la pile de tests

## Tasks & Acceptance

**Execution, lot 1 (sauvegarde) :**
- [x] `internal/deconz` -- copie cohérente de la base + tests -- AD-53
- [x] `internal/sauvegarde` -- archive, alerte, restauration + tests -- AD-53
- [x] `cmd/nestor-ia-hub`, `deploy/pi`, `tests/parcours.sh` -- réglage, montage, parcours
- [x] `docs/`, `docs/graphify/`
- [ ] Wiki (sauvegarde et restauration), après la fusion
- [ ] Constat sur le Pi : la sauvegarde du lendemain contient la base

**Execution, lot 2 (pile), avec VinZ & Caro :**
- [ ] Alléger AD-49 et E01-REQ-89 (Domoticz n'est plus utilisé), avec leur accord
- [ ] Service `deconz` dans la pile, Dependabot sans fusion automatique, diagrammes, bascule

**Acceptance Criteria:**
- E01-REQ-90, E01-REQ-91 : table de la fiche de la story.

## Implementation Notes

- Implémentation dans la session principale, sans sous-agent (contexte déjà chargé).

## Plan Change Log

## Review Triage Log

- Passe 1 (quick, relecture par l'auteur) : 2 low, corrigés (ponctuation de deux documents, retrait de deCONZ incomplet dans le README).

## Vérification de conception

- Archify, avant (b610ed6) et après : 0 erreur, 0 lien non déclaré, 8 modules non cartographiés (les mêmes) : aucun écart nouveau.
- Graphify mis à jour ; `archiver` n'est appelé que par `Envoyer`. `deconz-zll.db` est décrit dans `docs/hub/modele-donnees.md` ; il n'est pas une entité du modèle.

## Verification

- 2027-01-02 : `gofmt`, `go vet`, `go test -race ./...` et `config verifier` passent ; `docker compose config` valide pour le Pi et la pile de tests. Parcours Docker sans internet laissé à la CI. Essai sur un vrai deCONZ 2.33.2 : `zll.db` est en SQLite classique, et l'export par l'API est lisible sans clé.

**Commands:**
- `cd composants/hub && gofmt -l . && go vet ./... && go test -race ./...` -- tout passe
