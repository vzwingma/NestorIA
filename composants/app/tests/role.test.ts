import assert from 'node:assert/strict';
import { test } from 'node:test';
import { etatMaison } from '../src/domaine/etat.ts';
import { lireRole, suffit } from '../src/domaine/role.ts';
import type { Equipement } from '../src/domaine/types.ts';

test('E06 AD-65 : un rôle absent ou inconnu vaut invité', () => {
  for (const v of [undefined, null, '', 'enfant', 'toString', 3]) assert.equal(lireRole(v), null);
  assert.equal(lireRole('admin'), 'admin');
  assert.equal(suffit(null, 'invite'), true);
  assert.equal(suffit(null, 'utilisateur'), false);
  assert.equal(suffit('invite', 'utilisateur'), false);
  assert.equal(suffit('utilisateur', 'utilisateur'), true);
  assert.equal(suffit('utilisateur', 'admin'), false);
  assert.equal(suffit('admin', 'utilisateur'), true);
});

test('E06-REQ-93 : l’invité lit une panne sans qu’on lui parle d’alerte', () => {
  const e = { id: 'a', nom: 'a', protocole: 'deconz', disponibilite: 'injoignable' } as Equipement;
  assert.equal(etatMaison([e], [], [], new Set(), true).soucis[0].texte, 'Ne répond pas');
  assert.match(etatMaison([e], [], [], new Set()).soucis[0].texte, /pas encore d'alerte/);
});
