import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  aMontrer, codeDeLAdresse, dateDeFin, DUREES, echecDEchange, enCours, etatInvite, lienInvitation, nomInvite, presentParDefaut, reste, type Invite,
} from '../src/domaine/invites.ts';
import { phraseDeRefus } from '../src/domaine/refus.ts';

const invite: Invite = {
  id: '01a28e1d-9f6a-7b74-b2cd-02d7616c5602', creeLe: '2026-12-25T17:00:00Z', finLe: '2026-12-26T17:00:00Z', present: true, etat: 'actif',
};

test('le code voyage après « # » et se relit une fois arrivé', () => { // E07 AD-1
  const lien = new URL(lienInvitation('https://exemple.test', 'aa.b-b.c_c'));
  assert.equal(lien.pathname + lien.search, '/invitation');
  assert.equal(codeDeLAdresse(lien.pathname, lien.hash), 'aa.b-b.c_c');
  assert.equal(codeDeLAdresse('/', lien.hash), null);
  assert.equal(codeDeLAdresse('/invitation', ''), null);
  assert.equal(codeDeLAdresse('/invitation', '#<script>'), null);
});

test('« Reste à la maison » est proposé jusqu’à une semaine', () => { // E07 AD-6
  assert.deepEqual(DUREES.map((d) => presentParDefaut(d.jours)), [true, true, true, false]);
});

test('temps restant d’un code', () => {
  const fin = '2026-12-25T17:05:00Z';
  assert.equal(reste(fin, Date.parse('2026-12-25T17:00:00Z')), '5:00');
  assert.equal(reste(fin, Date.parse('2026-12-25T17:04:52Z')), '0:08');
  assert.equal(reste(fin, Date.parse(fin)), null);
});

test('états d’un invité', () => {
  assert.equal(etatInvite(invite), `Relié, jusqu'au ${dateDeFin(invite.finLe)}`);
  assert.match(etatInvite({ ...invite, etat: 'attendu' }), /^Pas encore relié/);
  assert.equal(etatInvite({ ...invite, etat: 'retire' }), 'Retiré');
  assert.match(etatInvite({ ...invite, etat: 'termine' }), /^Terminé le .*26 décembre/);
  assert.deepEqual((['attendu', 'actif', 'termine', 'retire'] as const).map((etat) => enCours({ ...invite, etat })), [true, true, false, false]);
  assert.deepEqual([nomInvite(invite), nomInvite({ ...invite, repere: 'Week-end' })], ['Invité', 'Week-end']);
});

test('un invité retiré ne se montre que juste après le geste', () => {
  const autre: Invite = { ...invite, id: '01a28e1d-9f6a-7b74-b2cd-02d7616c5603', etat: 'retire' };
  const ids = (retires: string[]) => aMontrer([invite, autre], new Set(retires)).map((i) => i.id);
  assert.deepEqual(ids([]), [invite.id]);
  assert.deepEqual(ids([autre.id]), [invite.id, autre.id]);
});

test('un code refusé ne se réessaie pas, une maison muette si', () => { // E07-REQ-04
  assert.equal(echecDEchange({ statut: 401, corps: { motif: 'code_invalide' } }).encore, false);
  assert.equal(echecDEchange({ statut: 503, corps: { motif: 'hub_injoignable' } }).encore, true);
  assert.equal(echecDEchange(null).encore, true);
  assert.match(phraseDeRefus(409, 'trop_d_invites')!, /retirez-en un/);
  assert.match(phraseDeRefus(503, 'horloge_non_synchronisee')!, /à l'heure/);
});
