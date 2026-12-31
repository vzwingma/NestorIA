#!/usr/bin/env bash
# Réglages de l'APK, écrits dans GITHUB_ENV pour la construction (workflows
# Application et Release). Entrées : EXPO_PUBLIC_HUB_URL, NESTOR_IA_AUTORITE,
# WEB_URL et SERVICES. Un réglage absent retire une fonction de l'APK, ou
# arrête tout si EXIGER=oui (versions taguées).
# Usage : reglages-apk.sh <chemin où écrire google-services.json>
set -euo pipefail

absent() {
  if [ "${EXIGER:-}" = oui ]; then echo "::error::APK $1"; exit 1; fi
  echo "::warning::APK $1"
}

# Minutes depuis 1970 : croît d'une construction à l'autre, quel que soit le
# workflow. Android refuse de remplacer un APK par un numéro plus petit.
echo "NESTOR_IA_VERSION_CODE=$(($(date +%s) / 60))" >> "$GITHUB_ENV"

# Appairage : autorité de la maison (E05 AD-53).
if [ -n "${NESTOR_IA_AUTORITE:-}" ]; then
  hote=$(node -p 'new URL(process.env.EXPO_PUBLIC_HUB_URL).hostname')
  echo "EXPO_PUBLIC_HUB_HTTPS_URL=https://$hote:8443" >> "$GITHUB_ENV"
else
  absent "sans appairage : variable NESTOR_IA_AUTORITE absente"
fi

# Accès distant : adresses publiées avec la version web (E06 AD-18).
if [ -n "${WEB_URL:-}" ]; then
  distant=$(curl --fail --silent --show-error --proto '=https' "${WEB_URL%/}/acces.json" \
    | jq -ce '{api, connexion, client} | select(all(. != null))')
  echo "EXPO_PUBLIC_DISTANT=$distant" >> "$GITHUB_ENV"
else
  absent "sans accès distant : variable NESTOR_IA_WEB_URL absente"
fi

# Notifications : projet Firebase (E06 AD-47), le fichier tel quel.
if [ -n "${SERVICES:-}" ]; then
  printf '%s' "$SERVICES" > "$1"
  echo "GOOGLE_SERVICES_JSON=$1" >> "$GITHUB_ENV"
else
  absent "sans notifications : secret NESTOR_IA_GOOGLE_SERVICES absent"
fi
