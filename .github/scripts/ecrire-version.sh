#!/usr/bin/env bash
# Écrit la version dans les modules : le hub (composants/hub/VERSION) et
# l'application (package.json et package-lock.json, lus par app.config.ts).
# Usage, depuis la racine : ecrire-version.sh X.Y.Z
set -euo pipefail

[[ "${1:-}" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "Version attendue : X.Y.Z" >&2; exit 1; }
echo "$1" > composants/hub/VERSION
npm version "$1" --prefix composants/app --no-git-tag-version --allow-same-version --ignore-scripts > /dev/null
