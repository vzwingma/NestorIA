#!/usr/bin/env bash
# Démarre Mosquitto, le simulateur et le hub (binaires construits), puis lance
# contre ce hub : les tests d'intégration Go (mode externe), la collection
# Bruno et les parcours Playwright (E01-REQ-46, 47, 48).
#
# Prérequis : go, mosquitto, node ; `npm ci` déjà fait dans e2e/.
# N'utilise que la boucle locale : la CI le lance dans un espace réseau sans
# route vers internet (E01-REQ-11, INV-1).
#
# Usage : scripts/e2e.sh [dossier_binaires]
#   dossier_binaires doit contenir nestoria-hub, nestoria-sim et integration.test ;
#   s'il est absent, ils sont construits dans un dossier temporaire.
set -euo pipefail

RACINE="$(cd "$(dirname "$0")/.." && pwd)"
TRAVAIL="$(mktemp -d)"
BIN="${1:-}"
PORT_MQTT="${PORT_MQTT:-18830}"
PORT_HUB="${PORT_HUB:-18080}"
PIDS=()

nettoyer() {
  local code=$?
  if [[ "$code" != 0 ]]; then
    for f in mosquitto sim hub; do
      [[ -f "$TRAVAIL/$f.log" ]] && { echo "--- $f.log"; tail -n 30 "$TRAVAIL/$f.log"; }
    done
  fi
  for p in "${PIDS[@]}"; do kill "$p" 2>/dev/null || true; done
  wait 2>/dev/null || true
  if [[ "${GARDER_TRAVAIL:-}" == "" ]]; then rm -rf "$TRAVAIL"; else echo "journaux dans $TRAVAIL"; fi
}
trap nettoyer EXIT

if [[ -z "$BIN" ]]; then
  BIN="$TRAVAIL/bin"
  (cd "$RACINE/hub" && go build -o "$BIN/" ./cmd/... && go test -c -o "$BIN/integration.test" ./internal/integration)
fi

# Broker MQTT local, anonyme, sur la boucle locale seulement.
cat > "$TRAVAIL/mosquitto.conf" <<EOF
listener $PORT_MQTT 127.0.0.1
allow_anonymous true
persistence false
EOF
MOSQUITTO="$(command -v mosquitto || echo /usr/sbin/mosquitto)"
"$MOSQUITTO" -c "$TRAVAIL/mosquitto.conf" > "$TRAVAIL/mosquitto.log" 2>&1 &
PIDS+=($!)
attendre_port() { # port libellé
  for _ in $(seq 1 50); do
    if (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null; then return 0; fi
    sleep 0.2
  done
  echo "$2 ne répond pas sur le port $1" >&2
  return 1
}
attendre_port "$PORT_MQTT" "Mosquitto"

export NESTORIA_CONFIG="$RACINE/hub/config"
export NESTORIA_DONNEES="$TRAVAIL/donnees"
export NESTORIA_BROKER="tcp://127.0.0.1:$PORT_MQTT"
export NESTORIA_ECOUTE="127.0.0.1:$PORT_HUB"
export NESTORIA_HUB_ID="hub-e2e"
export NESTORIA_URL="http://127.0.0.1:$PORT_HUB"
mkdir -p "$NESTORIA_DONNEES"

"$BIN/nestoria-hub" config verifier
"$BIN/nestoria-hub" cle generer
NESTORIA_JETON="$("$BIN/nestoria-hub" jeton emettre --sujet admin-e2e --appareil e2e)"
export NESTORIA_JETON

"$BIN/nestoria-sim" --periode 5s > "$TRAVAIL/sim.log" 2>&1 &
PIDS+=($!)
"$BIN/nestoria-hub" serve > "$TRAVAIL/hub.log" 2>&1 &
PIDS+=($!)

attendre_port "$PORT_HUB" "Le hub"

echo "== Tests d'intégration (hub démarré) =="
(cd "$RACINE/hub/internal/integration" && "$BIN/integration.test" -test.count=1)

echo "== Collection Bruno =="
(cd "$RACINE/e2e" && npm run --silent bruno)

echo "== Parcours Playwright =="
(cd "$RACINE/e2e" && npx playwright test)

echo "== Journal du hub : $(wc -l < "$NESTORIA_DONNEES/journal.jsonl") entrées =="
