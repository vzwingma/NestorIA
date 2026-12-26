---
title: "Conserver l'historique des mesures dans le cloud"
type: feature
ticket: '6'
created: '2026-12-25'
status: in-review
baseline_revision: '92083b1f41477a4c37f77b0d71160d890bc7402b'
route: full
route_source: auto
risk: medium
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context: [_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md, docs/architecture/adr/0025-historique-mongodb-atlas-tenu-par-le-hub.md, docs/hub/api.md, docs/hub/modele-donnees.md, deploy/pi/docker-compose.yml]
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E05-REQ-36, 37, 38, 70 à 77 ; INV-1, INV-3. Conception validée par VinZ & Caro (carte du 25/12/2026, 23 h 23) ; code demandé le même jour, 23 h 36 (« oui »).

**Problem:** le hub ne garde que le dernier état de chaque équipement : aucune courbe n'est possible.

**Approach:** le hub relève les états, garde les points jusqu'à la confirmation de MongoDB Atlas, puis relit et résume une période par `GET /api/v1/historique`.

## Boundaries & Constraints

**Always:** INV-1, INV-3 ; E05 AD-70 à AD-78. Une commande et le démarrage n'attendent jamais l'historique. L'adresse d'Atlas n'est ni dans les logs, ni dans une erreur, ni dans l'API. Sans `NESTOR_IA_HISTORIQUE_URL`, le hub fonctionne comme avant.

**Never:** écrans et graphes (story 7 d'E06) ; Linky (E08) ; reprise de Domoticz ; présence, mode, phase, auteur ou nom d'équipement dans l'historique ; toucher à `composants/cloud`, `deploy/aws/`, `config/` ou aux passerelles.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E05-REQ-36 | Relevé | Porte ouverte 5 s ; température qui varie | Deux points ; un point par 5 min | Horloge non sûre : rien |
| E05-REQ-37, 71 | Lecture | Jour, semaine, mois, année ; jours de 23 et 25 h | Bornes à l'heure de Paris ; moyenne pondérée, min, max, nombre | 400, 422 |
| E05-REQ-38, 74 | Coupure | 2 h, redémarrage pendant la coupure ; renvoi | Tous les points, une seule fois | Reprise croissante, 1 h au plus |
| E05-REQ-70, 73 | Trou | Stable 6 h ; arrêt 6 h ; injoignable ; climat muet 3 h | Valeur ; `null` ensuite | |
| E05-REQ-72 | Droits | Invité ; utilisateur sur `raspberry_pi` | Refus | 403 `role_insuffisant` |
| E05-REQ-75 | Base neuve | Première connexion | Index d'effacement à 5 ans sur `jour` | Index déjà réglé autrement : laissé tel quel |
| E05-REQ-76 | Base injoignable | Lecture | Commandes intactes | 503 `historique_injoignable` en 6 s |
| E05-REQ-77 | Retard | 24 h d'attente, internet en marche | Alerte, résolue au rattrapage | |

</frozen-after-approval>

## Code Map

- `composants/hub/internal/ouvertures` -- modèle à suivre : lecture des états chaque seconde par `Etat(id)`, horloge injectée ; ne pas modifier.
- `composants/hub/internal/distant/liaison.go` -- modèle : `Mesures()`, alerte qui tient compte d'`internet_coupe`.
- `composants/hub/cmd/nestor-ia-hub/{main,surveillance,distant}.go` -- lecture des variables avant tout démarrage, branchement, arrêt.
- `composants/hub/internal/api/{api,surveillance}.go`, `openapi.yaml` -- table des routes, mesures techniques, contrat.
- `composants/hub/internal/integration/harnais_test.go` -- modes interne et externe.
- `deploy/pi/docker-compose{,.e2e}.yml`, `tests/bruno/` -- variable, serveur MongoDB de test.

## Tasks & Acceptance

**Execution:**
- [x] `composants/hub/internal/modele/historique.go` -- séries, demande, courbes, refus -- partagés par `api` et `historique`, sans lien entre eux.
- [x] `composants/hub/internal/historique` -- relevé, file d'attente et fichier, envoi, base MongoDB, lecture et résumé, mesure et alerte.
- [x] `composants/hub/internal/api`, `cmd/nestor-ia-hub` -- route, contrat, branchement.
- [x] Tests unitaires de la matrice, intégration, Bruno ; MongoDB épinglé dans la pile de tests.
- [x] `docs/hub`, `docs/exploitation`, README, diagrammes, graphe, types de l'application.

**Acceptance Criteria:**
- E05-REQ-37: WHEN une lampe s'allume dans la pile de tests, the hub shall rendre ce passage par l'historique, lu dans un vrai MongoDB.
- INV-1: IF la base est muette, THEN les commandes shall répondre comme avant.

## Implementation Notes

- Implémentation faite dans la session de conception, sans sous-agent : tout le contexte y était déjà.

## Plan Change Log

## Review Triage Log

| Constat (relecture rapide) | Verdict | Suite |
|---|---|---|
| Relevé arrêté après environ 9 h sans internet : le noyau se dit alors non synchronisé | high, patch | Une synchronisation depuis le démarrage suffit, comme pour la phase ; `TestHorlogeSureUneFois` |
| Points comptés comme écrits si la réécriture à 30 jours échoue | medium, patch | Compte décalé des points abandonnés ; `TestAbandonSansReecriture` |
| Erreur de lecture du fichier ou ligne très longue : la suite est perdue | medium, patch | Lecture sans limite de ligne ; fichier renommé `.illisible` en cas d'erreur ; `TestLigneDeZeros` |
| Le démarrage attend la relecture du fichier | medium, patch | Relecture en arrière-plan |
| Volet déplacé à la télécommande : positions intermédiaires gardées | medium, patch | Un point après 10 s d'immobilité ; `TestReleveEcarte` |
| INV-1 et 503 sans test par l'API | medium, patch | `TestHistoriqueBaseMuette` |
| Autres vérifications seulement unitaires (porte 5 s, coupure de 2 h, alerte à 24 h) | low, rejeté | Durées injouables en intégration ; règles couvertes avec une horloge simulée |
| Adresse Atlas refusée par le pilote, dite « internet coupé » | medium, patch | Contrôlée au démarrage, sans réseau ; `TestAdresse` |
| Série vide après la première : 422 au lieu de 400 | low, patch | 400 ; `TestRefus` |

## Design Notes

- `historique` n'importe que `modele` et `alertes` : l'écriture atomique (`secrets`) lui est donnée par le programme principal.
- Le fichier ne sert qu'aux points en retard : ajouts par paquets, réécrit seulement s'il est abîmé ou quand des points sont abandonnés, effacé une fois tout confirmé. Une ligne déjà envoyée peut y rester : la renvoyer est sans effet.
- La résolution DNS d'une adresse `mongodb+srv` a lieu à la connexion, jamais au démarrage : le hub démarre sans internet.

## Vérification de conception

Graphe reconstruit (5884 nœuds). Archify, base `92083b1` : 0 erreur ; 7 écarts hors diagramme, comme avant la story ; aucune arête non déclarée une fois le module `historique` et l'acteur MongoDB Atlas ajoutés au diagramme, comme prévu par AD-70.
Modèle de données : collection `mesures` ajoutée à `erd-modele/candidate.json` et `docs/hub/modele-donnees.md`, conforme à AD-71.

## Verification

**Commands:**
- `cd composants/hub && gofmt -l . && go vet ./... && go test -race ./...` -- tout passe
- `cd composants/app && npm run api && npm run types && npm test` -- sans erreur
- Pile de bout en bout sans internet (`docs/exploitation/deploiement.md`) -- intégration, Bruno et Playwright passent

**Manual checks:**
- Sur le Pi : mémoire du hub avec le pilote, lecture d'un an de 8 séries, fréquence des capteurs de climat.
