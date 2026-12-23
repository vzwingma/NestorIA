// HTTP permis vers le hub, et vers lui seul (E06 AD-6). L'adresse est fixée à la
// construction par EXPO_PUBLIC_HUB_URL.
const fs = require('node:fs');
const path = require('node:path');
const { withAndroidManifest, withDangerousMod } = require('expo/config-plugins');

function xml(adresse) {
  const hote = adresse ? new URL(adresse).hostname : '';
  if (hote && !/^[A-Za-z0-9.-]+$/.test(hote)) throw new Error(`adresse du hub invalide : ${adresse}`);
  const exception = hote
    ? `\n  <domain-config cleartextTrafficPermitted="true">\n    <domain includeSubdomains="false">${hote}</domain>\n  </domain-config>`
    : '';
  return `<?xml version="1.0" encoding="utf-8"?>\n<network-security-config>\n  <base-config cleartextTrafficPermitted="false" />${exception}\n</network-security-config>\n`;
}

module.exports = function reseauHub(config) {
  const avecManifeste = withAndroidManifest(config, (c) => {
    c.modResults.manifest.application[0].$['android:networkSecurityConfig'] = '@xml/network_security_config';
    return c;
  });
  return withDangerousMod(avecManifeste, [
    'android',
    (c) => {
      const dossier = path.join(c.modRequest.platformProjectRoot, 'app/src/main/res/xml');
      fs.mkdirSync(dossier, { recursive: true });
      fs.writeFileSync(path.join(dossier, 'network_security_config.xml'), xml(process.env.EXPO_PUBLIC_HUB_URL));
      return c;
    },
  ]);
};
module.exports.xml = xml;
