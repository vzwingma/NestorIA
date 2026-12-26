// HTTP permis vers le hub, et vers lui seul (E06 AD-6), et autorité de la
// maison admise pour lui seul (E05 AD-53). Fixés à la construction par
// EXPO_PUBLIC_HUB_URL, EXPO_PUBLIC_HUB_HTTPS_URL et NESTOR_IA_AUTORITE.
const { X509Certificate } = require('node:crypto');
const fs = require('node:fs');
const path = require('node:path');
const { withAndroidManifest, withDangerousMod } = require('expo/config-plugins');

/** Ressource brute qui porte le certificat public de l'autorité. */
const RESSOURCE = 'nestor_ia_autorite';

/** Certificat de NESTOR_IA_AUTORITE, remis en forme : il est copié des logs du
 *  hub, parfois sur une seule ligne avec des « \n » écrits. Vide : null. */
function certificat(texte) {
  if (!texte?.trim()) return null;
  const corps = /-----BEGIN CERTIFICATE-----([\s\S]*?)-----END CERTIFICATE-----/.exec(texte)?.[1];
  const base64 = corps?.replaceAll(String.raw`\n`, '').replaceAll(String.raw`\r`, '').replaceAll(/\s/g, '') ?? '';
  const lignes = base64.match(/.{1,64}/g)?.join('\n') ?? '';
  const pem = `-----BEGIN CERTIFICATE-----\n${lignes}\n-----END CERTIFICATE-----\n`;
  try {
    if (new X509Certificate(pem).ca) return pem;
  } catch {
    // Même message qu'un certificat qui n'est pas une autorité.
  }
  throw new Error("NESTOR_IA_AUTORITE n'est pas le certificat d'une autorité (bloc PEM écrit dans les logs du hub)");
}

function hoteDe(adresse) {
  const hote = adresse ? new URL(adresse).hostname : '';
  if (hote && !/^[A-Za-z0-9.-]+$/.test(hote)) throw new Error(`adresse du hub invalide : ${adresse}`);
  return hote;
}

const domaine = (hote, clair, autorite) => {
  const ancres = autorite ? `\n    <trust-anchors>\n      <certificates src="@raw/${RESSOURCE}" />\n    </trust-anchors>` : '';
  return `\n  <domain-config cleartextTrafficPermitted="${clair}">\n    <domain includeSubdomains="false">${hote}</domain>${ancres}\n  </domain-config>`;
};

/** « https » : adresse HTTPS du hub, donnée seulement avec l'autorité. */
function xml(adresse, https) {
  const hote = hoteDe(adresse);
  const sur = hoteDe(https);
  let exceptions = hote ? domaine(hote, true, hote === sur) : '';
  if (sur && sur !== hote) exceptions += domaine(sur, false, true);
  return `<?xml version="1.0" encoding="utf-8"?>\n<network-security-config>\n  <base-config cleartextTrafficPermitted="false" />${exceptions}\n</network-security-config>\n`;
}

module.exports = function reseauHub(config) {
  const avecManifeste = withAndroidManifest(config, (c) => {
    c.modResults.manifest.application[0].$['android:networkSecurityConfig'] = '@xml/network_security_config';
    return c;
  });
  return withDangerousMod(avecManifeste, [
    'android',
    (c) => {
      const res = path.join(c.modRequest.platformProjectRoot, 'app/src/main/res');
      const autorite = certificat(process.env.NESTOR_IA_AUTORITE);
      const https = autorite ? (process.env.EXPO_PUBLIC_HUB_HTTPS_URL ?? '') : '';
      const brut = path.join(res, 'raw', `${RESSOURCE}.pem`);
      fs.rmSync(brut, { force: true });
      if (https) {
        fs.mkdirSync(path.dirname(brut), { recursive: true });
        fs.writeFileSync(brut, autorite);
      }
      fs.mkdirSync(path.join(res, 'xml'), { recursive: true });
      fs.writeFileSync(path.join(res, 'xml', 'network_security_config.xml'), xml(process.env.EXPO_PUBLIC_HUB_URL, https));
      return c;
    },
  ]);
};
module.exports.xml = xml;
module.exports.certificat = certificat;
