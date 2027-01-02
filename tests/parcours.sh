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
# Les deux autres profils (E06 AD-61) : leur jeton dit « admin », le rôle vient
# de tests/config/profils.yaml ; « invite-e2e » n'y est pas, donc invité.
NESTOR_IA_JETON_UTILISATEUR="$("$NESTOR_IA_BIN/nestor-ia-hub" jeton emettre --sujet utilisateur-test --appareil e2e)"
NESTOR_IA_JETON_INVITE="$("$NESTOR_IA_BIN/nestor-ia-hub" jeton emettre --sujet invite-e2e --appareil e2e)"
export NESTOR_IA_JETON_UTILISATEUR NESTOR_IA_JETON_INVITE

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

# HTTPS (E05 AD-53) : l'autorité de la maison, créée par le hub au démarrage,
# est la seule admise en plus par Node ; un code comme celui affiché sur le Pi.
for _ in $(seq 1 100); do
  [[ -s "$NESTOR_IA_DONNEES/autorite.pem" ]] && break
  sleep 0.2
done
[[ -s "$NESTOR_IA_DONNEES/autorite.pem" ]] || { echo "autorité HTTPS absente" >&2; exit 1; }
export NODE_EXTRA_CA_CERTS="$NESTOR_IA_DONNEES/autorite.pem"
NESTOR_IA_CODE_APPAIRAGE="$("$NESTOR_IA_BIN/nestor-ia-hub" appareil inviter --config tests/config --profil admin-e2e)"
export NESTOR_IA_CODE_APPAIRAGE

echo "== Sauvegarde et restauration (faux NAS) =="
# Comme sur le Pi : le premier essai affiche l'empreinte du certificat.
for _ in $(seq 1 50); do
  (exec 3<> /dev/tcp/nas/9104) 2> /dev/null && break
  sleep 0.2
done
sortie="$("$NESTOR_IA_BIN/nestor-ia-hub" sauvegarde tester --config tests/config 2>&1)" && {
  echo "certificat auto-signé accepté sans empreinte" >&2
  exit 1
}
NESTOR_IA_SAUVEGARDE_EMPREINTE="$(grep -oE 'EMPREINTE=[0-9a-f]{64}' <<< "$sortie" | head -1 | cut -d= -f2)" || {
  printf 'empreinte du faux NAS absente :\n%s\n' "$sortie" >&2
  exit 1
}
export NESTOR_IA_SAUVEGARDE_EMPREINTE
# Base de deCONZ : un en-tête SQLite suffit (E01-REQ-90).
base_deconz="$(mktemp -d)"
{ printf 'SQLite format 3\0'; head -c 4080 /dev/zero; } > "$base_deconz/zll.db"
NESTOR_IA_DECONZ_DOSSIER="$base_deconz" "$NESTOR_IA_BIN/nestor-ia-hub" sauvegarde tester --config tests/config
restauration="$(mktemp -d)"
"$NESTOR_IA_BIN/nestor-ia-hub" sauvegarde restaurer --config tests/config --donnees "$restauration"
cmp "$restauration/freebox.jeton" "$NESTOR_IA_DONNEES/freebox.jeton"
cmp "$restauration/tydom.acces" "$NESTOR_IA_DONNEES/tydom.acces"
cmp "$restauration/autorite.cle" "$NESTOR_IA_DONNEES/autorite.cle"
cmp "$restauration/deconz-zll.db" "$base_deconz/zll.db"
# Archive de Zigbee2MQTT, un zip (E04-REQ-16).
[[ "$(head -c 2 "$restauration/zigbee2mqtt.zip")" == PK ]] || { echo "archive de Zigbee2MQTT absente" >&2; exit 1; }
if [[ -e "$restauration/cle-jetons.pem" ]]; then
  echo "clé des jetons sauvegardée" >&2
  exit 1
fi

# Ils appairent un téléphone par adulte et le font connaître à la fausse Freebox
# (story 7 d'E05) : les parcours qui attendent « absents » en dépendent.
# En CI, dans le lot 3 seulement (tests/playwright/playwright.config.ts).
if [[ -z "${NESTOR_IA_LOT:-}" || "$NESTOR_IA_LOT" == 3 ]]; then
  echo "== Tests d'intégration (hub démarré) =="
  (cd composants/hub/internal/integration && "$NESTOR_IA_BIN/integration.test" -test.count=1)

  echo "== Collection Bruno =="
  (cd tests/playwright && npm run --silent bruno)
fi

echo "== Parcours Playwright =="
(cd tests/playwright && npx playwright test)
