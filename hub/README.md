# Hub NestorIA

Hub local en Go ([ADR-0001](../docs/adr/0001-langage-go.md)) : il pilote les équipements de la maison sans internet (INV-1) et expose une API REST locale protégée par jeton (INV-3).

Story 1.1 (socle) : équipements Zigbee2MQTT **simulés** sur Mosquitto, modèle d'équipement unifié, commande locale avec accusé, jetons EdDSA, journal, contrat OpenAPI.

## Arborescence

| Chemin | Rôle |
|---|---|
| `cmd/nestoria-hub` | Binaire du hub : `serve`, `config verifier`, `cle generer`, `jeton emettre`, `version` |
| `cmd/nestoria-sim` | Simulateur Zigbee2MQTT des équipements dont l'adresse commence par `sim_` |
| `config/` | Pièces et équipements déclarés (YAML strict, champs inconnus refusés) |
| `internal/modele` | Capacités communes et types d'équipement |
| `internal/config` | Chargement et validation de la configuration |
| `internal/z2m` | Adaptateur Zigbee2MQTT (état, disponibilité, commande `/set`, accusé) |
| `internal/jeton` | Clé Ed25519 du hub, émission et vérification JWT (`alg: EdDSA` seul, `kid`) |
| `internal/journal` | Journal JSON Lines des commandes et refus d'identité |
| `internal/api` | API `/api/v1` et contrat [`openapi.yaml`](internal/api/openapi.yaml) embarqué |
| `internal/integration` | Tests de chaque route contre hub + simulateur + broker, validés contre l'OpenAPI |

## Lancer en local

```bash
mosquitto -p 1883 &                                    # broker local
go run ./cmd/nestoria-sim --config config &           # équipements simulés
mkdir -p /tmp/nestoria && go run ./cmd/nestoria-hub cle generer --donnees /tmp/nestoria
export NESTORIA_JETON=$(go run ./cmd/nestoria-hub jeton emettre --donnees /tmp/nestoria --sujet moi --appareil pc)
go run ./cmd/nestoria-hub serve --config config --donnees /tmp/nestoria
curl -H "Authorization: Bearer $NESTORIA_JETON" -d '{"capacite":"marche","valeur":true}' \
  localhost:8080/api/v1/equipements/lumiere-salon/commandes
```

Chaque option a sa variable `NESTORIA_*` (`NESTORIA_CONFIG`, `NESTORIA_DONNEES`, `NESTORIA_ECOUTE`, `NESTORIA_BROKER`, `NESTORIA_HUB_ID`, `NESTORIA_DELAI_ACCUSE`, `NESTORIA_MQTT_UTILISATEUR`, `NESTORIA_MQTT_MOT_DE_PASSE`).

## Capacités communes

`marche` (booléen), `niveau` (0-100 %), `position` (0-100 %), `consigne` (5-30 °C) se commandent ; `temperature`, `humidite`, `ouverture` se lisent. Les noms sont les mêmes quel que soit le protocole.

## Motifs

Les erreurs suivent RFC 9457 (`application/problem+json`) avec un champ `motif` :

| Statut | Motif | Cas |
|---|---|---|
| 400 | `requete_invalide` | corps illisible, capacité inconnue |
| 401 | `non_authentifie` | jeton absent, expiré, `kid` inconnu, algorithme autre qu'EdDSA ; aucune action exécutée, refus journalisé |
| 404 | `introuvable` | équipement ou route inconnus |
| 422 | `capacite_absente` | l'équipement n'a pas cette capacité commandable |
| 422 | `valeur_invalide` | valeur hors bornes |
| 503 | `injoignable` | équipement hors ligne, broker MQTT perdu |
| 503 | `annulee` | le client a abandonné la requête avant l'accusé |
| 504 | `sans_accuse` | aucun accusé de l'équipement sous 2 s |

## Règles de développement (toutes les stories)

- **Une route = OpenAPI + Bruno + test d'intégration + parcours Playwright** (E01-REQ-44 à 48). Les tests échouent si une route de `api.Routes()` manque au document OpenAPI, si une opération OpenAPI n'a pas de requête dans [`bruno/`](../bruno) ou n'est appelée par aucun test d'intégration, ou si une réponse s'écarte du schéma.
- **Parité dzVents** (E01-REQ-34, OKR-1) : un test qui reproduit un script dzVents cite le script dans son nom ou son commentaire, ex. `TestCapteurClimatDevicesTempHumidityLua` pour `Devices_TempHumidity.lua`. `grep -rn "\.lua" --include=*_test.go` donne la couverture.
- `gofmt`, `go vet` et `go test -race ./...` passent avant toute PR.

## Tests

```bash
go test -race ./...          # unitaires + intégration en processus (broker MQTT embarqué)
../scripts/e2e.sh            # binaires + Mosquitto : intégration, Bruno, Playwright
```

## Hors périmètre de la story 1.1

Registre des appareils, appairage, renouvellement, rejeu, révocation et TLS local (E05, ADR-0005) : en attendant, l'API locale est en HTTP sur le réseau de la maison et un jeton reste valable jusqu'à son expiration. Groupes (1.2), deCONZ (1.5), Freebox et alertes (1.3), supervision (1.4).
