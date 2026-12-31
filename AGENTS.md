<!-- bmad:context -->
<!-- Verified 2026-12-19 against 0d47f5f. Managed by bmad-project-context; edits inside this block are replaced on refresh. Keep anything you want preserved outside the markers. -->

## NestorIA

Application domotique familiale qui remplace Domoticz : un hub local en Go (`composants/hub/`) pilote la maison sans internet, déployé en images Docker sur le Raspberry Pi par Portainer. Projet personnel construit avec la méthode BMAD : planification dans `_bmad-output/initiative-nestor-ia/` (PRD, epics, stories, plans de build), architecture et ADR dans `docs/`.

## Policy

- Ne codez jamais une story avant que VinZ & Caro aient validé sa conception (API, modèle de données, déploiement) : produisez d'abord l'arch-epic avec Winston (`bmad-agent-architect`), documenté, puis construisez avec `bmad-build`.
- Quand le périmètre ou la conception d'une story change en cours de route, faites un REPLAN avec Sofia (`bmad-agent-po`) pour mettre à jour la fiche de la story ; ne corrigez pas seulement le plan de build.
- Ne poussez jamais sur `main` : une branche et une PR par changement.
- Aucun script `.sh` d'installation ni service systemd : le hub se déploie uniquement par les images Docker Hub et la pile `deploy/pi/docker-compose.yml` (Portainer Community, sans montage depuis le dépôt) ; AWS uniquement par le workflow Hub à partir de `deploy/aws/`.
- Depuis une session d'agent, ne créez aucune ressource AWS et ne manipulez aucune clé.
- Corrigez toute violation SonarQube Cloud, sauf la complexité (S3776, S1541) et `_bmad*/`, déjà exclues dans `sonar-project.properties`.
- Épinglez chaque action GitHub par SHA, avec la version en commentaire.

## Where things are

- Règles de développement du hub (une route = OpenAPI + Bruno + test d'intégration + Playwright ; tests de parité dzVents) : `composants/hub/README.md`.
- Modèle de données et valeurs possibles : `docs/hub/modele-donnees.md` ; API : `docs/hub/api.md` ; règles de déploiement et e2e : `docs/exploitation/deploiement.md`.
- Modes d'emploi pour VinZ & Caro (mise en place, exploitation, obsolescence) : uniquement dans le wiki (`../NestorIA.wiki`, ou `git clone https://github.com/vzwingma/NestorIA.wiki.git`) ; mettez-les à jour là, sans copie dans `docs/`. Une session cloud peut lire le wiki mais pas y pousser : préparez le commit et demandez à VinZ de le pousser.
- Pièces et équipements de la maison : `config/*.yaml`, source de vérité copiée dans les images ; un changement de config = une nouvelle image via la CI.
- Story en cours : `_bmad-output/initiative-nestor-ia/tickets/<epic>/tickets/story-<slug>.md` et son `-plan.md`.
- Skills d'agent du projet (Claude Code) : `.claude/skills/` ; Archify (`archify`, `archify-pr`, diagrammes HTML interactifs) suivi par `skills-lock.json`, mis à jour par `npx skills update` ; Graphify (graphe de connaissance du code, `/graphify .` puis `graphify update .`, avec la variable d'environnement `GRAPHIFY_OUT=docs/graphify` : le graphe est dans `docs/graphify/`, pas dans `graphify-out/`) installé par `uv tool install graphifyy` puis `graphify install --project --platform claude`, qui gère aussi `.claude/settings.json`, `.claude/CLAUDE.md` et la section graphify de `CLAUDE.md`.

## Running and verifying

- L'API distante est un second module Go, `composants/cloud/` : mêmes commandes depuis ce dossier ; il n'importe pas `composants/hub/internal`.
- L'application Android est dans `composants/app/` (Expo) : `npm ci`, `npm run api` après tout changement d'`openapi.yaml`, `npm run types`, `npm test`, `npm run web` ; voir `composants/app/README.md`. Ses parcours Playwright tournent contre sa version web.
- Lancez les commandes Go depuis `composants/hub/` (le module est `composants/hub/go.mod`, pas la racine), avec Go 1.27.x : la CI prend la version de l'image `golang` du `Dockerfile`.
- Après une modification de `config/`, lancez `go run ./cmd/nestor-ia-hub config verifier --config ../../config` depuis `composants/hub/` ; la CI le fait aussi.
- Les parcours de bout en bout ne tournent que dans la pile Docker sans internet : suivez `docs/exploitation/deploiement.md#tests-de-bout-en-bout` ; `tests/parcours.sh` échoue volontairement si internet est joignable.
- BMAD : recréez `_bmad/custom/config.user.toml` (ignoré par git) avec `[core]` puis `active_initiative = "initiative-nestor-ia"` au début de chaque session.
- BMAD : lancez les scripts de la méthode par `uv run _bmad/method/scripts/tickets.py --project-root .` (de même `spec_lint.py`), pas avec `python` directement.

## Conventions that differ from defaults

- Écrivez docs, commentaires, messages de commit et identifiants du domaine en français (`equipements`, `capacite`, `commandes`).
- Identifiez pièces, équipements et groupes par UUID, avec un alias facultatif ; jamais par nom ni slug.
- Nommage : `NestorIA` quand la casse compte, `nestor-ia` en minuscules (images, conteneurs, volumes, dossiers), `NESTOR_IA_*` pour les variables ; jamais `nestoria`. Détail : `README.md#nommage`.

## Known pitfalls

- L'espace Docker Hub est `vzwingmann` (deux n), pas `vzwingma` comme GitHub.
- Une story livrée reste au statut `built` tant que personne ne la passe à `done` : mettez à jour le plan après le déploiement vérifié.

<!-- /bmad:context -->

## Diagrammes et analyse de code

- Pour les agents : `docs/.archify/architecture-globale/candidate.json` (vue d'ensemble cible, à garder alignée sur le §4 de `docs/architecture/architecture.md`), `docs/.archify/architecture-hub/candidate.json` (architecture du hub), `docs/.archify/liaison-tydom/candidate.json` (hub et relais Tydom : processus et conteneur), `docs/.archify/erd-modele/candidate.json` (modèle de données) et `docs/.archify/analyse-code/analysis/{module-graph,findings,overview}.json` (dépendances, observations). Chemins fixes, sans date : les HTML sont pour l'humain.
- Régénérez dans ces mêmes dossiers, sans créer de dossier daté : `finalize … --out-dir docs/.archify/<dossier>/review` (preuves ignorées par git), et `code-analysis prepare composants/hub --language go --out docs/.archify/analyse-code` (Go dans le PATH ; `GOTMPDIR` et `GOCACHE` hors du profil si Defender bloque). Mettez à jour `meta.repository.revision` du diagramme d'architecture quand le code change.
- Le HTML du hub se génère depuis une vue allégée, car Archify ne sait plus placer plus de 64 liens : `jq -f docs/.archify/architecture-hub/vue.jq docs/.archify/architecture-hub/candidate.json > docs/.archify/architecture-hub/vue.json`, puis `finalize architecture` sur `vue.json`. Modifiez toujours `candidate.json`, qui sert au contrôle d'écart.
- Publication : après chaque modification d'un HTML Archify ou Graphify (`docs/.archify/**/*.html`, `docs/graphify/graph.html`), lancez `powershell -NoProfile -ExecutionPolicy Bypass -File outils/publier-pages.ps1` pour publier sur GitHub Pages (branche `gh-pages`) et mettre à jour la page Diagrammes du wiki (`../NestorIA.wiki`). Si votre environnement n'autorise pas le push ou l'accès au wiki, ne contournez pas : demandez à VinZ de le lancer. `-SansPush` prépare les commits sans rien pousser. Dans la réponse, dites si la publication a été faite ou reste à faire.

## Vérification de conception dans les stories

- Règles BMAD de l'équipe : `_bmad/custom/rules.toml`. Elles s'appliquent à `bmad-build`, `bmad-build-auto`, `bmad-code-review` (faits persistants + étape de revue « Écart de conception ») et aux agents `bmad-agent-dev` et `bmad-agent-architect` (faits persistants).
- À chaque story, l'étape de revue lance Graphify (`graphify update .`, appelants des symboles modifiés) et Archify : `node .claude/skills/archify/bin/archify.mjs code-analysis check composants/hub --language go --ir docs/.archify/architecture-hub/candidate.json --fail-on error --out <dossier temporaire> --json`, comparé à la révision de base du plan. Le résultat va dans la section `## Vérification de conception` du plan de build.
- Un écart nouveau (arête non déclarée, module non cartographié, écart avec `docs/.archify/erd-modele/candidate.json`) est un delta de conception : REPLAN avec Sofia et validation de VinZ & Caro avant de toucher au diagramme. Au 2026-12-31, l'état de base ne compte aucune arête non déclarée et 7 modules non cartographiés (`cmd/nestor-ia-hub`, `simulateur` et cinq paquets `faux`).
- Vérifier la configuration : `uv run _bmad/scripts/resolve_customization.py --skill <dossier du skill> --project-root . --check`.
