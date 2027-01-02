#!/usr/bin/env bash
# Démarre l'image deCONZ sans clé Zigbee et vérifie la version attendue, la
# création d'une clé d'accès et la carte du réseau (GET /topology).
#   composants/deconz/essai-image.sh <image>
set -euo pipefail

IMAGE="$1"
VERSION=$(sed -nE 's/^ARG DECONZ_VERSION=(.+)$/\1/p' "$(dirname "${BASH_SOURCE[0]}")/Dockerfile")
BASE=http://127.0.0.1:9102/api

conteneur=$(docker run --rm -d -p 127.0.0.1:9102:9102 --security-opt no-new-privileges:true \
    -e DECONZ_WEB_PORT=9102 -e DECONZ_WS_PORT=9143 -e DECONZ_UPNP=0 "$IMAGE")
fin() {
    code=$?
    [[ "$code" = 0 ]] || docker logs --tail 60 "$conteneur" || true
    docker stop "$conteneur" > /dev/null || true
    exit "$code"
}
trap fin EXIT

echec() { echo "ÉCHEC : $1" >&2; exit 1; }
http() { curl -s --noproxy 127.0.0.1 -m 5 "$@"; }

for _ in $(seq 1 60); do
    version=$(http "$BASE/config" | jq -r '.swversion // empty' 2> /dev/null) || version=
    [[ -z "$version" ]] || break
    sleep 1
done
[[ "$version" = "$VERSION" ]] || echec "version « $version », attendue « $VERSION »"

# Passerelle neuve : identifiants d'usine.
cle=$(http -u delight:delight -d '{"devicetype":"essai"}' "$BASE" | jq -r '.[0].success.username // empty')
[[ -n "$cle" ]] || echec "aucune clé créée"

reponse=$(http "$BASE/$cle/topology")
jq -e '.links | type == "array"' <<< "$reponse" > /dev/null 2>&1 || echec "GET /topology : $reponse"
echo "deCONZ $version démarre et GET /topology répond."
