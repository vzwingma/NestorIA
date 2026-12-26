import assert from 'node:assert/strict';
import { test } from 'node:test';
import { afficheeALEcran, alerteDe, aRenouveler, etatDesNotifications, proposerCarte } from '../src/domaine/notifications.ts';

const active = { id: 'a', choix: 'activees' as const, adresse: 'x', inscritLe: 1000 };
const jour = 24 * 3600 * 1000;

test('réinscription : adresse changée ou plus d’une semaine', () => {
  assert.equal(aRenouveler(active, 'x', 1000 + jour), false);
  assert.equal(aRenouveler(active, 'y', 1000 + jour), true);
  assert.equal(aRenouveler(active, 'x', 1000 + 7 * jour), true);
  assert.equal(aRenouveler({ id: 'a', choix: 'coupees' }, 'x', jour), false);
});

test('la carte attend un hub réglé et aucun choix', () => {
  assert.equal(proposerCarte(true, { id: 'a' }), true);
  assert.equal(proposerCarte(false, { id: 'a' }), false);
  assert.equal(proposerCarte(true, { id: 'a', choix: 'plus-tard' }), false);
  assert.equal(proposerCarte(true, null), false);
});

test('ligne des Réglages', () => {
  assert.equal(etatDesNotifications(active, 'accordee'), 'activées');
  assert.equal(etatDesNotifications(active, 'refusee'), 'refusées par Android');
  assert.equal(etatDesNotifications({ id: 'a' }, 'accordee'), 'coupées');
});

test('alerte d’une notification appuyée', () => {
  assert.equal(alerteDe(undefined, { alerteId: 'z' }), 'z');
  assert.equal(alerteDe({}, null), undefined);
});

test('application à l’écran : seul l’essai, sans alerte, s’affiche', () => {
  assert.equal(afficheeALEcran({ alerteId: '' }, undefined), true);
  assert.equal(afficheeALEcran({}, { alerteId: 'z' }), false);
});
