import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  aDemander, appareilDeJeton, baseDuJeton, contenuDuCode, echecDAppairage, echecDAssociation, estTelephone, lireCode, nomDeModele, nomDuProfil, sansTelephoneReconnu, typeDeJeton,
} from '../src/domaine/appairage.ts';

const jeton = (typ: string) => `e30.${Buffer.from(JSON.stringify({ typ })).toString('base64url')}.c2ln`;

test('codes : accès provisoire, appairage, saisie à la main', () => { // E06-REQ-26
  assert.deepEqual(lireCode(contenuDuCode(jeton('appairage'))), { genre: 'appairage', valeur: jeton('appairage') });
  assert.deepEqual(lireCode(`nestor-ia:1:${jeton('appareil')}`), { genre: 'jeton', valeur: jeton('appareil') });
  // « appareil inviter » sans « --qr » : le type du jeton le dit.
  assert.equal(lireCode(jeton('appairage'))!.genre, 'appairage');
  assert.equal(lireCode(jeton('appareil'))!.genre, 'jeton');
  for (const c of ['nestor-ia:2:', 'nestor-ia:2:https://exemple.org']) assert.equal(lireCode(c), null);
});

test('le jeton d’un téléphone ne part qu’en HTTPS', () => { // E05 AD-51
  const http = 'http://192.168.1.83:8080';
  const https = 'https://192.168.1.83:8443';
  assert.equal(typeDeJeton(jeton('telephone')), 'telephone');
  assert.equal(typeDeJeton('pas un jeton'), '');
  assert.ok(estTelephone(jeton('telephone')) && !estTelephone(jeton('appareil')));
  assert.equal(baseDuJeton(jeton('telephone'), http, https), https);
  assert.equal(baseDuJeton(jeton('telephone'), http, ''), null);
  assert.equal(baseDuJeton(jeton('telephone'), http, http), null);
  assert.equal(baseDuJeton(jeton('appareil'), http, https), http); // accès provisoire inchangé (INV-1)
});

test('renouvellement une fois par jour', () => { // E05 AD-52
  const jour = 24 * 3600_000;
  assert.ok(aDemander(null, 0));
  assert.ok(!aDemander(1000, 1000 + jour - 1));
  assert.ok(aDemander(1000, 1000 + jour));
  assert.ok(aDemander(5000, 1000)); // horloge reculée
});

test('nom du téléphone et phrases d’échec', () => {
  assert.equal(nomDeModele(' Pixel 10 '), 'Pixel 10');
  assert.equal(Array.from(nomDeModele('é'.repeat(60))).length, 40);
  assert.equal(nomDeModele(undefined), '');
  assert.match(echecDAppairage(null), /demandez-en un nouveau/);
  assert.match(echecDAppairage({ statut: 401, corps: { motif: 'code_invalide' } }), /déjà servi/);
  assert.match(echecDAppairage({ statut: 409, corps: { motif: 'trop_d_appareils' } }), /20/);
  assert.match(echecDAssociation(null), /accès à la maison reste/);
  assert.match(echecDAssociation({ statut: 401, corps: { motif: 'code_invalide' } }), /expiré/);
  assert.match(echecDAssociation({ statut: 409, corps: { motif: 'compte_deja_rattache' } }), /déjà celui/);
});

test('l’identifiant au registre vient du jeton du téléphone', () => { // E05 AD-60
  const avec = (corps: object) => `e30.${Buffer.from(JSON.stringify(corps)).toString('base64url')}.c2ln`;
  assert.equal(appareilDeJeton(avec({ typ: 'telephone', app: 'abc' })), 'abc');
  assert.equal(appareilDeJeton(avec({ typ: 'appareil', app: 'abc' })), null);
  assert.equal(appareilDeJeton(''), null);
});

test('adresse Google affichée, et adultes sans téléphone reconnu', () => { // E05-REQ-82, 83
  assert.equal(nomDuProfil({ alias: 'adulte', courriel: 'a@exemple.test' }), 'a@exemple.test');
  assert.equal(nomDuProfil({ alias: 'adulte' }), 'adulte');
  assert.equal(nomDuProfil(undefined), 'Sans alias');
  const profils = [{ id: '1', alias: 'un' }, { id: '2', alias: 'deux' }, { id: '3', alias: 'tablette' }];
  assert.deepEqual(sansTelephoneReconnu(profils, [{ profilId: '1', reconnu: true }, { profilId: '2' }]), ['deux']);
  assert.deepEqual(sansTelephoneReconnu(profils, [{ profilId: '1', reconnu: true }, { profilId: '2', reconnu: true }]), []);
});
