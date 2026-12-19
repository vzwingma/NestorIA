# Déploiement du hub sur le Raspberry Pi

Validé par VinZ & Caro le 19/12/2026. La CI publie sur Docker Hub des images signées ; Portainer (portail sur le NAS, agent sur le Pi) déploie la pile [`deploy/docker-compose.yml`](../deploy/docker-compose.yml), lue directement depuis ce dépôt. Aucun script d'installation : le Pi ne reçoit que des images que la CI a construites, testées et signées.

```
commit sur main ─► CI : tests, contrat, pile e2e sans internet
                 ─► images arm64 + amd64 poussées sur Docker Hub, signées (cosign)
                 ─► empreintes @sha256 écrites dans deploy/docker-compose.yml (commit du bot)
                 ─► Portainer voit le commit ─► redéploie la pile sur le Pi
```

## Images

| Image | Contenu | Étiquettes |
|---|---|---|
| `vzwingmann/nestor-ia-hub` | binaire du hub, distroless, utilisateur non root, sans shell | `0.1.0-<date>-<commit>`, `latest` |
| `vzwingmann/nestor-ia-sim` | simulateur Zigbee2MQTT (équipements `sim_`) | mêmes étiquettes |
| `eclipse-mosquitto` | broker MQTT officiel | version et empreinte épinglées |

Construction : [`hub/Dockerfile`](../hub/Dockerfile) (cibles `hub` et `sim`, contexte = racine du dépôt, code Go et `config/`). La CI ne publie que depuis `main`, après les tests et les parcours ; chaque image est signée par cosign avec l'identité du workflow (signature sans clé, stockée à côté de l'image sur Docker Hub) puis vérifiée avant que son empreinte soit écrite dans la pile.

## Pile

- Trois services : `hub` (conteneur `nestor-ia-hub`), `mosquitto`, `sim`. Le simulateur quitte la pile du Pi en story 1.5 et reste en CI.
- Mosquitto n'écoute que sur le réseau interne de la pile ; seul le hub publie le port 8080 sur le réseau de la maison (INV-2).
- `config/` du dépôt est copiée dans les images par la CI (Portainer Community ne monte pas de chemin du dépôt ; décision du 19/12/2026) : les YAML du dépôt restent la source de vérité et sont signés avec le code. Modifier un YAML sur `main` produit une nouvelle image, déployée comme une version du hub (environ 5 minutes).
- La configuration de Mosquitto est écrite dans la pile (`configs`), sans fichier monté.
- Volume `nestor-ia-donnees` : clé des jetons (créée au premier démarrage) et journal.
- Conteneurs en lecture seule, sans capacité Linux, sans élévation de privilèges.
- Retour arrière : revenir au commit précédent de `deploy/docker-compose.yml` (revert), Portainer redéploie l'empreinte précédente.

## Mise en place (une seule fois)

### 1. Docker Hub et GitHub

1. Docker Hub → Account settings → Personal access tokens : créer un jeton « nestor-ia-ci », droits *Read & Write*, limité si possible aux dépôts `nestor-ia-hub` et `nestor-ia-sim`.
2. GitHub → dépôt → Settings → Secrets and variables → Actions : créer `DOCKERHUB_UTILISATEUR` (nom du compte Docker Hub) et `DOCKERHUB_JETON` (le jeton).
3. Si `main` est protégée, autoriser `github-actions[bot]` à y pousser (le commit des empreintes), ou le signaler : la CI échouera sinon à la dernière étape.

### 2. Portainer

Portail (NAS) → environnement du Pi (agent) → Stacks → Add stack → **Repository** :

| Champ | Valeur |
|---|---|
| Name | `nestor-ia` |
| Repository URL | `https://github.com/vzwingma/NestorIA` |
| Repository reference | `refs/heads/main` |
| Compose path | `deploy/docker-compose.yml` |
| GitOps updates | activé, *Polling* (5 min) ou *Webhook* |
| Environment variables | `NESTOR_IA_HUB_ID=hub-maison` (facultatif) |

La pile ne monte aucun chemin du dépôt : Portainer Community suffit.

### 3. Vérifier

```bash
docker ps --filter name=nestor-ia                              # hub, mosquitto, sim
docker logs nestor-ia-hub | head                               # « hub démarré », kid de la clé
curl -s -o /dev/null -w '%{http_code}\n' http://<ip-du-pi>:8080/api/v1/equipements   # 401 sans jeton
```

Vérifier la signature d'une image (sur un poste avec cosign) :

```bash
cosign verify docker.io/vzwingmann/nestor-ia-hub@sha256:<empreinte> \
  --certificate-identity https://github.com/vzwingma/NestorIA/.github/workflows/hub.yml@refs/heads/main \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

## Exploitation

Émettre un jeton d'appareil (90 jours ; ADR-0005 voie c, en attendant l'appairage E05). L'image n'a pas de shell : dans Portainer, *Console* → commande personnalisée `/nestor-ia-hub jeton emettre --sujet vinz --appareil telephone-vinz`, ou sur le Pi :

```bash
docker exec nestor-ia-hub /nestor-ia-hub jeton emettre --sujet vinz --appareil telephone-vinz
```

Ne collez le jeton ni dans un fichier versionné, ni dans une conversation.

Autres commandes : `/nestor-ia-hub version`, `/nestor-ia-hub id` (nouvel UUID pour la configuration), `/nestor-ia-hub config verifier`.

## Mesurer la latence sans internet (story 1.1)

1. Débrancher le câble internet de la Freebox (le réseau local reste actif).
2. Sur le Pi, avec le dépôt ou seulement [`outils/mesure_latence_hub.py`](../outils/mesure_latence_hub.py) :

```bash
export NESTOR_IA_JETON="$(docker exec nestor-ia-hub /nestor-ia-hub jeton emettre --sujet vinz --appareil mesure-pi)"
python3 outils/mesure_latence_hub.py --host http://127.0.0.1:8080 --runs 100
```

Attendu : 100 confirmations, p95 ≤ 160 ms (OKR-3). Pour comparer avec Domoticz dans les mêmes conditions, lancer aussi la mesure depuis le PC (`--host http://<ip-du-pi>:8080`).

## Tests de bout en bout

La CI démarre la même pile sur un réseau Docker interne, sans sortie vers internet, avec la surcharge [`deploy/docker-compose.e2e.yml`](../deploy/docker-compose.e2e.yml) : un conteneur de tests lance [`tests/parcours.sh`](../tests/parcours.sh) (intégration Go, Bruno, Playwright) contre les images construites par le même Dockerfile. En local :

```bash
docker build -f hub/Dockerfile --target hub -t nestor-ia-hub:e2e . && docker build -f hub/Dockerfile --target sim -t nestor-ia-sim:e2e .
(cd hub && CGO_ENABLED=0 go build -o /tmp/bin-e2e/ ./cmd/nestor-ia-hub \
  && CGO_ENABLED=0 go test -c -o /tmp/bin-e2e/integration.test ./internal/integration)
(cd tests/playwright && npm ci)
NESTOR_IA_BIN_TESTS=/tmp/bin-e2e docker compose -f deploy/docker-compose.yml -f deploy/docker-compose.e2e.yml \
  up --abort-on-container-exit --exit-code-from tests
```
