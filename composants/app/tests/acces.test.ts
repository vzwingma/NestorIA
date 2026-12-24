import assert from 'node:assert/strict';
import { test } from 'node:test';
import { lire, page } from '../outils/preparer-web.mjs';
import { attendUnGeste, causeDe, choisirVoie, estLeHub, INACTIVITE, lireDistant, rythme } from '../src/domaine/acces.ts';
import { coupeesAuMur } from '../src/domaine/affichage.ts';
import { phraseDeRefus, PHRASES_CAUSE } from '../src/domaine/refus.ts';

test('un autre appareil à l’adresse du hub n’est pas pris pour la maison', () => { // E06 AD-15
  assert.ok(estLeHub(404, { motif: 'introuvable' }));
  assert.ok(!estLeHub(200, { motif: 'introuvable' }));
  assert.ok(!estLeHub(404, {}));
});

test('local d’abord, puis AWS, puis rien', () => { // E06-REQ-23
  assert.equal(choisirVoie({ hubReconnu: true, jeton: true, google: true }), 'locale');
  assert.equal(choisirVoie({ hubReconnu: false, jeton: true, google: true }), 'distante');
  assert.equal(choisirVoie({ hubReconnu: true, jeton: false, google: true }), 'distante');
  assert.equal(choisirVoie({ hubReconnu: false, jeton: true, google: false }), 'aucune');
});

test('rythme des lectures', () => { // E06 AD-16
  assert.deepEqual([rythme('locale', false, 0), rythme('locale', true, 0), rythme('locale', false, INACTIVITE)], [5000, 1000, 5000]);
  assert.deepEqual([rythme('distante', false, 0), rythme('distante', true, 0), rythme('distante', true, INACTIVITE)], [10_000, 2000, 60_000]);
});

test('causes d’une maison muette', () => { // E06-REQ-46
  assert.equal(causeDe(null, false), 'sans_reseau');
  assert.equal(causeDe(null, true), 'muette');
  assert.equal(causeDe({ statut: 503, corps: { motif: 'hub_injoignable' } }, false), 'hub_injoignable');
  assert.equal(causeDe({ statut: 503, corps: { motif: 'hub_a_mettre_a_jour' } }, false), 'hub_a_mettre_a_jour');
  assert.equal(causeDe({ statut: 403, corps: { motif: 'role_insuffisant' } }, false), 'compte_inconnu');
  assert.equal(causeDe({ statut: 401, corps: {} }, false), 'muette');
  assert.equal(causeDe({ statut: 0, corps: { motif: 'connexion_indisponible' } }, false), 'connexion_indisponible');
  assert.ok(attendUnGeste('hub_a_mettre_a_jour') && attendUnGeste('compte_inconnu'));
  assert.ok(!attendUnGeste('hub_injoignable') && !attendUnGeste(null));
  assert.equal(new Set(Object.values(PHRASES_CAUSE)).size, 7);
});

test('refus propres au canal distant', () => {
  assert.match(phraseDeRefus(0, 'sans_reseau')!, /rien n'a été envoyé/);
  assert.match(phraseDeRefus(504, 'sans_reponse')!, /peut-être été exécutée/);
  assert.match(phraseDeRefus(503, 'hub_injoignable')!, /rien n'a été envoyé/);
  assert.match(phraseDeRefus(504, 'expiree')!, /trop tard/);
  assert.match(phraseDeRefus(403, 'hors_perimetre_distant')!, /à distance/);
});

test('adresses de l’accès distant', () => {
  const d = { api: 'https://a.exemple.org', connexion: 'https://c.exemple.org', client: 'abc' };
  assert.deepEqual(lireDistant({ ...d, version: 'x' }), d);
  for (const v of [null, {}, { ...d, api: 'http://a.exemple.org' }, { ...d, client: '' }, 'texte']) assert.equal(lireDistant(v), null);
});

test('la page en ligne n’appelle que l’API distante et la connexion', () => { // E06 AD-18
  const d = lire('{"api":"https://a.exemple.org","connexion":"https://c.exemple.org","client":"abc","autre":1}');
  assert.match(page('<html><head></head></html>', d), /content="connect-src 'self' https:\/\/a\.exemple\.org https:\/\/c\.exemple\.org"/);
  assert.throws(() => page('<html></html>', d));
  assert.throws(() => lire('{"api":"https://a.exemple.org\\" onload=","connexion":"https://c","client":"abc"}'));
  assert.throws(() => lire('{"api":"https://a","connexion":"https://c","client":"a b"}'));
});

test('lumières coupées au mur, d’après la carte Zigbee', () => {
  const carte = { pieces: [{ equipements: [{ equipementId: 'a', coupeAuMur: true }, { equipementId: 'b', coupeAuMur: false }] }] } as never;
  assert.deepEqual(coupeesAuMur(carte), ['a']);
  assert.deepEqual(coupeesAuMur(undefined), []);
});
