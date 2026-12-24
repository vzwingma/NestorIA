---
title: "Piloter la maison de l'extérieur, sur téléphone et sur le web"
type: feature
ticket: '3'
created: '2026-12-24'
status: in-progress
baseline_revision: 'c74555beffa4381889fa53532693ec456d9a3590'
route: 'full'
route_source: 'auto'
risk: 'medium'
review: 'quick'
review_source: 'pinned'
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
followup_review_recommended: false
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/tickets/story-piloter-la-maison-de-l-exterieur-sur-telephone-et-sur-le-web.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md
warnings: []
deferred:
  - summary: >-
      AGENTS.md interdit tout accès AWS hors du workflow Hub, alors que le workflow Version web publie le site (AD-18).
    evidence: |-
      Consigne d'agent : à modifier avec l'accord de VinZ & Caro.
    location: >-
      AGENTS.md, section Policy
    severity: low
  - summary: >-
      Changement de chemin et absence de jeton vers un autre appareil sans test automatique.
    evidence: |-
      La version web n'a pas d'accès local avant l'étape C ; contrôle sur téléphone au retour.
    severity: low
---

<intent-contract>

## Intent

**Traces:** E06-REQ-23, 24, 25, 41, 42, 46, INV-1, INV-2, INV-3, INV-6, OKR-3

**Problem:** Hors du Wi-Fi, l'application ne montre que le dernier état connu ; il n'y a pas de version web.

**Approach:** L'application essaie le hub, puis AWS avec le compte Google ; la même application est publiée en version web.

## Boundaries & Constraints

**Always:** INV-1, INV-3, INV-6. Les exigences, cas de vérification et décisions de la fiche et de l'arch-epic s'appliquent tels quels. L'étape A ne touche aucun fichier de `CHEMINS_PUBLICATION` (`.github/workflows/hub.yml`) : le hub du Pi ne redémarre pas.

**Never:** changer les routes locales actuelles ; créer une ressource AWS ou manipuler une clé depuis une session d'agent ; nom, courriel ou identifiant de compte dans le dépôt.

</intent-contract>

## Code Map

- `composants/app/src/domaine/{acces,refus}.ts` -- choix de la voie, rythme, causes, phrases.
- `composants/app/src/donnees/{connexion,distant,navigateur,maison}` -- compte Google, adresses, lectures.
- `composants/app/{public,outils}` -- page, manifeste, préparation de la mise en ligne.
- `deploy/aws/{amorce,distant}.yaml`, `.github/workflows/{web,application}.yml` -- hébergement et publication.
- `tests/playwright/relais.mjs` -- faux Cognito et fausse API distante.

## Tasks & Acceptance

**Execution:**
- [x] `composants/app` -- étape A : accès distant, compte Google, causes affichées, version web, tests -- AD-15 à AD-20.
- [x] `deploy/aws` -- étape A : S3, CloudFront, adresses de retour, renouvellement à usage unique, droits de la CI -- AD-17, AD-18.
- [x] `.github/workflows` -- étape A : publication du site, adresses dans l'APK -- AD-18.
- [x] `tests/playwright` -- étape A : parcours à distance.
- [ ] Étape C, au retour : accès local de la tablette (E06-REQ-42), mesures (OKR-3), contrôles sur téléphone et tablette.


**Acceptance Criteria:**
- Les lignes du tableau « Verification » de la fiche.

## Implementation Notes

- 24/12/2026 : code écrit dans la session principale, sans sous-agent d'implémentation (conception faite dans la même session).
- Les adresses de retour sont calculées dans `distant.yaml` : un déploiement garde l'ancienne valeur d'un paramètre, changer son défaut n'aurait aucun effet.
- CSP en deux parties : en-tête CloudFront commun, et balise `<meta>` posée à la publication pour n'autoriser que l'API et la connexion. Tout mettre dans l'en-tête créerait un cycle CloudFormation (site, client, API).
- `GET /api/v1/maison` n'existe pas encore dans le hub : le relais des tests le compose depuis les routes actuelles. À retirer à l'étape B.
- `expo install` est injoignable depuis la session : versions prises dans `expo/bundledNativeModules.json`.

## Plan Change Log

## Review Triage Log

### 2026-12-24 — Review pass
- verdicts: 22 findings (5.3 et 6.3 ensemble) — high 2, medium 11, low 9, false 0, maybe-false 0
- findings:
  - `[high]` `[patch]` Jeton envoyé avant de reconnaître le hub, au retour à l'écran — chemin oublié en quittant l'écran. Reste, comme prévu par AD-15 : un changement de Wi-Fi application ouverte n'est vu qu'après deux lectures ratées.
  - `[high]` `[patch]` Réponse distante tardive qui bloque l'accès local — une lecture écartée ne change plus rien (`signal`).
  - `[medium]` `[patch]` Lecture écartée qui réécrit l'ancien état — idem.
  - `[medium]` `[patch]` Tests du hub sans ordre — seul le dernier compte.
  - `[medium]` `[patch]` Ancien état affiché au retour sur un chemin — l'écran montre toujours la dernière lecture réussie.
  - `[medium]` `[patch]` Un renouvellement en cours annule la déconnexion — jeté et révoqué ; parcours ajouté.
  - `[medium]` `[patch]` Dernier état réécrit après la déconnexion — même correction que les lectures écartées.
  - `[medium]` `[patch]` Commande retardée par un renouvellement lent — attente bornée à 5 s, puis « rien n'a été envoyé ».
  - `[low]` `[patch]` « On ne sait pas » pour une commande jamais partie — phrase propre.
  - `[low]` `[patch]` « Pas de connexion internet » pour une panne de Cognito — cause « La connexion Google ne répond pas ».
  - `[low]` `[reject]` Android : connexion perdue si le système ferme l'application pendant la page Google — rare ; l'écran de connexion revient, il suffit de recommencer ; le corriger garderait le secret PKCE sur disque.
  - `[medium]` `[patch]` Mot de passe rouvert par l'API Cognito — `ALLOW_CUSTOM_AUTH`, sans fonction associée.
  - `[medium]` `[patch]` Site publié depuis un commit non testé par Hub — `head_sha` du run.
  - `[low]` `[defer]` `AGENTS.md` dit « AWS uniquement par le workflow Hub » — consigne d'agent, laissée à VinZ & Caro.
  - `[medium]` `[patch]` `lenses_ran` vidé par erreur dans cinq autres plans — valeurs rétablies.
  - `[low]` `[defer]` Changement de chemin sans parcours automatique — impossible dans la version web avant l'étape C ; contrôle sur téléphone au retour.
  - `[low]` `[defer]` « Aucun jeton envoyé » à un autre appareil : seule la reconnaissance est testée — même contrôle.
  - `[low]` `[patch]` Renouvellement sans test — parcours Playwright ajouté.
  - `[medium]` `[patch]` Refus d'un script étranger et de l'encadrement non testés — parcours ajouté.
  - `[low]` `[patch]` Plans : section Verification provisoire — remplie.
  - `[low]` `[patch]` Plans : « Vérification de conception » absente — remplie.
  - `[medium]` `[patch]` Commentaire de `web.yml` faux sans le bon commit — corrigé avec lui.

## Vérification de conception

- 24/12/2026, étape A : aucun écart de conception nouveau. `composants/hub`, `config/` et le modèle de données ne sont pas touchés, donc état identique avant et après : 0 erreur, 12 arêtes non déclarées, 6 modules non cartographiés (préexistants).
- Graphify : graphe à jour ; aucun appelant hors du diff pour les fonctions modifiées.
- Diagramme global : nœud « Version web », prévu par AD-18 (conception validée).

## Verification

- `cd composants/cloud && go vet ./... && go test -race ./...` -- réussi.
- `uvx cfn-lint deploy/aws/*.yaml` ; `uvx zizmor` et `actionlint` sur les workflows -- sans remarque.
- `cd composants/app && npm run types && npm test && npm run web` -- 18 tests réussis.
- Playwright contre le hub et les simulateurs lancés à la main (pas de Docker en session) -- 21 parcours réussis.

**Non vérifié en étape A :** déploiement réel sur AWS et droits de la pile d'amorçage ; lecture d'un 401 de la passerelle par une page web ; téléphone, 4G et tablette.

## Recette à distance (2026-12-24)

- Web et application essayés par VinZ & Caro de l'extérieur : connexion Google, commandes et état à jour dans les deux sens avec Domoticz.
- La story reste `in-progress` : étape C au retour (tablette, accès local, mesures).
