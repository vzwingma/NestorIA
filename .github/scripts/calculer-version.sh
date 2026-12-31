#!/usr/bin/env bash
# Prochaine version : dernier tag X.Y.Z du dépôt + incrément.
# Usage : calculer-version.sh <majeure|mineure|correctif>, avec tous les tags (fetch-depth: 0).
set -euo pipefail

dernier=$(git tag -l | grep -E '^[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -n 1 || true)
IFS=. read -r majeure mineure correctif <<< "${dernier:-0.0.0}"
case "${1:-}" in
  majeure) majeure=$((majeure + 1)) mineure=0 correctif=0 ;;
  mineure) mineure=$((mineure + 1)) correctif=0 ;;
  correctif) correctif=$((correctif + 1)) ;;
  *) echo "Incrément inconnu : ${1:-} (majeure, mineure ou correctif)" >&2; exit 1 ;;
esac
echo "$majeure.$mineure.$correctif"
