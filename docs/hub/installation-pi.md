# Installer le hub sur le Raspberry Pi

Étape humaine de la story 1.1 (E01-REQ-32, E01-REQ-33, OKR-3). Durée : environ 20 minutes. deCONZ, Domoticz et la clé ConBee ne sont pas touchés.

## Une seule fois : la clé de signature de la CI

Sur un poste de confiance, à la racine du dépôt :

```bash
scripts/generer-cle-signature.sh            # crée cle-signature-ci.pem et deploy/cle-publique-ci.pem
gh secret set NESTORIA_CLE_SIGNATURE < cle-signature-ci.pem
shred -u cle-signature-ci.pem               # la clé privée ne vit plus que dans GitHub
git add deploy/cle-publique-ci.pem && git commit -m "chore(deploy): clé publique de signature" && git push
```

Sans ce secret, la tâche « Binaire ARM64 signé » de la CI échoue sur `main` : aucune version non signée n'est produite (INV-7).

## 1. Récupérer la version signée

Après une fusion sur `main`, l'action **Hub** publie l'artefact `nestoria-hub-<version>-linux-arm64` (archive, signature, dossier `deploy/` et script de mesure `scripts/mesure_latence_hub.py`). Depuis un PC :

```bash
gh run download --repo vzwingma/nestoria --name nestoria-hub-<version>-linux-arm64 --dir nestoria
scp -r nestoria pi@<ip-du-pi>:
```

## 2. Installer

Sur le Pi :

```bash
cd ~/nestoria
sudo deploy/installer-hub.sh nestoria-hub-<version>-linux-arm64.tar.gz
systemctl status nestoria-hub nestoria-sim mosquitto
```

Le script vérifie la signature **avant** toute extraction et refuse une archive non signée ou modifiée. Pour le constater (vérification attendue de la story) :

```bash
cp nestoria-hub-<version>-linux-arm64.tar.gz altere.tar.gz && cp nestoria-hub-<version>-linux-arm64.tar.gz.sig altere.tar.gz.sig
printf '\x01' | dd of=altere.tar.gz bs=1 seek=100 count=1 conv=notrunc
sudo deploy/installer-hub.sh altere.tar.gz       # → « signature invalide … installation refusée »
```

Retour arrière : `sudo ln -sfn /opt/nestoria/versions/<ancienne> /opt/nestoria/courant && sudo systemctl restart nestoria-hub nestoria-sim`.

## 3. Émettre un jeton d'administrateur

```bash
export NESTORIA_JETON="$(sudo -u nestoria /opt/nestoria/courant/bin/nestoria-hub jeton emettre \
  --donnees /var/lib/nestoria --sujet vinz --appareil mesure-pi)"
```

Le jeton vaut 90 jours. Ne le collez ni dans un fichier versionné, ni dans une conversation.

## 4. Mesurer la latence sans internet

1. Débranchez le câble internet de la Freebox (le Wi-Fi et le réseau local restent actifs).
2. Sur le Pi :

```bash
python3 ~/nestoria/scripts/mesure_latence_hub.py --host http://127.0.0.1:8080 --runs 100
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/api/v1/equipements   # → 401 sans jeton
curl -s -H "Authorization: Bearer $NESTORIA_JETON" 'http://127.0.0.1:8080/api/v1/journal?limite=5'
```

Attendu : 100 confirmations, p95 ≤ 160 ms (OKR-3), la requête sans jeton refusée, le journal avec heure, auteur, origine, nature et résultat. Pour comparer avec Domoticz dans les mêmes conditions, lancez aussi la mesure depuis le PC (`--host http://<ip-du-pi>:8080`).

Notez le résultat dans la PR ou le fil du projet : il clôt la vérification de la story.
