#!/usr/bin/env bash
# Vérifie que l'installation accepte une archive signée et refuse une archive
# modifiée d'un octet, non signée ou signée par une autre clé (E01-REQ-33).
# Utilise des clés jetables : n'a besoin d'aucun secret.
set -euo pipefail

ICI="$(cd "$(dirname "$0")" && pwd)"
T="$(mktemp -d)"
trap 'rm -rf "$T"' EXIT

openssl genpkey -algorithm ed25519 -out "$T/ci.pem"
openssl pkey -in "$T/ci.pem" -pubout -out "$T/ci.pub.pem"
openssl genpkey -algorithm ed25519 -out "$T/autre.pem"
export NESTORIA_CLE_PUBLIQUE_CI="$T/ci.pub.pem"

mkdir -p "$T/contenu/bin"
head -c 200000 /dev/urandom > "$T/contenu/bin/nestoria-hub"
A="$T/nestoria-hub-test-linux-arm64.tar.gz"
tar -czf "$A" -C "$T/contenu" .
openssl pkeyutl -sign -inkey "$T/ci.pem" -rawin -in "$A" -out "$A.sig"

echoue=0
attendre() { # attendu(0|1) libellé commande...
  local attendu="$1" libelle="$2"; shift 2
  if "$@" >/dev/null 2>&1; then r=0; else r=1; fi
  if [[ "$r" == "$attendu" ]]; then echo "ok   : $libelle"; else echo "ÉCHEC : $libelle"; echoue=1; fi
}

attendre 0 "archive signée par la CI acceptée" "$ICI/installer-hub.sh" --verifier-seulement "$A"

cp "$A" "$T/altere.tar.gz" && cp "$A.sig" "$T/altere.tar.gz.sig"
printf '\x01' | dd of="$T/altere.tar.gz" bs=1 seek=100 count=1 conv=notrunc status=none
attendre 1 "archive modifiée d'un octet refusée" "$ICI/installer-hub.sh" --verifier-seulement "$T/altere.tar.gz"

cp "$A" "$T/nonsigne.tar.gz"
attendre 1 "archive sans signature refusée" "$ICI/installer-hub.sh" --verifier-seulement "$T/nonsigne.tar.gz"

cp "$A" "$T/autre.tar.gz"
openssl pkeyutl -sign -inkey "$T/autre.pem" -rawin -in "$T/autre.tar.gz" -out "$T/autre.tar.gz.sig"
attendre 1 "archive signée par une autre clé refusée" "$ICI/installer-hub.sh" --verifier-seulement "$T/autre.tar.gz"

exit "$echoue"
