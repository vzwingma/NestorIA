#!/usr/bin/env bash
# Crée la paire de clés Ed25519 qui signe les versions du hub (INV-7).
# À lancer une seule fois, sur un poste de confiance :
#   - la clé privée part dans le secret GitHub NESTORIA_CLE_SIGNATURE
#     (gh secret set NESTORIA_CLE_SIGNATURE < cle-signature-ci.pem), puis est effacée ;
#   - la clé publique est écrite dans deploy/cle-publique-ci.pem, à committer.
set -euo pipefail
RACINE="$(cd "$(dirname "$0")/.." && pwd)"
PRIVEE="${1:-cle-signature-ci.pem}"
if [[ -e "$PRIVEE" ]]; then echo "$PRIVEE existe déjà" >&2; exit 1; fi
umask 077
openssl genpkey -algorithm ed25519 -out "$PRIVEE"
openssl pkey -in "$PRIVEE" -pubout -out "$RACINE/deploy/cle-publique-ci.pem"
echo "Clé privée : $PRIVEE (à mettre dans le secret NESTORIA_CLE_SIGNATURE puis à effacer)"
echo "Clé publique : deploy/cle-publique-ci.pem (à committer)"
