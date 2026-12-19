# Hub NestorIA

Hub local en Go ([ADR-0001](../../docs/architecture/adr/0001-langage-go.md)) : il pilote les équipements de la maison sans internet (INV-1) et expose une API REST locale protégée par jeton (INV-3).

Story 1.1 (socle) : équipements Zigbee2MQTT **simulés** sur Mosquitto, modèle d'équipement unifié, commande locale avec accusé, jetons EdDSA, journal, contrat OpenAPI, images Docker.

Documentation : [modèle de données](../../docs/hub/modele-donnees.md), [API locale](../../docs/hub/api.md), [déploiement](../../docs/exploitation/deploiement.md).

## Arborescence

| Chemin | Rôle |
|---|---|
| `cmd/nestor-ia-hub` | Binaire du hub : `serve`, `config verifier`, `cle generer`, `jeton emettre`, `id`, `version` |
| `cmd/nestor-ia-sim` | Simulateur Zigbee2MQTT des équipements dont l'adresse commence par `sim_` |
| `Dockerfile` | Images `hub` et `sim` (distroless, non root, multi-architecture, avec `config/`) ; contexte = racine du dépôt |
| `internal/modele` | Capacités communes, types d'équipement, UUID |
| `internal/config` | Chargement et validation de [`config/`](../../config) (YAML strict, fichier et ligne en cas d'erreur) |
| `internal/z2m` | Adaptateur Zigbee2MQTT (état, disponibilité, niveau mémorisé, commande `/set`, accusé) |
| `internal/jeton` | Clé Ed25519 du hub, émission et vérification JWT (`alg: EdDSA` seul, `kid`) |
| `internal/journal` | Journal JSON Lines des commandes et refus d'identité |
| `internal/api` | API `/api/v1` et contrat [`openapi.yaml`](internal/api/openapi.yaml) embarqué |
| `internal/integration` | Tests de chaque route contre hub + simulateur + broker, validés contre l'OpenAPI |

## Lancer en local

```bash
mosquitto -p 1883 &                                          # broker local
go run ./cmd/nestor-ia-sim --config ../../config &               # équipements simulés
go run ./cmd/nestor-ia-hub serve --config ../../config --donnees /tmp/nestor-ia &   # crée la clé au 1er démarrage
export NESTOR_IA_JETON=$(go run ./cmd/nestor-ia-hub jeton emettre --donnees /tmp/nestor-ia --sujet moi --appareil pc)
curl -H "Authorization: Bearer $NESTOR_IA_JETON" -d '{"capacite":"marche","valeur":true}' \
  localhost:8080/api/v1/equipements/01a28e1d-9f6a-7b74-b2cd-02d7616c5602/commandes
```

Chaque option a sa variable `NESTOR_IA_*` (`NESTOR_IA_CONFIG`, `NESTOR_IA_DONNEES`, `NESTOR_IA_ECOUTE`, `NESTOR_IA_BROKER`, `NESTOR_IA_HUB_ID`, `NESTOR_IA_DELAI_ACCUSE`, `NESTOR_IA_MQTT_UTILISATEUR`, `NESTOR_IA_MQTT_MOT_DE_PASSE`).

Capacités, valeurs possibles et motifs d'erreur : voir [modele-donnees.md](../../docs/hub/modele-donnees.md) et [api.md](../../docs/hub/api.md#erreurs).

## Règles de développement (toutes les stories)

- **Une route = OpenAPI + Bruno + test d'intégration + parcours Playwright** (E01-REQ-44 à 48). Les tests échouent si une route de `api.Routes()` manque au document OpenAPI, si une opération OpenAPI n'a pas de requête dans [`tests/bruno/`](../../tests/bruno) ou n'est appelée par aucun test d'intégration, ou si une réponse s'écarte du schéma.
- **Parité dzVents** (E01-REQ-34, OKR-1) : un test qui reproduit un script dzVents cite le script dans son nom ou son commentaire, ex. `TestCapteurClimatDevicesTempHumidityLua` pour `Devices_TempHumidity.lua`. `grep -rn "\.lua" --include=*_test.go` donne la couverture.
- `gofmt`, `go vet` et `go test -race ./...` passent avant toute PR.

## Tests

```bash
go test -race ./...          # unitaires + intégration en processus (broker MQTT embarqué)
# pile Docker sans internet : intégration, Bruno, Playwright → docs/exploitation/deploiement.md#tests-de-bout-en-bout
```

## Hors périmètre de la story 1.1

Registre des appareils, appairage, renouvellement, rejeu, révocation et TLS local (E05, ADR-0005) : en attendant, l'API locale est en HTTP sur le réseau de la maison et un jeton reste valable jusqu'à son expiration. Groupes (1.2, modèle déjà décrit), deCONZ (1.5), Freebox et alertes (1.3), supervision (1.4).
