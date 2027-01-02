# Hub NestorIA

Hub local en Go ([ADR-0001](../../docs/architecture/adr/0001-langage-go.md)) : il pilote les équipements de la maison sans internet (INV-1) et expose une API REST locale protégée par jeton (INV-3).

Story 1.1 (socle) : équipements Zigbee2MQTT **simulés** sur Mosquitto, modèle d'équipement unifié, commande locale avec accusé, jetons EdDSA, journal, contrat OpenAPI, images Docker.

Story 1.5 : les **vrais équipements Zigbee** par deCONZ (REST pour commander, WebSocket pour l'état et l'accusé), en transition jusqu'à la bascule Zigbee2MQTT ([ADR-0006](../../docs/architecture/adr/0006-deconz-transitoire.md)) ; mesure de pièce, équipements hors inventaire.

Story 1.2 : **groupes** et groupes de groupes (`groupes.yaml`), commandés d'un coup, avec un résultat par équipement.

Story 1.3 : **présence** par la Freebox (depuis la story 5.7, avec les téléphones appairés, [ADR-0027](../../docs/architecture/adr/0027-presence-par-les-telephones-appaires.md)), mesures techniques (Freebox, Player), **alertes** et reprise des états au redémarrage.

Story 1.4 : **supervision** des équipements, de la carte Zigbee, du Raspberry Pi et du NAS, et **sauvegarde** quotidienne chiffrée sur le NAS.

Story 1.8 : **logs lisibles** dans Portainer : heure de Paris, niveau, rubrique et phrase en français.

Story 2.1 : **volets** par la box Tydom ([ADR-0007](../../docs/architecture/adr/0007-tydom-natif-tls-ancien.md)), un par un ou en groupe, avec position mémorisée et box supervisée.

Story 2.2 : **chauffage** par la box Tydom : consigne, température et régime du thermostat.

Story 3.1 : **phase de la journée**, **mode** du domicile, réglage **Été** et jours fériés, sans commander d'équipement.

Story 3.2 : **scénarios** d'éclairage déclarés (`config/scenarios.yaml`, [ADR-0011](../../docs/architecture/adr/0011-scenarios-declares-dans-la-configuration.md)), consultables et désactivables.

Story 3.4 : **volets et chauffage** pilotés par les mêmes scénarios (variantes par mode, Été et présence, rejeu au changement), à la place des scènes de Domoticz.

Story 4.1, lot 1 : **hub prêt pour Zigbee2MQTT** (démarrage sans broker, santé, carte, hors inventaire, bouton, archive), sans équipement réel basculé.

Stories 5.1 et 5.2 : commande des lumières **à distance** par AWS IoT Core ([ADR-0009](../../docs/architecture/adr/0009-canal-distant-iot-core.md)) ; la partie AWS, connexion Google comprise, est dans [`composants/cloud/`](../cloud).

Story 5.3 : **toute la maison à distance** ([ADR-0015](../../docs/architecture/adr/0015-api-locale-relayee-a-distance.md)). Une nouvelle route est fermée à distance ; l'ouvrir se décide dans la conception de la story, puis s'écrit dans `Routes()` et dans `openapi.yaml` (`x-distante: true`).

Documentation : [modèle de données](../../docs/hub/modele-donnees.md), [API locale](../../docs/hub/api.md), [règles de déploiement](../../docs/exploitation/deploiement.md), [exploitation (wiki)](https://github.com/vzwingma/NestorIA/wiki/Exploitation).

## Arborescence

| Chemin | Rôle |
|---|---|
| `cmd/nestor-ia-hub` | Binaire du hub : `serve`, `config verifier`, `cle generer`, `jeton emettre`, `chiffrement generer`, `freebox autoriser`, `freebox appareils`, `tydom autoriser`, `distant preparer`, `sauvegarde tester`, `sauvegarde restaurer`, `id`, `version` |
| `cmd/nestor-ia-sim` | Simulateur Zigbee2MQTT des équipements dont l'adresse commence par `sim_` ; `nestor-ia-sim deconz` : faux deCONZ ; `nestor-ia-sim freebox` : fausse Freebox ; `nestor-ia-sim tydom` : fausse box Tydom ; `nestor-ia-sim nas` : faux NAS (WebDAV en HTTPS) ; `nestor-ia-sim aws` : faux AWS IoT Core |
| `cmd/nestor-ia-tydom-tls` | Relais de chiffrement vers la box Tydom, lancé par le hub : seul programme à accepter sa clé de 512 bits, sans aucun secret (ADR-0007) |
| `Dockerfile` | Images `hub` (production, publiée : `config/` en `/config`), `hub-tests` (la même plus `tests/config/` en `/config-tests`, pour la pile e2e, jamais publiée) et `sim` (distroless, non root, multi-architecture) ; contexte = racine du dépôt |
| `VERSION` | Version du hub, écrite par le workflow Release (`docs/exploitation/deploiement.md#versions`) |
| `internal/modele` | Capacités communes, types d'équipement, UUID |
| `internal/config` | Chargement et validation de [`config/`](../../config) (YAML strict, fichier et ligne en cas d'erreur) ; registre des protocoles (nom, clé d'adresse, validation), alimenté par `cmd/` |
| `internal/pilotage` | Aiguilleur `Multi` : chaque équipement vers l'adaptateur de son protocole ; hors inventaire agrégé |
| `internal/z2m` | Adaptateur Zigbee2MQTT (état, disponibilité, niveau mémorisé, commande `/set`, accusé) ; `pont.go` : Zigbee2MQTT lui-même (santé, carte, hors inventaire, appuis, archive) |
| `internal/deconz` | Adaptateur deCONZ, **transitoire et isolé** (AD-10) : client REST (GET et `PUT /lights/<id>/state` seulement, clé masquée), flux WebSocket, accusé, reconnexion, rattachement par `uniqueid` |
| `internal/deconz/faux` | Faux deCONZ (REST + WebSocket, données fixes, journal des requêtes, canal de contrôle) pour les tests |
| `internal/tydom` | Adaptateur de la box Tydom, isolé (E02 AD-1) : relais, authentification Digest, messages dans le WebSocket, volets (mouvement, position mémorisée), thermostat, accès chiffré ; `faux` pour les tests |
| `internal/freebox` | Client de l'API Freebox v16 (lecture seule, HTTPS vérifié contre les autorités de Free, jeton chiffré) ; `faux` pour les tests |
| `internal/sauvegarde` | Archive chiffrée envoyée au NAS par WebDAV, rotation, restauration et alerte à 48 h ; `faux` pour les tests |
| `internal/machine` | Santé du Raspberry Pi (mémoire, processeur, température, disque) lue sans privilège, et ses alertes |
| `internal/supervision` | Santé des équipements : alertes, carte par pièce, maillage, équipements connectés (indépendant de la passerelle) |
| `internal/commandes` | Chemin unique d'une commande (contrôle, journal, envoi, motif), appelé par `api` et `distant` (E05 AD-4) |
| `internal/distant` | Liaison sortante avec AWS IoT Core : échéance, périmètre, réponses, reprise, mesure et alerte ; `faux` pour les tests |
| `internal/historique` | Historique des mesures : relevé, file d'attente, envoi vers MongoDB Atlas, lecture résumée, mesure et alerte |
| `internal/linky` | Consommation d'électricité : relevé quotidien chez Conso API (3 requêtes par jour au plus), reprise du passé, collection `energie`, coût, mesure et alertes ; `faux` imite Conso API pour les tests |
| `internal/presence` | Règles de présence, mesures techniques et alertes de la Freebox |
| `internal/phases` | Jours fériés, coucher du soleil, calcul de la phase, mode et Été ; aucun lien vers le pilotage |
| `internal/scenarios` | Moteur des scénarios : déclencheurs, conditions, actions par `commandes`, journal |
| `internal/logs` | Une ligne de log lisible : heure de Paris, niveau, rubrique, phrase (les noms, pas les identifiants) |
| `internal/alertes`, `internal/horloge` | Registre des alertes (une par condition, rappels des ouvertures oubliées) ; surveillance de l'horloge |
| `internal/ouvertures` | Ouvertures déclarées laissées ouvertes : alerte, rappels, reprise ; aucun équipement commandé |
| `internal/etats`, `internal/secrets` | `etats.json` ; chiffrement des accès et écriture atomique |
| `internal/jeton` | Clé Ed25519 du hub, émission et vérification JWT (`alg: EdDSA` seul, `kid`) |
| `internal/journal` | Journal JSON Lines des commandes et refus d'identité ; contrôlé avant chaque commande (AD-14), textes bornés, ligne coupée réparée |
| `internal/api` | API `/api/v1` et contrat [`openapi.yaml`](internal/api/openapi.yaml) embarqué |
| `internal/integration` | Tests de chaque route contre hub + simulateur + broker + faux deCONZ + fausse box Tydom (configuration [`tests/config/`](../../tests/config)), validés contre l'OpenAPI |

## Lancer en local

Avec la maison simulée ([`tests/config/`](../../tests/config)) :

```bash
mosquitto -p 1883 &                                                   # broker local
go run ./cmd/nestor-ia-sim --config ../../tests/config &              # équipements sim_
NESTOR_IA_DECONZ_CLE=cle-dev go run ./cmd/nestor-ia-sim deconz --ecoute :9102 &   # faux deCONZ
NESTOR_IA_DECONZ_CLE=cle-dev go run ./cmd/nestor-ia-hub serve --config ../../tests/config \
  --deconz-url http://127.0.0.1:9102 --donnees /tmp/nestor-ia &       # crée la clé au 1er démarrage
export NESTOR_IA_JETON=$(go run ./cmd/nestor-ia-hub jeton emettre --donnees /tmp/nestor-ia --sujet moi --appareil pc)
curl -H "Authorization: Bearer $NESTOR_IA_JETON" -d '{"capacite":"marche","valeur":true}' \
  localhost:8080/api/v1/equipements/01a28e1d-9f6a-7b74-b2cd-02d7616c5602/commandes
```

Pour l'application, `jeton emettre … --qr` affiche à la place un QR code d'accès à scanner ; le `--sujet` doit être celui de la personne dans `config/profils.yaml`, qui donne son rôle ; sans profil, elle est invitée.


Chaque option a sa variable `NESTOR_IA_*` (`NESTOR_IA_CONFIG`, `NESTOR_IA_DONNEES`, `NESTOR_IA_ECOUTE`, `NESTOR_IA_BROKER`, `NESTOR_IA_HUB_ID`, `NESTOR_IA_DELAI_ACCUSE`, `NESTOR_IA_MQTT_UTILISATEUR`, `NESTOR_IA_MQTT_MOT_DE_PASSE`, `NESTOR_IA_DECONZ_URL`, `NESTOR_IA_DECONZ_DOSSIER`, `NESTOR_IA_FREEBOX_URL`, `NESTOR_IA_TYDOM_HOTE`). La clé de chiffrement (`NESTOR_IA_CHIFFREMENT_CLE`), la position (`NESTOR_IA_POS_LONG_LAT`), la sauvegarde (`NESTOR_IA_SAUVEGARDE_*`) et l'accès distant (`NESTOR_IA_DISTANT_URL`, `NESTOR_IA_DISTANT_CERTIFICAT`, `NESTOR_IA_DISTANT_TECHNIQUE` ; `NESTOR_IA_DISTANT_AUTORITE` pour les tests seulement) ne se lisent que dans l'environnement. La clé deCONZ ne se lit que dans `NESTOR_IA_DECONZ_CLE`, jamais en option de ligne de commande. `NESTOR_IA_FREEBOX_PERIODE` (de 1 s à 10 s, 10 s par défaut) ne sert qu'à accélérer la pile de tests : ne la mettez pas sur le Pi. `NESTOR_IA_DELAI_ACCUSE` : plus de 0 s et moins de 15 s ; à l'arrêt, le hub termine les commandes en cours pendant ce délai plus 3 s (`stop_grace_period` de la pile : 20 s). Le hub ne démarre un adaptateur que si un équipement déclaré utilise son protocole (AD-1) : avec [`config/`](../../config), deCONZ et Tydom, sans broker MQTT.

Retirer deCONZ (après son arrêt, OQ-9) : supprimer `internal/deconz/`, `internal/integration/deconz_test.go`, `tests/bruno/deconz/`, `tests/playwright/tests/deconz/`, les lignes `deconz` de `cmd/nestor-ia-hub` et `cmd/nestor-ia-sim`, le dossier `/deconz` et `NESTOR_IA_DECONZ_DOSSIER` de la pile du Pi, le service `deconz` de la pile e2e et de l'étape de journaux de `.github/workflows/hub.yml`, la valeur `deconz` des `enum` `protocole` et les mentions de deCONZ dans `internal/api/openapi.yaml`, et les entrées `deconz` des YAML, membres de groupes compris. `internal/deconz/isolation_test.go` vérifie, tests compris, qu'aucun autre paquet ni aucun autre fichier de `internal/integration` n'en dépend.

Capacités, valeurs possibles et motifs d'erreur : voir [modele-donnees.md](../../docs/hub/modele-donnees.md) et [api.md](../../docs/hub/api.md#erreurs).

Pour deCONZ, les `PUT` sont ordonnés par équipement ; une nouvelle commande remplace l'attente précédente, pas un envoi déjà parti. Un instantané REST peut rafraîchir l'état, mais seul un événement reçu après l'envoi confirme un changement. Un état déjà atteint peut être confirmé par un succès REST valide. La relecture d'inventaire ne suspend pas la lecture du WebSocket.

## Règles de développement (toutes les stories)

- **Une route = OpenAPI + Bruno + test d'intégration + parcours Playwright** (E01-REQ-44 à 48). Les tests échouent si une route de `api.Routes()` manque au document OpenAPI, si une opération OpenAPI n'a pas de requête dans [`tests/bruno/`](../../tests/bruno) ou n'est appelée par aucun test d'intégration, ou si une réponse s'écarte du schéma.
- **Parité dzVents** (E01-REQ-34, OKR-1) : un test qui reproduit un script dzVents cite le script dans son nom ou son commentaire, ex. `TestCapteurClimatDevicesTempHumidityLua` pour `Devices_TempHumidity.lua`. `grep -rn "\.lua" --include=*_test.go` donne la couverture.
- `gofmt`, `go vet` et `go test -race ./...` passent avant toute PR.

## Tests

```bash
go test -race ./...          # unitaires + intégration en processus (broker MQTT embarqué)
# pile Docker sans internet : intégration, Bruno, Playwright → docs/exploitation/deploiement.md#tests-de-bout-en-bout
```

## Pas encore fait

Registre des appareils, appairage, renouvellement, rejeu, révocation et TLS local (E05, ADR-0005) : en attendant, l'API locale est en HTTP sur le réseau de la maison et un jeton reste valable jusqu'à son expiration.
