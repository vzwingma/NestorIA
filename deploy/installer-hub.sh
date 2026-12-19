#!/usr/bin/env bash
# Installe sur le Raspberry Pi une version du hub NestorIA construite et signée
# par la CI (E01-REQ-32, E01-REQ-33, INV-7).
#
# Usage (en root) :
#   sudo deploy/installer-hub.sh nestoria-hub-<version>-linux-arm64.tar.gz
#   sudo deploy/installer-hub.sh --verifier-seulement <archive>
#
# La signature <archive>.sig est vérifiée avec la clé publique de la CI
# (deploy/cle-publique-ci.pem, versionnée) AVANT toute extraction : une archive
# non signée, signée par une autre clé ou modifiée d'un seul octet est refusée.
#
# Ce que fait l'installation :
#   - installe Mosquitto (boucle locale seulement) s'il manque ;
#   - crée l'utilisateur système nestoria, /etc/nestoria, /var/lib/nestoria (0700) ;
#   - extrait la version dans /opt/nestoria/versions/<version> et fait pointer
#     /opt/nestoria/courant dessus (retour arrière : repointer et redémarrer) ;
#   - copie la configuration d'exemple si /etc/nestoria/config n'existe pas ;
#   - crée la clé des jetons si elle n'existe pas ;
#   - installe et redémarre nestoria-hub et nestoria-sim.
# deCONZ, Domoticz et la clé ConBee ne sont pas touchés.
set -euo pipefail

ICI="$(cd "$(dirname "$0")" && pwd)"
CLE_PUBLIQUE="${NESTORIA_CLE_PUBLIQUE_CI:-$ICI/cle-publique-ci.pem}"

erreur() { echo "installer-hub : $*" >&2; exit 1; }

verifier() {
  local archive="$1" sig="$1.sig"
  [[ -f "$archive" ]] || erreur "archive introuvable : $archive"
  [[ -f "$sig" ]] || erreur "signature introuvable : $sig — installation refusée"
  [[ -f "$CLE_PUBLIQUE" ]] || erreur "clé publique de la CI introuvable : $CLE_PUBLIQUE"
  if ! openssl pkeyutl -verify -pubin -inkey "$CLE_PUBLIQUE" -rawin -in "$archive" -sigfile "$sig" >/dev/null 2>&1; then
    erreur "signature invalide pour $(basename "$archive") — installation refusée (INV-7)"
  fi
  echo "signature valide : $(basename "$archive")"
}

if [[ "${1:-}" == "--verifier-seulement" ]]; then
  verifier "${2:?archive attendue}"
  exit 0
fi

ARCHIVE="${1:?usage : installer-hub.sh <archive.tar.gz>}"
[[ "$(id -u)" == 0 ]] || erreur "à lancer en root (sudo)"
verifier "$ARCHIVE"

NOM="$(basename "$ARCHIVE" .tar.gz)"
VERSION="${NOM#nestoria-hub-}"
VERSION="${VERSION%-linux-arm64}"
[[ "$VERSION" =~ ^[A-Za-z0-9._-]+$ ]] || erreur "version illisible dans le nom de l'archive : $NOM"
CIBLE="/opt/nestoria/versions/$VERSION"

# Mosquitto local.
if ! command -v mosquitto >/dev/null 2>&1; then
  apt-get update && apt-get install -y mosquitto
fi
install -m 0644 "$ICI/mosquitto-nestoria.conf" /etc/mosquitto/conf.d/nestoria.conf
systemctl enable --now mosquitto
systemctl restart mosquitto

# Utilisateur et dossiers.
id nestoria >/dev/null 2>&1 || useradd --system --home-dir /var/lib/nestoria --shell /usr/sbin/nologin nestoria
install -d -m 0755 /etc/nestoria /opt/nestoria/versions
install -d -m 0700 -o nestoria -g nestoria /var/lib/nestoria

# Extraction de la version (archive déjà vérifiée).
rm -rf "$CIBLE.tmp" && mkdir -p "$CIBLE.tmp"
tar -xzf "$ARCHIVE" -C "$CIBLE.tmp" --no-same-owner
[[ -x "$CIBLE.tmp/bin/nestoria-hub" && -x "$CIBLE.tmp/bin/nestoria-sim" ]] || erreur "archive incomplète"
rm -rf "$CIBLE" && mv "$CIBLE.tmp" "$CIBLE"
ln -sfn "$CIBLE" /opt/nestoria/courant

[[ -d /etc/nestoria/config ]] || cp -r "$CIBLE/config" /etc/nestoria/config
[[ -f /etc/nestoria/hub.env ]] || install -m 0644 "$ICI/hub.env.exemple" /etc/nestoria/hub.env
if [[ ! -f /var/lib/nestoria/cle-jetons.pem ]]; then
  runuser -u nestoria -- /opt/nestoria/courant/bin/nestoria-hub cle generer --donnees /var/lib/nestoria
fi
runuser -u nestoria -- /opt/nestoria/courant/bin/nestoria-hub config verifier --config /etc/nestoria/config

install -m 0644 "$ICI/systemd/nestoria-hub.service" "$ICI/systemd/nestoria-sim.service" /etc/systemd/system/
systemctl daemon-reload
systemctl enable nestoria-hub nestoria-sim
systemctl restart nestoria-sim nestoria-hub
echo "NestorIA $VERSION installé ; état : systemctl status nestoria-hub"
