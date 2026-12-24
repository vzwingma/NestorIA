---
title: "Consulter et piloter toute la maison à distance"
type: feature
ticket: '3'
created: '2026-12-24'
status: built
baseline_revision: 'c74555beffa4381889fa53532693ec456d9a3590'
route: 'full'
route_source: 'auto'
risk: 'high'
review: 'quick'
review_source: 'pinned'
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
followup_review_recommended: false
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/tickets/story-consulter-et-piloter-toute-la-maison-a-distance.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md
  - docs/architecture/adr/0015-api-locale-relayee-a-distance.md
warnings: []
deferred: []
---

<intent-contract>

## Intent

**Traces:** E05-REQ-23, 24, 25, 39, 40, 43, INV-1, INV-3, INV-6, OKR-3

**Problem:** À distance, seule une lumière se commande ; ni état, ni volet, ni groupe.

**Approach:** L'API distante transmet les requêtes de l'API locale au hub (ADR-0015), en trois étapes : A (AWS), B (hub), C (supervision, au retour).

## Boundaries & Constraints

**Always:** INV-1, INV-3, INV-6. Les exigences, cas de vérification et décisions de la fiche et de l'arch-epic s'appliquent tels quels. L'étape A ne touche aucun fichier de `CHEMINS_PUBLICATION` (`.github/workflows/hub.yml`) : le hub du Pi ne redémarre pas.

**Never:** changer les routes locales actuelles ; créer une ressource AWS ou manipuler une clé depuis une session d'agent ; nom, courriel ou identifiant de compte dans le dépôt.

</intent-contract>

## Code Map

- `composants/cloud/internal/{messages,api}` -- messages version 2 et relais.
- `deploy/aws/distant.yaml` -- routes, délais, CORS.
- `composants/hub/internal/distant` -- étape B : lecture des messages, routes ouvertes.

## Tasks & Acceptance

**Execution:**
- [x] `composants/cloud` -- étape A : messages version 2, relais, contrat 2.0.0, tests -- AD-19, AD-21, AD-22.
- [x] `deploy/aws/distant.yaml` -- étape A : `GET`, `POST`, `PUT` sur `/api/v1/{proxy+}` -- AD-19.
- [x] `composants/hub` -- étape B : messages version 2, table des routes ouvertes, `GET /api/v1/maison` -- AD-19, AD-20, AD-22, AD-24.
- [x] `tests`, `docs/hub/api.md` -- étape B : Bruno, intégration, parcours à distance par le faux AWS.
- [ ] `composants/hub` -- étape C : E05-REQ-39 et 40, au retour.


**Acceptance Criteria:**
- Les lignes du tableau « Verification » de la fiche.

## Implementation Notes

- 24/12/2026 : code écrit dans la session principale, sans sous-agent d'implémentation (conception faite dans la même session).
- Un hub de version 1 répond `requete_invalide` à un message de version 2 : rien n'est exécuté, l'API distante traduit en `hub_a_mettre_a_jour`. Entre les étapes A et B, la commande de lumière à distance de la story 1 est donc suspendue aussi.

- Étape B : `docs`, `config/` et les variables ne changent pas ; aucune donnée ne change de forme. Le refus d'une lecture en retard va aux logs, pas au journal : il s'écrirait sur la carte SD toutes les 10 s si une horloge dérivait.
- Étape B : l'application garde ses six lectures en local, pour marcher avec un hub plus ancien.

## Plan Change Log

## Review Triage Log

### 2026-12-24 — Review pass
- Revue commune aux stories 5.3 et 6.3 : voir le plan de la story 6.3. Aucun constat sur `composants/cloud`.

### 2026-12-24 — Review pass (étape B)
- verdicts: 9 findings — high 2, medium 4, low 3, false 0, maybe-false 0
- findings:
  - `[high]` `[patch]` Panique d'une passerelle pendant une commande de groupe : arrêt du hub — rattrapée dans `Diffuser`, le membre est en échec ; test ajouté.
  - `[high]` `[patch]` Reste du traitement distant sans protection — rattrapé dans `traiter`.
  - `[medium]` `[patch]` Chemin non canonique refusé sans ligne de journal — traité comme une route inconnue, 403 et journal.
  - `[low]` `[patch]` Champ `type` absent des erreurs du canal — ajouté.
  - `[low]` `[patch]` Motifs distants absents du contrat — ajoutés à `openapi.yaml`.
  - `[medium]` `[patch]` Commande en retard au journal sans sa demande — type `commande`, capacité et valeur.
  - `[medium]` `[patch]` Message de plus de 6 ko ignoré en silence — limite à 32 ko, au-delà de ce qu'AWS peut produire.
  - `[medium]` `[patch]` Cas de la fiche non testés — lectures comparées au local, alerte, groupe de lumières et de volets en échec, réponse lente.
  - `[low]` `[patch]` `composants/hub/README.md` — story 5.3 et règle d'ouverture d'une route.

## Vérification de conception

- 24/12/2026, étape A : aucun écart de conception nouveau. `composants/hub`, `config/` et le modèle de données ne sont pas touchés, donc état identique avant et après : 0 erreur, 12 arêtes non déclarées, 6 modules non cartographiés (préexistants).
- Graphify : graphe à jour ; aucun appelant hors du diff pour les fonctions modifiées.
- 24/12/2026, étape B : aucun écart nouveau ; 0 erreur, 12 arêtes non déclarées, 6 modules non cartographiés, comme avant. `distant` n'importe pas `api`.
- Diagramme global : nœud « Version web », prévu par AD-18 (conception validée).

## Verification

- `cd composants/cloud && go vet ./... && go test -race ./...` -- réussi.
- `uvx cfn-lint deploy/aws/*.yaml` ; `uvx zizmor` et `actionlint` sur les workflows -- sans remarque.
- `cd composants/app && npm run types && npm test && npm run web` -- 18 tests réussis.
- Playwright contre le hub et les simulateurs lancés à la main (pas de Docker en session) -- 21 parcours réussis.
- Étape B : `cd composants/hub && go vet ./... && go test -race ./...` -- réussi ; 13 parcours à distance par le faux AWS et le vrai binaire du hub -- réussis.

**Non vérifié en étape A :** déploiement réel sur AWS et droits de la pile d'amorçage ; lecture d'un 401 de la passerelle par une page web ; téléphone, 4G et tablette.

## Recette à distance (2026-12-24)

- Déployée (PR 122 et 123) ; hub mis à jour à la main par Portainer, la mise à jour automatique n'ayant pas pris l'image.
- Essai réel par VinZ & Caro : connexion depuis le web et l'application, commandes vues dans Domoticz, changements de Domoticz vus dans NestorIA.
- Journaux de l'API distante sur les premières minutes : 26 lectures et 6 commandes, toutes en 200 ; délai médian 94 ms, p95 693 ms, maximum 700 ms.
- Reste avant `done` : mesure sur 100 commandes et 100 lectures (OKR-3).
