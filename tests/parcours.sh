#!/usr/bin/env bash
# Parcours de bout en bout contre la pile Docker démarrée sans internet
# (deploy/pi/docker-compose.e2e.yml) : tests d'intégration Go en mode externe,
# collection Bruno, parcours Playwright (E01-REQ-46, 47, 48).
# Lancé dans le conteneur « tests » ; dépendances npm déjà installées dans
# tests/playwright.
set -euo pipefail

if curl -s -m 3 https://github.com > /dev/null; then
  echo "internet joignable depuis la pile : test invalide (INV-1)" >&2
  exit 1
fi

for _ in $(seq 1 50); do
  (exec 3<> /dev/tcp/hub/8080) 2> /dev/null && break
  sleep 0.2
done
(exec 3<> /dev/tcp/hub/8080) 2> /dev/null || { echo "le hub ne répond pas" >&2; exit 1; }

NESTOR_IA_JETON="$("$NESTOR_IA_BIN/nestor-ia-hub" jeton emettre --sujet admin-e2e --appareil e2e)"
export NESTOR_IA_JETON
# Jeton sans droit d'administration, pour les refus (E03-REQ-15).
NESTOR_IA_JETON_ENFANT="$("$NESTOR_IA_BIN/nestor-ia-hub" jeton emettre --sujet enfant-e2e --appareil e2e --role enfant)"
export NESTOR_IA_JETON_ENFANT

# Autorisation sur la fausse Freebox par la vraie commande ; le hub la prend en
# compte sans redémarrer. 65532 : utilisateur de l'image du hub.
"$NESTOR_IA_BIN/nestor-ia-hub" freebox autoriser --donnees "$NESTOR_IA_DONNEES" --hub-id "$NESTOR_IA_HUB_ID"
chown 65532:65532 "$NESTOR_IA_DONNEES/freebox.jeton"

# Accès à la fausse box Tydom par la vraie commande : empreinte confirmée, puis
# identifiant et mot de passe de internal/tydom/faux.
printf 'oui\n001A25FFFFFF\nmot-de-passe-simule\n' \
  | "$NESTOR_IA_BIN/nestor-ia-hub" tydom autoriser --donnees "$NESTOR_IA_DONNEES"
chown 65532:65532 "$NESTOR_IA_DONNEES/tydom.acces"

# Clé de la liaison avec le faux AWS : le hub la relit à chaque essai.
cp /aws/distant.cle "$NESTOR_IA_DONNEES/distant.cle"
chown 65532:65532 "$NESTOR_IA_DONNEES/distant.cle"
chmod 600 "$NESTOR_IA_DONNEES/distant.cle"

echo "== Tests d'intégration (hub démarré) =="
(cd composants/hub/internal/integration && "$NESTOR_IA_BIN/integration.test" -test.count=1)

echo "== Collection Bruno =="
(cd tests/playwright && npm run --silent bruno)

echo "== Parcours Playwright =="
(cd tests/playwright && npx playwright test)
