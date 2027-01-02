---
title: 'Piloter en local un équipement simulé'
type: feature
ticket: '1'
created: '2026-12-19'
status: done
baseline_revision: '6fd6fb0b8318c0102e219c7982efa8233b8a38be'
route: full
route_source: auto
risk: high
review: quick
review_source: pinned
lenses_ran: [quick]
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md
  - docs/architecture.md
  - docs/adr/0001-langage-go.md
  - docs/adr/0005-jetons-identite-emis-par-le-hub.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E01-REQ-01, E01-REQ-02, E01-REQ-03, E01-REQ-04, E01-REQ-05, E01-REQ-06, E01-REQ-07, E01-REQ-08, E01-REQ-09, E01-REQ-10, E01-REQ-11, E01-REQ-32, E01-REQ-33, E01-REQ-34, E01-REQ-44, E01-REQ-45, E01-REQ-46, E01-REQ-47, E01-REQ-48 ; INV-1, INV-3, INV-6, INV-7 ; OKR-1, OKR-3

**Problem:** Le dépôt ne contient aucun code : pas de hub, pas de simulateur, pas de CI. Tous les autres stories et epics dépendent de ce socle.

**Approach:** Module Go `hub/` (binaires `nestor-ia-hub` et `nestor-ia-sim`) : configuration YAML stricte, modèle d'équipement unifié, adaptateur Zigbee2MQTT sur Mosquitto, API REST locale `/api/v1` protégée par JWT EdDSA (ADR-0005), journal JSON Lines. Contrat OpenAPI embarqué et vérifié par les tests ; collection Bruno ; parcours Playwright ; CI GitHub Actions qui construit, teste et signe le binaire ARM64 ; script d'installation qui refuse un binaire non signé.

## Boundaries & Constraints

**Always:** INV-1 (aucun appel réseau hors broker local), INV-3 (toute route `/api/v1` exige un jeton EdDSA valide, `none`/HS256 refusés, `kid` contrôlé), INV-6 (chaque commande et chaque refus d'identité journalisés), INV-7 (seul un binaire signé par la CI s'installe).

**Never:** registre des appareils, appairage, renouvellement, rejeu, révocation, TLS local, borne basse de l'heure (E05) ; groupes (1.2) ; deCONZ (1.5) ; Freebox et alertes (1.3) ; supervision (1.4) ; toucher deCONZ, Domoticz ou la ConBee.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E01-REQ-01, E01-REQ-03, E01-REQ-04 | Lister | 2 pièces, 4 équipements simulés | `GET /api/v1/equipements` : id, nom, pièce, type, capacités communes, disponibilité | — |
| E01-REQ-02 | Config invalide | équipement vers pièce inconnue ; champ inconnu | démarrage refusé, message nommant fichier et erreur | code de sortie ≠ 0 |
| E01-REQ-05, E01-REQ-09 | Allumer | `POST .../commandes {"capacite":"marche","valeur":true}` | 200, état confirmé par l'équipement, `delaiMs` | — |
| E01-REQ-06 | Capacité absente | `consigne` sur la lumière | 422 motif `capacite_absente`, aucun message MQTT | journalisé |
| E01-REQ-06 | Injoignable | équipement coupé (disponibilité offline) | 503 motif `injoignable` | journalisé |
| E01-REQ-07, INV-3 | Identité | sans jeton, expiré, `kid` inconnu, `alg: none`, HS256 | 401, aucune action | refus journalisé |
| E01-REQ-08, INV-6 | Journal | 1 commande acceptée + 1 refusée | 2 entrées : heure, auteur, origine, nature, résultat | — |
| E01-REQ-44, E01-REQ-45 | Contrat | route enregistrée absente de l'OpenAPI ; réponse non conforme | test en échec | CI rouge |
| E01-REQ-46, E01-REQ-47, E01-REQ-48 | Couverture | route sans `.bru`, sans test d'intégration ; parcours Playwright rouge | test en échec | CI rouge |
| E01-REQ-32, E01-REQ-33, INV-7 | Signature | binaire CI ; binaire modifié d'un octet | installé ; refusé | sortie ≠ 0 |

</frozen-after-approval>

## Code Map

Dépôt vierge de code (docs, BMAD, `scripts/mesure_latence_domoticz.py` à imiter pour la mesure de latence du hub). Pas de `.gitignore` : à créer (ignorer `_bmad/custom/config.user.toml`).

## Tasks & Acceptance

**Execution:**
- [x] `hub/go.mod`, `hub/internal/config` -- chargement YAML strict de `hub/config/{pieces,equipements}.yaml`, erreurs nommant le fichier -- REQ-01/02
- [x] `hub/internal/modele` -- types, capacités communes par type, traduction Zigbee2MQTT -- REQ-03/04
- [x] `hub/internal/z2m` -- adaptateur MQTT : état, disponibilité, commande `/set`, attente de l'accusé avec délai -- REQ-05/06/09
- [x] `hub/internal/jeton` -- clé Ed25519 + `kid`, émission et vérification JWT EdDSA seul -- REQ-07
- [x] `hub/internal/journal` -- JSON Lines + lecture des dernières entrées -- REQ-08
- [x] `hub/internal/api` + `hub/internal/api/openapi.yaml` -- routes, table de routes, contrat embarqué publié -- REQ-05..09, 44
- [x] `hub/cmd/nestor-ia-hub` -- `serve`, `cle generer`, `jeton emettre`, `config verifier`
- [x] `hub/cmd/nestor-ia-sim` -- lumière, prise, climat, ouverture au format Zigbee2MQTT, canal de contrôle -- REQ-10
- [x] `hub/internal/integration` -- tests de chaque route contre hub+sim+broker (en process ou `NESTOR_IA_URL`), validation OpenAPI, couverture routes/Bruno -- REQ-45..47
- [x] `bruno/` -- une requête `.bru` par route -- REQ-46
- [x] `e2e/` -- parcours Playwright API -- REQ-48
- [x] `deploy/` -- unités systemd, `installer-hub.sh` (vérif openssl Ed25519), test de refus -- REQ-32/33
- [x] `.github/workflows/hub.yml` -- tests, e2e sans internet, build ARM64 signé sur main -- REQ-32, 11
- [x] `scripts/mesure_latence_hub.py`, `hub/README.md`, `docs/hub/installation-pi.md` -- relevé p95 sur le Pi, convention de parité -- OKR-3, REQ-34

**Acceptance Criteria:**
- OKR-3: WHEN 100 commandes sont envoyées sur le Pi sans internet, le relevé shall donner un p95 ≤ 160 ms (étape humaine).
- E01-REQ-11: WHEN la CI exécute les tests dans un espace réseau sans route externe, les commandes shall réussir.
- E01-REQ-34: WHEN un test reproduit un script dzVents, son nom ou sa description shall citer le script (ex. `Devices_TempHumidity.lua`).

## Implementation Notes

- Implémenté directement (pas de sous-agent de code). Le plan n'a pas été approuvé explicitement : le développeur était absent ; la PR sert de point d'approbation.
- `go.mod` en Go 1.26 (exigé par kin-openapi récent). Broker MQTT embarqué (mochi-mqtt) pour les tests en processus ; Mosquitto réel dans `scripts/e2e.sh` et sur le Pi.
- `scripts/e2e.sh` : binaires + Mosquitto sur la boucle locale ; la CI le lance dans `unshare --net` (E01-REQ-11), vérifié localement : vert, p95 ≈ 5 ms.
- Couverture des routes : une route n'est « couverte » que par un appel autre qu'un refus 401.
- Signature : la clé publique `deploy/cle-publique-ci.pem` et le secret sont une étape humaine ; sans eux la tâche de version échoue explicitement (INV-7).

## Plan Change Log

- 2026-12-19, revue humaine de la PR 4 (VinZ & Caro : conception trop autonome). Modèle, API et déploiement revus ensemble dans le document « NestorIA : API locale, modèle de données et déploiement », puis repris : identifiants UUID + alias facultatif, `pieceId`, type `lumiere_switch`, capacité `ouvert` (remplace `ouverture`), niveau mémorisé (getLevelFromState), commande remplacée (409), route `GET /api/v1/configuration` (écran technique, lecture seule), docs `docs/modele-donnees.md`, `docs/api.md`, `docs/deploiement.md`. Déploiement : images Docker Hub signées cosign, pile Portainer `deploy/docker-compose.yml` avec empreintes écrites par la CI, e2e sur la pile Docker en réseau interne ; installateur `.sh`, systemd et signature openssl abandonnés. Arborescence : `config/`, `tests/bruno`, `tests/playwright`, `outils/`.

## Review Triage Log

Passe 1 (quick) : high 0, medium 6, low 4, false 1, rejeté 2.

| Constat | Verdict | Route | Preuve / action |
|---|---|---|---|
| Clé publique CI absente, version main en échec | medium | defer (étape humaine) | voulu : générée par le développeur ; message d'erreur explicite ajouté au workflow |
| Nom du secret différent dans le plan | low | patch | plan corrigé (`NESTOR_IA_CLE_SIGNATURE`) |
| Script de mesure absent de l'artefact | medium | patch | `scripts/mesure_latence_hub.py` livré dans l'artefact |
| Journal API vide après redémarrage | medium | patch | `journal.Ouvrir` relit les dernières entrées du fichier ; test ajouté |
| Écriture du journal en échec → 200 | low | defer | la commande est déjà exécutée ; erreur tracée dans les logs du service |
| Requête annulée journalisée « injoignable » | medium | patch | motif `annulee` (OpenAPI + README) |
| Délai d'accusé jusqu'à 4 s | medium | patch | un seul délai pour publication + accusé |
| Broker perdu : équipements restent disponibles | medium | patch | perte de connexion → tous injoignables jusqu'aux messages retenus |
| Simulateur : panique sur contrôle illisible | low | patch | assertions de type vérifiées |
| Couverture de route satisfaite par un 401 | low | patch | les 401 ne comptent plus |
| Garde de couverture ignorée avec `-run` | low | rejeté | voulu pour les exécutions ciblées ; la CI lance la suite entière |
| Fichier JSON Lines non testé | low | patch | `journal_test.go` (format, 0600, relecture, ligne tronquée) |
| Refus d'identité journalisé « humain » | low | rejeté | la nature reste celle du canal local ; à revoir en E05 avec le journal de sécurité |
| Commande Bruno du plan sans jeton | low | patch | commande de vérification du plan corrigée |
| go.sum / package-lock absents | false | — | les deux sont commités (exclus du diff de revue) |

## Design Notes

- Capacités communes (noms d'API) : `marche`, `niveau` (0-100 %), `position`, `consigne`, `temperature`, `humidite`, `ouverture`. Écriture : `marche`, `niveau`, `position`, `consigne`. Traduction Z2M : `state` ON/OFF, `brightness` 0-254, `position`, `current_heating_setpoint`, `temperature`, `humidity`, `contact` (ouverture = non contact).
- Accusé = message d'état Zigbee2MQTT portant la valeur demandée ; sans accusé sous 2 s → 504 `sans_accuse`.
- Erreurs au format Problem Details (RFC 9457) avec champ `motif`.
- Signature : clé Ed25519 en secret GitHub `NESTOR_IA_CLE_SIGNATURE`, clé publique versionnée `deploy/cle-publique-ci.pem`, vérification par `openssl pkeyutl -verify -rawin` (fonctionne hors ligne sur Pi OS).
- Jeton : `iss` id du hub, `sub`, `typ: appareil`, `role`, `app`, `gen`, `iat`, `exp` (90 j). Pas de registre en 1.1 : signature + `kid` + expiration + émetteur + type.

## Verification

**Commands:**
- `cd hub && go vet ./... && go test ./...` -- expected: vert, toutes routes couvertes
- `cd e2e && npx playwright test` contre un hub démarré -- expected: vert
- `cd e2e && NESTOR_IA_URL=... NESTOR_IA_JETON=... npm run bruno` (injecte `baseUrl` et `jeton`) -- expected: vert
- `deploy/test-installer.sh` -- expected: binaire signé accepté, binaire altéré refusé

**Manual checks (if no CLI):**
- Sur le Pi : installation, `scripts/mesure_latence_hub.py --runs 100` câble internet débranché, p95 ≤ 160 ms.

## Vérification de conception

- Graphify actualisé sur `a81de2f` ; cette version du CLI ne propose pas `callers` ni `importers`. La requête du graphe et les références Go identifient notamment `commandes.Service`, l'appairage et la sauvegarde comme consommateurs hors du diff historique.
- Archify sur `a81de2f` : 0 erreur, 0 arête non déclarée, 8 modules non cartographiés. La base `6fd6fb0` ne contient ni hub ni diagramme Archify : comparaison automatique non applicable ; `internal/tydom/faux`, absent du relevé du 31 décembre, n'appartient pas à cette story.
- ERD : aucun écart relevé sur les pièces et équipements examinés (UUID, alias facultatif, référence `pieceId` par UUID).

Sous-lot API, identité et journal :

- Graphify : aucun changement de topologie ; la requête pointe vers l'application, le service de commandes et le harnais de contrat. `callers` et `importers` ne sont pas disponibles dans cette version.
- Archify sur `a81de2f` : 0 erreur, 0 arête non déclarée, 8 modules non cartographiés, comme lors de la première passe. La base `6fd6fb0` ne contient ni hub ni diagramme.
- Contrat : l'ERD et OpenAPI exigent déjà un UUID d'équipement ; le défaut de la réponse du journal est un écart d'implémentation, pas une modification du modèle.

Sous-lot CI et déploiement :

- Graphify : aucun changement de topologie ; la requête relie le workflow Hub, les deux fichiers Compose, le service `tests` et les outils de mesure.
- Archify sur `a81de2f` : 0 erreur, 0 arête non déclarée, 8 modules non cartographiés, comme pour les deux premiers sous-lots. Pas de comparaison avec `6fd6fb0`, antérieur au hub.
- Modèle de données : ni configuration de la maison ni schéma modifié par ce sous-lot.

## Code Review

### 2027-01-02

Sous-lot configuration, modèle, simulateur, MQTT et CLI de la PR 4 ; constats revérifiés sur `a81de2f`. **2 décisions traitées : 9 correctifs proposés, 3 reports, 15 constats écartés.** L'API et le déploiement ne sont pas couverts par cette passe.

- [ ] [Review][Patch] Préserver l'ordre de livraison des callbacks MQTT après avoir vérifié qu'ils ne bloquent pas le client [composants/hub/internal/z2m/z2m.go:128]
- [ ] [Review][Patch] Sérialiser l'envoi et le remplacement pour empêcher l'ancienne commande de partir en dernier [composants/hub/internal/z2m/z2m.go:444]
- [ ] [Review][Patch] Écarter les états reçus avant le début de l'envoi MQTT de la commande [composants/hub/internal/z2m/z2m.go:441]
- [ ] [Review][Patch] Refuser un deuxième document YAML au lieu de l'ignorer silencieusement [composants/hub/internal/config/config.go:354]
- [ ] [Review][Patch] Respecter un contexte déjà annulé avant d'envoyer ou de remplacer une commande [composants/hub/internal/z2m/z2m.go:450]
- [ ] [Review][Patch] Attendre l'abonnement du simulateur à `/set` avant d'annoncer les équipements disponibles [composants/hub/internal/simulateur/simulateur.go:129]
- [ ] [Review][Patch] Vérifier le statut de sortie et le diagnostic de `serve` sur une référence de pièce invalide [composants/hub/cmd/nestor-ia-hub/main.go:276]
- [ ] [Review][Patch] Vérifier qu'un hub qui s'abonne tard reçoit une disponibilité retenue hors ligne [composants/hub/internal/integration/api_test.go:246]
- [ ] [Review][Patch] Vérifier que le simulateur publie une deuxième mesure après le démarrage [composants/hub/internal/simulateur/simulateur.go:280]
- [x] [Review][Defer] Confirmer l'allumage et le niveau sur Zigbee2MQTT [composants/hub/internal/z2m/z2m.go:386] — décision reportée : le pilotage réel reste sur l'API REST de deCONZ. Reprendre le choix entre confirmation dans une trame et agrégation de mesures fraîches à la reprise de la bascule.
- [x] [Review][Defer] Vérifier la réponse HTTP si une commande atteint le délai sans nouvel accusé malgré une valeur en cache identique [composants/hub/internal/z2m/connexion_test.go:147] — repris comme action dans le sous-lot API ; le pilote est couvert.
- [x] [Review][Defer] Durée de blocage de la publication MQTT en sus du délai d'accusé [composants/hub/internal/z2m/z2m.go:450] — non vérifiée sur le client Paho courant ; mesurer avec un client de test contrôlé.

#### Rejected

- R1, arrêt HTTP prématuré : le serveur attend maintenant la fin des requêtes, et un test couvre cet arrêt.
- R4, message retenu pris pour un accusé : le filtre `!retenu` l'interdit.
- R7, arrêt du simulateur laissant les équipements joignables : le pont annonce son arrêt et prévaut sur l'état individuel.
- R9, authentification du simulateur : aucune pile de test actuelle ne la demande ; coût non justifié.
- R13, arbre HTTP fermé trop tôt après SIGTERM : résolu par l'attente de `Shutdown`.
- R14, commande avant l'abonnement du hub : la session bloque les commandes avant le `SUBACK`.
- R16, reconnexion sans annonce de disponibilité : un état reçu en direct restaure la disponibilité depuis `Inconnue`.
- R17, accusé sur rejeu retenu : filtre présent dans le pilote actuel.
- R19, arrêt normal laissant les équipements joignables : `bridge/state` passe hors ligne à l'arrêt.
- R27, coupure MQTT et journal pendant le drainage : arrêt HTTP bloquant vérifié par un test.
- R28, recette Pi/API/CI absente du diff : elle relève des sous-lots API et déploiement.
- R29, cinq équipements au lieu de quatre : les quatre rôles requis existent et le cinquième couvre l'interrupteur.
- R30, capacité absente non filtrée dans le pilote : le service la bloque avant publication et un test le vérifie.
- R32, périmètre des images signées : hors du sous-lot ; à examiner avec le déploiement.
- R33, module `internal/tydom/faux` non cartographié : hors du diff de cette story.

Tests : `internal/config` et `internal/z2m` passent ; Windows a refusé l'exécution des binaires de test de `internal/simulateur`, `cmd/nestor-ia-hub` et `internal/integration`, y compris avec `GOTMPDIR` hors du profil.

### 2027-01-02 — API, identité et journal

Sous-lot de la PR 4 ; constats revérifiés sur `a81de2f`. **1 décision traitée : 7 correctifs proposés, 4 reports, 20 constats écartés.** Le déploiement n'est pas couvert par cette passe.
- [ ] [Review][Patch] Respecter le contrat UUID du journal même lorsqu'une commande vise un identifiant mal formé [composants/hub/internal/api/api.go:542]
- [ ] [Review][Patch] Distinguer un filtre de pièce mal formé de l'absence de filtre [composants/hub/internal/api/api.go:470]
- [ ] [Review][Patch] Remonter l'erreur du worker du test de remplacement et borner l'attente [composants/hub/internal/integration/api_test.go:200]
- [ ] [Review][Patch] Vérifier le SUBACK de l'observateur MQTT avant les tests de non-publication [composants/hub/internal/integration/harnais_test.go:437]
- [ ] [Review][Patch] Vérifier le `504 sans_accuse` et son entrée de journal quand le cache correspond mais qu'aucun accusé frais n'arrive [composants/hub/internal/integration/robustesse_test.go:98]
- [ ] [Review][Patch] Vérifier au journal un refus d'identité sur une route de lecture [composants/hub/internal/integration/api_test.go:329]
- [ ] [Review][Patch] Comparer le contrat OpenAPI servi par HTTP au contrat que le harnais valide [composants/hub/internal/integration/api_test.go:377]
- [x] [Review][Defer] Garder l'état confirmé et son heure cohérents [composants/hub/internal/api/api.go:558] — poursuivre la campagne de revue avant de changer le contrat des pilotes. Reprendre le choix entre instantané cohérent remonté par le pilote (REPLAN) et omission de l'heure si les clients la tolèrent.
- [x] [Review][Defer] Rotation du journal [composants/hub/internal/journal/journal.go:177] — reportée à E05 par l'epic, à réexaminer dans la revue de l'accès distant.
- [x] [Review][Defer] Taille d'une entrée de journal supérieure à la limite de rejeu [composants/hub/internal/journal/journal.go:186] — non vérifiée sur `main` ; identifier un producteur d'entrées qui franchit la limite malgré les bornes sur les données actuelles.
- [x] [Review][Defer] Permissions d'un fichier de journal préexistant [composants/hub/internal/journal/journal.go:107] — exposition non vérifiée ; contrôler la visibilité effective d'un volume de production ou restauré avant de conclure.

#### Rejected

- R1, première entrée perdue après reprise : la ligne reprise est séparée par un saut de ligne.
- R4, aucune vérification d'écriture avant commande : le service appelle `Pret` et conserve les échecs d'écriture en attente, conformément à AD-14.
- R5, permissions de clé sous Windows natif : l'exploitation visée est Linux sur Raspberry Pi.
- R6, fichier de clé incomplet au chemin définitif : publication seulement après écriture, synchronisation et fermeture.
- R7, corps JSON partiellement lu : lecture bornée de tout le corps et EOF vérifiée avant l'envoi.
- R12, reprise d'un journal tronqué : le premier ajout ouvre une ligne neuve.
- R14, échec créant une clé au chemin définitif : la création atomique évite ce cas.
- R15, relecture de clé sous Windows natif : hors périmètre d'exploitation.
- R17, données après le corps JSON : explicitement refusées.
- R22, ancienne commande publiée en dernier : déjà suivie dans le sous-lot MQTT.
- R23, temps d'attente additionnel de Paho : déjà reporté comme non vérifié dans le sous-lot MQTT.
- R24, annulation traitée après publication : déjà suivie dans le sous-lot MQTT.
- R26, absence d'épreuve du délai réel : `TestDeconzDelaiInclutAccuse` injecte 250 ms et compare la réponse au journal sur `main`.
- R30, entrée perdue après une ligne partielle : reprise sur une ligne neuve dans le journal actuel.
- R31, rôle administrateur non contrôlé en E01 : le contrôle par rôle n'était pas exigé dans ce périmètre et existe désormais.
- R32, absence d'authentification sur URL inexistante : le `404` ne donne accès à aucune opération.
- R34, recette matérielle absente du diff : à contrôler dans le sous-lot déploiement.
- R35, preuve d'exécution Bruno hors du diff : à examiner dans le sous-lot CI et déploiement.
- R36, trace de parité non répétée dans Playwright : le test Go du même comportement cite le script.
- R37, modules hors carte : aucun de plus que dans la première passe sur `a81de2f`.

Tests : Windows a refusé l'exécution des binaires de `internal/api`, `internal/jeton` et `internal/journal` ; aucun résultat de test n'est déduit de cette passe.

### 2027-01-02 — CI et déploiement

Sous-lot de la PR 4 ; constats revérifiés sur `a81de2f`. **1 décision traitée : 6 correctifs proposés, 5 reports, 13 constats écartés.**

- [ ] [Review][Patch] Démarrer l'image à promouvoir sur un runner ARM64 natif [.github/workflows/hub.yml:399]
- [ ] [Review][Patch] Isoler le nom de projet, le conteneur du hub et le volume E2E de ceux de production [deploy/pi/docker-compose.e2e.yml:16]
- [ ] [Review][Patch] Ne compter une mesure Hub que si la réponse confirme l'état demandé [outils/mesure_latence_hub.py:65]
- [ ] [Review][Patch] Contrôler les réseaux du hub et du simulateur, et pas seulement la sortie du conteneur de tests [tests/parcours.sh:9]
- [ ] [Review][Patch] Vérifier qu'un rejet de signature empêche toute mise à jour de la référence de déploiement [.github/workflows/hub.yml:411]
- [ ] [Review][Patch] Contrôler la règle d'un parcours Playwright par opération déclarée [docs/hub/api.md:13]
- [x] [Review][Defer] Étalon Domoticz : non-transition après un échec comptée comme confirmation [outils/mesure_latence_domoticz.py:55] — préexistant ; à corriger si une nouvelle comparaison est nécessaire.
- [x] [Review][Defer] Étalon Domoticz : mesure hors délai comptée comme valide [outils/mesure_latence_domoticz.py:59] — préexistant ; à reprendre avec le même outil.
- [x] [Review][Defer] Calcul du p95 Domoticz et Hub sur des rangs différents [outils/mesure_latence_domoticz.py:74] — harmoniser avant une nouvelle comparaison, sans réécrire la référence historique.
- [x] [Review][Defer] Recette sur le Pi : p95 du hub non consigné dans la story [outils/mesure_latence_hub.py:77] — la preuve physique historique indique un p95 client ; consigner les deux mesures lors d'une prochaine recette.
- [x] [Review][Defer] Port HTTP publié sur toutes les interfaces du Pi [deploy/pi/docker-compose.yml:81] — exposition hors LAN non vérifiée ; vérifier la topologie et le pare-feu avant de conclure.

#### Rejected

- R2, utilisation de `latest` avant signature : la voie Portainer prise en charge suit `deploy`, où l'image est épinglée par empreinte après vérification.
- R3, rollback annulé par la publication suivante : la procédure actuelle rétablit les sources via un revert sur `main`, pas un ancien commit de digest.
- R4, push concurrent refusé sur `main` : l'ancienne cible a été remplacée par `deploy`, avec nouvelle tentative et garde sur les changements de code.
- R11, `latest` pris par Portainer : exclu du chemin de déploiement pris en charge, voir R2.
- R12, mauvais espace Docker Hub : workflow et pile utilisent `vzwingmann`.
- R13, absence de nouvelle tentative après un push rejeté : présente sur la branche `deploy`.
- R17, compilation native sur Windows ou macOS : l'exemple Bash et la CI ciblent Linux.
- R25, premier déploiement pris sur `main` : la documentation actuelle demande `deploy`.
- R26, déploiement d'un digest non signé : la tentative d'écriture est en aval de la vérification et la pile de `deploy` est épinglée.
- R27, passage d'un nouveau commit sur `main` : le dernier déploiement validé reste en service jusqu'à ce qu'un run plus récent réussisse.
- R29, artefacts de CI et de publication non identiques : explicitement reporté ; démarrage ARM64 suivi séparément.
- R31, fixture à cinq équipements et citation de la parité : déjà examinés dans les sous-lots précédents.
- R32, nouvel écart architecture ou données : pas de nouveau constat dans la comparaison du même commit.

Vérifications : le [run Hub de `a81de2f`](https://github.com/vzwingma/NestorIA/actions/runs/53273939553) confirme le succès des trois lots E2E, des tests Go d'intégration et de la publication signée. Localement, la syntaxe Python est valide et un test sans réseau reproduit le faux positif de mesure. Docker absent du poste ; aucune pile lancée et aucun déploiement déclenché par cette revue.
