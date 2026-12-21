# Déploiement

Source : [docs/exploitation/deploiement.md](https://github.com/vzwingma/NestorIA/blob/main/docs/exploitation/deploiement.md) (validé le 19/12/2026). Opérations courantes : [Exploitation](Exploitation).

La CI publie sur Docker Hub des images **signées** ; Portainer (portail sur le NAS, agent sur le Pi) déploie la pile `deploy/pi/docker-compose.yml` lue depuis la branche **`deploy`**. Aucun script d'installation : le Pi ne reçoit que des images construites, testées et signées par la CI (INV-7).

```mermaid
flowchart LR
  A[commit sur main] --> B[CI : tests, contrat,<br/>pile e2e sans internet]
  B --> C[images arm64 + amd64<br/>sur Docker Hub, signées cosign]
  C --> D[branche deploy :<br/>main + empreintes @sha256]
  D --> E[Portainer détecte le commit<br/>et redéploie sur le Pi]
```

Une modification sur `main` (y compris un YAML de `config/`) arrive sur le Pi en environ 5 minutes.

## Images

| Image | Contenu |
|---|---|
| `vzwingmann/nestor-ia-hub` | binaire du hub, distroless, non root, sans shell ; `/config` (la maison) seulement |
| `vzwingmann/nestor-ia-sim` | simulateurs de test : Zigbee2MQTT (`sim_`) et faux deCONZ (`nestor-ia-sim deconz`) |
| `nestor-ia-hub-tests` | image de test (maison simulée en `/config-tests`), **jamais publiée** |
| `eclipse-mosquitto` | broker MQTT officiel (pile de tests seulement jusqu'à E04) |

Étiquettes : `0.1.0-<date>-<commit>` et `latest`. Dockerfile : `composants/hub/Dockerfile` (cibles `hub`, `hub-tests`, `sim`). Chaque image est signée par cosign (signature sans clé, identité du workflow) puis vérifiée avant d'écrire son empreinte dans la pile.

## La pile du Pi

- Un seul service jusqu'à la bascule Zigbee2MQTT : `hub` (conteneur `nestor-ia-hub`).
- Le hub pilote les équipements par **deCONZ**, installé à part sur le Pi : `NESTOR_IA_DECONZ_URL` (fixée à `http://192.168.1.83:9102`), flux d'événements sur le port WebSocket annoncé (9143), clé `NESTOR_IA_DECONZ_CLE`. Il ne fait que lire et commander l'état des lumières et prises. Sans clé, le hub refuse de démarrer.
- Seul le hub publie le port **8080** sur le réseau de la maison (INV-2).
- `config/` est copiée dans l'image par la CI (Portainer Community ne monte aucun chemin du dépôt).
- Volume `nestor-ia-donnees` : clé des jetons (créée au premier démarrage) et journal.
- Conteneurs en lecture seule, sans capacité Linux, sans élévation de privilèges.
- La branche `deploy` n'est écrite que par la CI (jamais de push forcé ni de modification manuelle).
- **Retour arrière** : revert du changement fautif sur `main` (par PR) ; la publication suivante reconstruit, signe et redéploie.

## Mise en place (une seule fois)

### 1. Docker Hub et GitHub

1. Docker Hub : jeton « nestor-ia-ci » (*Read & Write*, limité aux dépôts `nestor-ia-hub` et `nestor-ia-sim`).
2. Secrets Actions du dépôt : `DOCKERHUB_UTILISATEUR`, `DOCKERHUB_JETON`.
3. Clé de déploiement SSH (ed25519) avec écriture autorisée, secret `DEPLOY_CLE_SSH` ; supprimer ensuite les fichiers de clé du poste.
4. Ruleset sur la branche `deploy` : restreindre création, mise à jour, suppression, bloquer les push forcés ; seule la *Deploy key* est autorisée à contourner.

### 2. Portainer

Environnement du Pi → Stacks → Add stack → **Repository** :

| Champ | Valeur |
|---|---|
| Name | `nestor-ia` |
| Repository URL | `https://github.com/vzwingma/NestorIA` |
| Repository reference | `refs/heads/deploy` |
| Compose path | `deploy/pi/docker-compose.yml` |
| GitOps updates | activé (polling 5 min ou webhook) |
| Variables | `NESTOR_IA_DECONZ_CLE` (obligatoire) ; `NESTOR_IA_DECONZ_URL`, `NESTOR_IA_HUB_ID=hub-maison` (facultatives) |

### 3. Clé API deCONZ du hub (étape humaine)

Le hub a sa propre clé, distincte de celle de Domoticz, pour être révoqué seul.

1. Phoscon → *Settings* → *Gateway* → *Advanced* → **Authenticate app** (60 s).
2. Pendant ces 60 s : `curl -s -X POST http://192.168.1.83:9102/api -d '{"devicetype":"nestor-ia-hub"}'` → renvoie la clé.
3. La déclarer dans Portainer (`NESTOR_IA_DECONZ_CLE`) puis *Update the stack*. Ne jamais la coller dans un fichier versionné ni une conversation (le hub la masque par `***`).
4. Révocation : Phoscon → *Gateway* → *Advanced* → supprimer l'application `nestor-ia-hub`.

### 4. Vérifier

```bash
docker ps --filter name=nestor-ia                       # nestor-ia-hub seul
docker logs nestor-ia-hub | head                        # « hub démarré », « connecté au flux deCONZ »
curl -s -o /dev/null -w '%{http_code}\n' http://<ip-du-pi>:8080/api/v1/equipements   # 401 sans jeton
```

Vérifier la signature d'une image :

```bash
cosign verify docker.io/vzwingmann/nestor-ia-hub@sha256:<empreinte> \
  --certificate-identity https://github.com/vzwingma/NestorIA/.github/workflows/hub.yml@refs/heads/main \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

## Tests de bout en bout

La CI démarre la même pile sur un réseau Docker **sans sortie vers internet** (`deploy/pi/docker-compose.e2e.yml`) : image de test, Mosquitto, simulateur Zigbee2MQTT et faux deCONZ. Un conteneur lance `tests/parcours.sh` (intégration Go, Bruno, Playwright) contre les images construites ; le script échoue volontairement si internet est joignable. Les tests échouent aussi si le faux deCONZ reçoit autre chose qu'un `GET` ou un `PUT /lights/<id>/state`. Commandes locales : voir [la documentation du dépôt](https://github.com/vzwingma/NestorIA/blob/main/docs/exploitation/deploiement.md#tests-de-bout-en-bout).
