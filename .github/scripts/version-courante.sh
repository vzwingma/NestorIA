#!/usr/bin/env bash
# Version à afficher pour le commit extrait : celle de composants/hub/VERSION,
# ou la mineure suivante « X.Y.0-dev » si cette version est déjà taguée sur un
# autre commit. Rien à changer dans le code après une release.
# Usage, depuis la racine : version-courante.sh
set -euo pipefail

version=$(< composants/hub/VERSION)
tague=$(git ls-remote origin "refs/tags/$version" | cut -f 1)
if [ -n "$tague" ] && [ "$tague" != "$(git rev-parse HEAD)" ]; then
  IFS=. read -r majeure mineure _ <<< "$version"
  version="$majeure.$((mineure + 1)).0-dev"
fi
echo "$version"
