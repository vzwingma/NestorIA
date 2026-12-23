import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { test } from 'node:test';

const { xml } = createRequire(import.meta.url)('../plugins/reseau-hub.js') as { xml: (adresse?: string) => string };

// E06 AD-6 : HTTP vers le hub seulement.
test('configuration réseau Android', () => {
  assert.match(xml('http://192.168.1.83:8080'), /cleartextTrafficPermitted="true">\s+<domain includeSubdomains="false">192\.168\.1\.83</);
  assert.doesNotMatch(xml(undefined), /"true"/);
  assert.throws(() => xml('http://a<b'));
});
