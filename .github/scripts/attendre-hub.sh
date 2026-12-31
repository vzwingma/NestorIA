#!/usr/bin/env bash
# Attend la fin du workflow Hub d'un commit et échoue avec lui.
# Usage : attendre-hub.sh <commit> <push|workflow_dispatch>, avec GH_TOKEN et GH_REPO.
set -euo pipefail

for _ in {1..30}; do
  run=$(gh run list --workflow hub.yml --commit "$1" --event "$2" --limit 1 --json databaseId --jq '.[0].databaseId // empty')
  if [ -n "$run" ]; then break; fi
  sleep 5
done
[ -n "$run" ] || { echo "::error::Aucune exécution de Hub trouvée pour $1"; exit 1; }
echo "Hub : https://github.com/$GH_REPO/actions/runs/$run"
gh run watch "$run" --exit-status --interval 20 > /dev/null
