import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { test } from 'node:test';

const { xml, certificat } = createRequire(import.meta.url)('../plugins/reseau-hub.js') as {
  xml: (adresse?: string, https?: string) => string;
  certificat: (texte?: string) => string | null;
};

// Certificat public d'une autorité de test, sans clé.
const AUTORITE = `-----BEGIN CERTIFICATE-----
MIIBjTCCATOgAwIBAgIUM2nYqINUb4sgQZbah58PKLJ+twkwCgYIKoZIzj0EAwIw
GzEZMBcGA1UEAwwQQXV0b3JpdGUgZGUgdGVzdDAgFw0yNjEyMjYxNDQ2MjVaGA8y
MTI2MTIwMjE0NDYyNVowGzEZMBcGA1UEAwwQQXV0b3JpdGUgZGUgdGVzdDBZMBMG
ByqGSM49AgEGCCqGSM49AwEHA0IABNCtLPoiDSKnfXbN85GMZBUcwO555qABTYBs
bAwLotcpxUE+FtxbacHJy2AEk1t5SLDO7a4ynNJFB3bNm1RaeTijUzBRMB0GA1Ud
DgQWBBS38hYA3CkOScdYOSjzWLDJfJ1lHjAfBgNVHSMEGDAWgBS38hYA3CkOScdY
OSjzWLDJfJ1lHjAPBgNVHRMBAf8EBTADAQH/MAoGCCqGSM49BAMCA0gAMEUCIQCW
Vj19Jb+jyNFqnFHAO8n7o4iuPS01b63D9aDChDFgRQIgPOFvfO6UZUJG83PvxfAs
RdFClIE98qaUMhSggrkaLEM=
-----END CERTIFICATE-----
`;

// E06 AD-6 : HTTP vers le hub seulement.
test('configuration réseau Android', () => {
  assert.match(xml('http://192.168.1.83:8080'), /cleartextTrafficPermitted="true">\s+<domain includeSubdomains="false">192\.168\.1\.83</);
  assert.doesNotMatch(xml(undefined), /"true"/);
  assert.throws(() => xml('http://a<b'));
});

// E05 AD-53 : l'autorité de la maison n'est admise que pour le hub.
test('autorité admise pour le seul hub', () => {
  const x = xml('http://192.168.1.83:8080', 'https://192.168.1.83:8443');
  assert.equal(x.match(/<domain-config/g)!.length, 1);
  assert.equal(x.match(/nestor_ia_autorite/g)!.length, 1);
  assert.match(x, /192\.168\.1\.83<\/domain>\s+<trust-anchors>\s+<certificates src="@raw\/nestor_ia_autorite" \/>/);
  assert.doesNotMatch(/<base-config[^]*?\/>/.exec(x)![0], /trust-anchors/);
  assert.doesNotMatch(xml('http://192.168.1.83:8080', ''), /trust-anchors/);
  assert.match(xml('http://hub:8080', 'https://192.168.1.83:8443'), /"false">\s+<domain includeSubdomains="false">192\.168\.1\.83/);
});

test('certificat de l’autorité, tel que copié des logs', () => {
  assert.equal(certificat(''), null);
  assert.equal(certificat(undefined), null);
  assert.equal(certificat(AUTORITE), AUTORITE);
  // Sur une ligne, avec des « \n » écrits ou des espaces.
  assert.equal(certificat(AUTORITE.replaceAll('\n', '\\n')), AUTORITE);
  assert.equal(certificat(`autorité créée : ${AUTORITE.replaceAll('\n', ' ')}`), AUTORITE);
  assert.throws(() => certificat('n’importe quoi'));
  assert.throws(() => certificat('-----BEGIN CERTIFICATE-----\nAAAA\n-----END CERTIFICATE-----'));
});
