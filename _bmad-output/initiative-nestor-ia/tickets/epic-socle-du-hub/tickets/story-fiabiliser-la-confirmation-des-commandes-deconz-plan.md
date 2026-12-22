---
title: 'Fiabiliser la confirmation des commandes deCONZ'
type: bugfix
ticket: 7
created: '2026-12-22'
status: built
baseline_revision: 'bebf2c1ce51216f604b2a43b8b7fdab36ad5aa04'
route: full
route_source: auto
risk: high
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 1
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md
  - _bmad-output/initiative-nestor-ia/plan-1-5-corrections-revue.md
  - docs/hub/api.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E01-REQ-35, E01-REQ-36, E01-REQ-61, INV-1, INV-3, INV-6, OKR-3.

**Problème :** Un allumage envoyé puis remplacé peut rendre caduc l'état « éteint » du cache. Le succès REST de l'extinction suivante ne prouve pas que la lumière est éteinte.

**Approche :** Suivre la confiance par équipement dans l'adaptateur deCONZ et séparer la preuve de reprise de confiance de la preuve d'accusé (AD-3, AD-4, AD-13, validés le 21/12/2026).

## Boundaries & Constraints

**Toujours :** INV-1 — piloter et vérifier hors ligne ; INV-3 — refuser sans identité valide, sans `PUT` ; INV-6 — tracer le résultat, l'auteur, l'origine et la nature.

**Jamais :** pas de changement de contrat API, de modèle, de déploiement, de disponibilité du seul fait de l'incertitude, ni de `delaiMs`. Hors périmètre : Zigbee2MQTT, Domoticz, capteurs disparus, mesure ou commande sur le Pi. Conserver les corrections de `18f70ced85fd23c3185b6ca48e8ff9c2c9e8d72f` et la story 1.5 `done`.

## I/O & Edge-Case Matrix

| ID | Déclencheur / condition | Résultat attendu |
| --- | --- | --- |
| E01-REQ-35, INV-6 | Quand un allumage déjà envoyé est remplacé sans accusé | Renvoyer et journaliser `409 remplacee` ; rendre incertain l'état « éteint » du cache. |
| E01-REQ-35, E01-REQ-61, INV-6 | Si l'extinction suivante obtient un succès REST sans événement | Renvoyer et journaliser `504 sans_accuse`. |
| E01-REQ-61 | Si `on=false` est reçu avant le début du `PUT` de l'extinction | Ne pas l'utiliser comme accusé, même si son application est retardée. |
| E01-REQ-35, E01-REQ-61 | Si le même événement est reçu après le début du `PUT` mais avant son retour | Renvoyer `200` seulement après succès du REST ; un refus REST reste un `503 injoignable`. |
| E01-REQ-35, E01-REQ-61 | Après expiration d'un `PUT` entamé, si la commande suivante demande `on` et `bri` | Une valeur présente uniquement dans le cache ne suffit pas ; deux événements frais successifs peuvent couvrir les deux valeurs. |
| E01-REQ-35, OKR-3 | Si une commande est remplacée ou expire avant l'envoi sur un état fiable | Aucun `PUT` pour cette commande ; le raccourci « déjà atteint » reste disponible sans `GET` supplémentaire. |
| E01-REQ-36 | Quand le WebSocket de la même ressource couvre tous les champs potentiellement modifiés après la dernière mise en incertitude et la fin locale des `PUT` concernés | Rétablir la confiance. Un événement reçu pendant un ancien `PUT`, une autre ressource ou un message partiel ou de seule disponibilité ne suffit pas. |
| E01-REQ-36 | Quand une relecture lancée après la mise en incertitude et la fin des envois concernés fournit tous ces champs et passe les contrôles de fraîcheur | Rétablir la confiance. Une relecture prématurée ou partielle ne suffit pas. |
| E01-REQ-61 | Si une relecture rétablit la confiance pendant une commande partie en état incertain | Ne pas confirmer cette commande à partir du REST ni changer ses conditions d'accusé. |
| E01-REQ-36 | Quand le flux se coupe pendant l'attente | Renvoyer `503 injoignable` ; le WebSocket rouvert ne rétablit la disponibilité qu'après relecture AD-4. |

</frozen-after-approval>

## Code Map

- `composants/hub/internal/deconz/deconz.go` — `Commander`, `envoyer`, `accuse`, `retirer`, `deconnecter` : cycle d'attente et créneau de `PUT` par équipement ; `reception`, `relire`, `appliquerEvenement`, `fusionnerEtat` : ordre local et fraîcheur par ressource.
- `composants/hub/internal/deconz/conversion.go` — `versDeconz` donne les valeurs commandées (`Marche`, `Niveau`) ; préserver le niveau mémorisé. `fusionnerEtat` renvoie les seules valeurs observées et retenues.
- `composants/hub/internal/deconz/deconz_test.go` — reprendre les doubles REST et les régressions de seuil, remplacement, relecture et coupure. `composants/hub/internal/integration/deconz_test.go` — reprendre `attendrePutDeconz`, `controlerDeconz`, `verifierTraceDeconz` et élargir le helper de commande asynchrone.

## Tasks & Acceptance

**Exécution :**
- [x] `composants/hub/internal/deconz/deconz.go` et `deconz_test.go` — corriger et prouver `409` puis `504` avec succès REST seul ; rejouer avec événement après début d'envoi. Étendre au délai, à la couverture partielle, à la reprise de confiance et à AD-4.
- [x] `composants/hub/internal/integration/deconz_test.go` — vérifier les réponses et le journal complets dans la pile hors ligne, l'absence de `PUT` sans jeton et la latence nominale. Les contrôles existants du faux suffisent.
- [x] `docs/hub/api.md` — préciser l'exception « déjà atteint » sans modifier le contrat ; régénérer `docs/graphify/` et comparer le contrôle Archify à la base du plan.

**Critères d'acceptation :**
- **INV-3 :** Si la commande est sans jeton, le hub renvoie `401` et le faux ne reçoit aucun `PUT`.
- **OKR-3 :** Quand le faux confirme sans retard injecté dans la pile hors ligne, `delaiMs` reste sous 500 ms. Ce résultat ne mesure pas la latence du Pi.

## Implementation Notes

- Branche `fix/story-1.5-deconz` comme prescrit par la fiche. Le répertoire non suivi `tests/docs/graphify` est une sortie temporaire créée lors du repérage, hors diff de livraison ; le garde-fou local refuse sa suppression. Ne pas le modifier ni l'inclure.
- Outillage repéré : Go Windows `C:\Program Files\Go\bin\go.exe` (1.26.12) ; Docker et GCC sont disponibles dans WSL `Ubuntu-24.04`. La version Graphify installée n'a pas les sous-commandes structurales de la documentation : utiliser `graphify query` pour examiner les relations si besoin.
- L'adaptateur suit l'incertitude par équipement et vérifie la preuve par identité de ressource. Les tests réutilisent le faux existant et des barrières locales sur les requêtes HTTP.

## Plan Change Log

- Passe 1 : l'observation WebSocket arrivée pendant un ancien `PUT` peut laisser repartir la suivante sur un cache trompeur. Arbitrage de conception en attente. Le build testé a été préservé localement dans `80230aec5323925960df8b4fc966acc11d341001` ; conserver la distinction entre reprise de confiance et accusé et les tests de remplacement, d'expiration et de relecture. Aucun commit ni push sur la branche de la PR.
- REPLAN validé le 22/12/2026 : attendre la fin locale de l'ancien envoi pour les deux voies de reprise de confiance, sans changer l'accusé du `PUT` courant. Fiche et AD-3 synchronisés ; ajouter la régression qui bloque l'ancien `PUT` pendant la réception de l'événement.

## Review Triage Log

Passe 1 : 1 élevé, 3 moyens, 1 faible et 1 limite préexistante.

| Constat | Verdict | Voie | Preuve et suite |
| --- | --- | --- | --- |
| Un événement peut arriver entre la pose du seuil et l'entrée dans le transport HTTP | moyen | defer | Séquence déjà présente dans la base et explicitement relevée dans la revue 1.5. AD-13 ne permet pas d'attribuer un événement à un `PUT` particulier. |
| Un événement peut rétablir la confiance avant que le `PUT` remplacé en vol ne modifie l'appareil | élevé | intent_gap | Exemple : événement `on=false` avant l'application de l'ancien `PUT on=true`, puis extinction confirmée sur le seul REST. AD-3 impose actuellement d'attendre la fin de l'ancien envoi pour la relecture, pas pour le flux. Demander l'arbitrage avant de coder. |
| Un changement d'ID REST empêche le rétablissement de la confiance | moyen | patch | La même ressource est reconnue par `uniqueid` après relecture, mais la preuve reste indexée par l'ancienne paire ID REST et `uniqueid`. |
| Un refus REST complet sans effet invalide le cache | moyen | patch | `retirer` invalide aussi après le refus avant toute modification du faux deCONZ ; distinguer le refus complet d'un résultat partiel, illisible ou indéterminé. |
| La coupure ne part pas d'un état déjà incertain | moyen | patch | Le test de coupure part d'une prise fiable ; créer l'incertitude avant le `PUT` en attente sur lequel le flux tombe. |
| La référence de source du diagramme d'architecture n'est pas actualisée | faible | patch | `meta.repository.revision` devra viser la révision canonique qui porte le code final, sans changer le diagramme. |

Passe 2 : la preuve de reprise (REST ou WebSocket) suit les anciens envois et l'identité Zigbee stable. La régression bloque l'ancien `PUT` ; un événement alors reçu ne donne pas d'accusé à la commande suivante. Un refus complet ne préserve la confiance que si c'est le résultat rendu au client, pas si la commande a expiré ou été remplacée. Le test de coupure attend un second `PUT` sur un état déjà incertain.

## Design Notes

Traiter remplacement, expiration et fin locale du `PUT` sous le verrou existant, avant que le suivant exploite le cache ; ne pas attendre le réseau sous verrou. Cumuler les champs affectés par les `PUT` non confirmés ; une nouvelle mise en incertitude invalide les preuves de reprise antérieures. Dater la relecture à son lancement et ne l'admettre qu'après la fin des envois concernés. Réutiliser la fraîcheur par ressource ; ne pas créer de second cache. Figer au début du `PUT` si l'attente peut utiliser le cache ; en état incertain, ne l'alimenter qu'avec les événements recevables. Le succès REST reste obligatoire dans les deux voies.

## Verification

- Depuis `composants/hub` : `go test -race ./internal/deconz -count=2` (dont concurrence et régressions), `go vet ./internal/deconz ./internal/integration`.
- [Pile Docker hors ligne](../../../../../docs/exploitation/deploiement.md#tests-de-bout-en-bout) : `tests/parcours.sh` ; les scénarios d'intégration distinguent `409`, `504` et `200` au journal.
- `graphify update .` avec `GRAPHIFY_OUT=docs/graphify`, puis appelants des symboles modifiés ; contrôle Archify selon `_bmad/custom/rules.toml`, comparé à `baseline_revision`. Consigner dans `## Vérification de conception`.

Résultats après fusion avec `main` : `go test -race ./internal/deconz -count=2` et `go vet ./internal/deconz ./internal/integration` réussis avec Go 1.26.12. Sur une copie Git propre en LF et avec les binaires issus du code fusionné, le parcours Docker hors ligne officiel `tests/parcours.sh` passe sans filtre : intégration Go (y compris les régressions deCONZ, `TestBrunoParRoute` et `TestContratUnique`), Bruno 25/25 requêtes et 40/40 assertions, Playwright 14/14. Aucune commande ni mesure sur le Pi.

## Vérification de conception

- Graphify : régénéré après résolution des quatre conflits sur les fichiers dérivés. Contrôles interactifs conservés et `tests/docs/graphify` exclu. Les nouvelles fonctions restent internes à l'adaptateur ; `demarrerPasserelles` reste l'appelant de production hors diff pour son initialisation.
- Archify : aucun écart de conception. Après résolution des chemins du diagramme par rapport à `composants/hub`, 0 → 0 erreur, 7 → 7 arêtes non déclarées (mêmes arêtes), 4 → 4 modules non cartographiés (mêmes modules) entre `bebf2c1ce51216f604b2a43b8b7fdab36ad5aa04` et le code fusionné `398260beb4eda1d726a5c9b1b4805661094e83bf`. La référence de source du diagramme pointe sur ce dernier.
- Modèle : aucune modification du schéma, de la configuration, du contrat public ni du déploiement.
