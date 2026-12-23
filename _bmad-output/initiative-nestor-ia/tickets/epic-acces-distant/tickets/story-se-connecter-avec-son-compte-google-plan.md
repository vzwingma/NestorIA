---
title: 'Se connecter avec son compte Google'
type: feature
ticket: '2'
created: '2026-12-23'
status: done
baseline_revision: '1ae9e2650b652afec8a5fcbed934976cd7895cc1'
route: full
route_source: auto
risk: medium
review: 'quick'
review_source: 'auto'
lenses_ran: []
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md
  - docs/architecture/adr/0013-connexion-google-comptes-rattaches.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E05-REQ-20, E05-REQ-21, E05-REQ-22, INV-3, INV-6

**Problem:** l'accès à distance demande un mot de passe et un code propres à NestorIA ; les deux administrateurs veulent leur compte Google.

**Approach:** Google devient fournisseur d'identité de l'annuaire Cognito ; une fonction « portier » refuse tout profil non créé par un administrateur ; la CI ne touche qu'à l'annuaire de NestorIA (E05 AD-12 à AD-18).

## Boundaries & Constraints

**Always:** INV-3, INV-6. Google seul une fois réglé (AD-15) ; sans réglage Google, la pile se déploie et le mot de passe marche (AD-16). Scopes Google : openid et email seulement.

**Never:** toucher au hub, à l'API distante ou aux messages ; écran de connexion (E06) ; association à l'écran et QR code (5.4) ; révocation (5.5) ; agir sur AWS ou Google depuis la session.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E05-REQ-21 | compte Google inconnu | origine PreSignUp_ExternalProvider, userName Google_<id> | refus ; journal : identifiant et adresse masquée | erreur rendue à Cognito |
| E05-REQ-21 | inscription directe ou origine inconnue | PreSignUp_SignUp, chaîne vide | refus | idem |
| E05-REQ-20 | création par un administrateur | PreSignUp_AdminCreateUser | accepté, événement inchangé | aucune |

</frozen-after-approval>

## Code Map

- `composants/cloud/cmd/api-distante/main.go` -- modèle d'un point d'entrée Lambda ; ne pas changer `internal/`
- `deploy/aws/distant.yaml` -- annuaire, client, fonction existante à imiter (rôle, journaux, limite)
- `deploy/aws/amorce.yaml` -- statements `CreerLesComptes` et `Comptes`
- `.github/workflows/hub.yml` -- job `aws` : empreinte, construction, paramètres
- `docs/hub/api.md`, `docs/exploitation/deploiement.md`, `docs/.archify/architecture-globale/candidate.json`

## Tasks & Acceptance

**Execution:**
- [x] `composants/cloud/internal/portier/` et `cmd/portier/` -- refus et journal, avec tests de la matrice
- [x] `deploy/aws/distant.yaml` -- paramètres Google, condition, fournisseur, portier, annuaire protégé, liste des retours
- [x] `deploy/aws/amorce.yaml` -- quatre droits IdentityProvider, étiquette exigée sur les annuaires
- [x] `.github/workflows/hub.yml`, `.gitignore` -- construire le portier, variables Google, empreinte
- [x] `docs/` -- api, déploiement, diagramme global (Google), index ADR
- [x] `docs/graphify/` -- `graphify update .`

**Acceptance Criteria:**
- E05-REQ-22: WHEN un compte Google est rattaché, the system shall garder le `sub` et le groupe du compte existant (recette sur le vrai compte).
- AD-16: WHEN l'identifiant ou le secret Google manque, the system shall se déployer sans Google.
- AD-17: the system shall refuser à la CI toute action sur un annuaire sans l'étiquette `projet: nestor-ia`.

## Implementation Notes

- Sans Google, la CI passe `aucun` aux deux paramètres : SAM refuse une valeur vide, et un paramètre omis garderait l'ancienne valeur (le retour arrière d'AD-15 ne marcherait pas).
- `RetourConnexion` devient la liste `RetoursConnexion` (AD-18). La liste garde la seule adresse locale.
- La création d'annuaire n'a pas le droit `TagResource` sans étiquette : la CI pourrait sinon étiqueter l'annuaire d'un autre projet puis le modifier.
- Google refuse la fenêtre intégrée de Bruno : la recette avec Google passe par le navigateur (wiki).

## Plan Change Log

2026-12-23, recette sur le vrai compte (VinZ & Caro) :

- Réussi : connexion du premier compte par Google et commande à distance ; même auteur au journal ; autre compte Google refusé.
- Reporté à la story 4 (E05-REQ-41, 42) : le second compte, enrôlé par QR code et Google.
- Non vérifié : la troisième ligne de journal, en local, avec un jeton réémis au `sub` Cognito ; la recette du second administrateur.

## Review Triage Log

Revue faite dans le fil, sans sous-agent. Deux défauts trouvés et corrigés : paramètre Google vide refusé par SAM ; droit `TagResource` sans condition à la création d'annuaire.

## Vérification de conception

Hub et `config/` non touchés. Archify : 0 erreur, 7 arêtes non déclarées, toutes déjà là. Aucun écart de conception nouveau. Diagramme global : acteur Google ajouté (prévu par l'arch-epic).

## Design Notes

Le rattachement d'avant la première connexion, l'absence du scope `profile` et le comportement de `aws:ResourceTag` ne se vérifient que sur le vrai compte : ils vont dans la recette.

## Verification

**Commands:**
- `cd composants/cloud && go vet ./... && go test -race -count=1 ./...` -- tout passe
- `cd deploy/aws && uvx cfn-lint==1.64.0 amorce.yaml distant.yaml` -- aucun message

**Manual checks:**
- Recette de la fiche, par VinZ & Caro après les étapes humaines.
