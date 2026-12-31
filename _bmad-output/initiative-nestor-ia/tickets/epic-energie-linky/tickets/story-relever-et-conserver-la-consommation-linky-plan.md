---
title: 'Relever et conserver la consommation Linky'
type: feature
ticket: '1'
created: '2026-12-31'
status: built
baseline_revision: '9d736a3'
route: 'full'
route_source: 'auto'
risk: 'medium'
review: 'quick'
review_source: 'pinned'
lenses_ran: ['quick', 'ecart-conception']
review_loop_iteration: 0
context:
  - '_bmad-output/initiative-nestor-ia/tickets/epic-energie-linky/tickets/story-relever-et-conserver-la-consommation-linky.md'
  - '_bmad-output/initiative-nestor-ia/tickets/epic-energie-linky/arch-epic-energie-linky/arch-epic-energie-linky.md'
  - 'composants/hub/README.md'
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E08-REQ-01 à E08-REQ-09, INV-1, INV-3, OKR-1

**Problem:** La consommation d'électricité n'est lue que par Domoticz, qui sera arrêté ; NestorIA ne la connaît pas.

**Approach:** Chaque matin, le hub relève les 7 derniers jours chez Conso API, les range dans MongoDB Atlas, reprend les totaux des années passées un lot par jour, et rend kWh et euros par `GET /api/v1/energie` (conception E08 AD-1 à AD-7, validée le 31/12/2026).

## Boundaries & Constraints

**Always:** INV-1 (le hub démarre et commande sans internet, sans base et sans Linky) ; INV-3 (rôle `utilisateur` au moins). Trois requêtes par jour au plus, comptées sur disque avant l'envoi, une à la fois, redémarrages compris. Jeton et numéro de compteur absents des logs, des erreurs, de l'API et de la base.

**Never:** Requête réelle à Conso API depuis un test ; bouton « relever maintenant » ; changement de la route `/historique`, de la collection `mesures`, de l'API distante ou de `deploy/aws/` ; écrans (story 2), alerte de journée inhabituelle (story 3), heures creuses, production, puissance maximale.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E08-REQ-01 | Relevé | Réponse réelle anonymisée de 3 jours | 5 248, 6 159, 5 071 Wh rangés, 96 valeurs par jour | Aucune |
| E08-REQ-01 | Changement d'heure | Jours de 23 et 25 heures | 92 et 100 valeurs, total juste | Aucune |
| E08-REQ-02 | Erreurs et 10 redémarrages | Conso API répond 500 | 2 requêtes ce jour-là, jamais plus de 3, jamais deux à la fois | Une reprise 3 h après |
| E08-REQ-02 | Base injoignable, ou compteur impossible à écrire | — | Aucune requête | Nouvel essai plus tard |
| E08-REQ-03 | Panne de 4, puis 12 jours | Le relevé réussit de nouveau | Tout en un relevé ; puis un lot de 7 jours par jour | Un trou refusé est passé |
| E08-REQ-04 | Première mise en service | Aucun passé | Un lot de totaux par jour, arrêt à 36 mois ou au refus | Lot refusé : moitié moins long le lendemain |
| E08-REQ-05 | Prix changé en cours de mois ; sans tarif | — | Chaque jour à son prix ; `null` | — |
| E08-REQ-06 | Jour, semaine, mois, année | Jours connus et manquants | Sommes et bornes à l'heure de Paris | 400, 503 |
| E08-REQ-07 | Invité | — | 403 `role_insuffisant` | — |
| E08-REQ-08 | 401 ; 3 jours sans jour nouveau | — | `linky_refuse` ; `linky_en_retard` ; résolues au relevé suivant | — |
| E08-REQ-09 | Cycle complet | Logs, erreurs, réponses, fichier, documents | Ni jeton ni numéro | — |

</frozen-after-approval>

## Code Map

- `composants/hub/internal/historique/mongodb.go` -- connexion à Atlas à partager, index d'effacement, erreurs sans l'adresse
- `composants/hub/internal/linky/` -- paquet neuf : client, carnet, relevé, base, lecture ; `faux/` pour les tests
- `composants/hub/internal/config/` -- `energie.yaml`
- `composants/hub/internal/{modele,alertes,logs}` -- types de la route, alertes, rubrique
- `composants/hub/internal/api/` -- route, mesure, `openapi.yaml`
- `composants/hub/cmd/nestor-ia-hub/` -- variables, branchement après l'historique
- `composants/hub/internal/integration/`, `tests/bruno/`, `tests/playwright/` -- contrat de la route

## Tasks & Acceptance

**Execution:**
- [x] `internal/historique/mongodb.go` -- ouvrir une autre collection sur la même connexion
- [x] `internal/linky/` -- client, budget, relevé, reprise du passé, alertes, base, lecture, tests
- [x] `internal/config/energie.go`, `config/energie.yaml`, `tests/config/energie.yaml` -- tarif daté
- [x] `internal/api`, `internal/modele`, `openapi.yaml` -- route et mesure
- [x] `cmd/nestor-ia-hub`, `deploy/pi/docker-compose.yml` -- deux variables
- [x] Bruno, intégration, Playwright, types de l'application
- [x] Documentation, diagrammes, graphe

**Acceptance Criteria:**
- INV-1 : WHERE le Linky n'est pas réglé, the hub shall fonctionner comme avant et n'envoyer aucune requête à Conso API.
- E08-REQ-02 : IF une seule des deux variables est réglée, ou si le numéro n'a pas 14 chiffres, THEN the hub shall refuser de démarrer sans citer la valeur.

## Implementation Notes

- 31/12/2026, 10:35 : VinZ & Caro donnent neuf prix plus anciens du kWh, de septembre 2024 à août 2026. Chacun est compté depuis le 1er du mois. Leur abonnement n'est pas connu : `abonnementAnEur` devient facultatif, et `abonnementEur` vaut alors `null`.
- Le jour où le hub est en marche mais n'a encore rien relevé depuis longtemps, l'alerte de retard attend une heure après l'heure du relevé, le démarrage ou le retour d'internet.
- Un jeton refusé n'ouvre pas en plus `linky_en_retard` : une seule alerte par cause.

## Plan Change Log

## Review Triage Log

Revue rapide du 31/12/2026 : 1 high, 6 medium, 6 low, 0 false. Tout est corrigé, sauf mention contraire.

| Constat | Verdict | Suite |
| --- | --- | --- |
| Un jour jamais complet sort de la semaine relue et n'a plus de total | high | patch : `suivre` le note en trou, puis demande son total ; `TestJourJamaisComplet` |
| Un jour partiel compte comme un jour nouveau | medium | patch : seul un jour complet compte |
| `linky_refuse` reste ouverte quand le jeton est admis sans donnée | medium | patch : toute réponse 200 la résout |
| Lot refusé et borné à 36 mois : même période redemandée | low | patch : la longueur réelle est divisée |
| Lectures de `/energie` non limitées à une à la fois | medium | patch : même règle que l'historique |
| Contrat inexact pour un jour incomplet dans une semaine ou un mois | medium | patch : `openapi.yaml` et `api.md` précisés |
| Mode d'emploi dans `docs/` | low | patch : déplacé dans le wiki, commit à pousser après la fusion |
| Abonnement facultatif sans replan | medium | patch : fiche et AD-6 mises à jour |
| Analyse de code et révision des diagrammes | low | patch : régénérées |
| Publication des diagrammes non dite | low | à lancer depuis le PC de VinZ après la fusion |
| Ligne « Secrets » de l'architecture | low | patch |
| Constats de départ non consignés | low | 365 jours admis (VinZ & Caro, 31/12/2026) ; fin de validité du jeton non lue : une session d'agent n'a pas le jeton, `linky_refuse` prévient |
| Administrateur non testé | medium | patch : `TestEnergie` |

## Design Notes

- **Premier jour :** sans carnet (première mise en service, ou fichier perdu), le hub ne sait pas ce qui est déjà parti ce jour-là, Domoticz compris. Il attend le lendemain.
- **Reprise prévue d'avance :** l'heure de la reprise est écrite avec le compteur, avant l'envoi, puis effacée si tout va bien. Un arrêt pendant la requête ne perd donc pas la journée.
- **Pas de renvoi caché :** le client HTTP de Go renvoie seul une requête sur une connexion réutilisée. Connexions non gardées, HTTP/1.1, redirections non suivies.
- **Lot refusé :** 365 jours sont admis (constat du 31/12/2026), mais un lot qui commence avant les données d'Enedis est refusé d'un bloc. Un refus 400 ou 404 divise le lot par deux, jusqu'à 7 jours, puis la reprise s'arrête.
- **Tarif partiel :** un total dont un jour connu n'a pas de tarif vaut `null` : une somme partielle passerait pour le coût de la période.
- **Pile de tests :** le hub de la pile ne reçoit pas de jeton. Le cycle complet, avec le faux Conso API et le vrai MongoDB de la pile, tourne dans les tests d'intégration, à horloge simulée. Aucune variable d'adresse de test dans le hub.

## Vérification de conception

- Graphe mis à jour (`graphify update .`). `Collection` et `Indexer` de l'historique n'ont que deux familles d'appelants : l'historique et `linky`.
- Archify, base 9d736a3 puis story : 0 erreur, 0 arête non déclarée avant et après ; modules non cartographiés 7 puis 8 (`linky/faux`, faux de test comme les autres). `architecture-hub` : module `linky`, Conso API et 4 arêtes, prévus par la conception validée.
- Modèle de données : `erd-modele` et `docs/hub/modele-donnees.md` portent le document `energie` et le tarif. `finalize` signale deux croisements de traits dans `erd-modele`, déjà là avant.

## Verification

**Commands:**
- `cd composants/hub && go vet ./... && go test ./...` -- expected: tout passe
- `go run ./cmd/nestor-ia-hub config verifier --config ../../config` -- expected: configuration valide
- `cd composants/app && npm run types && npm test` -- expected: tout passe
