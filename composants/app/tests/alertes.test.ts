import assert from 'node:assert/strict';
import { test } from 'node:test';
import { reunirOuvertures } from '../src/domaine/alertes.ts';
import { etatMaison, texteBilan } from '../src/domaine/etat.ts';

const fenetre = { id: 'f', nom: 'Fenêtre A', pieceId: 'a', type: 'capteur_ouverture', protocole: 'deconz', disponibilite: 'disponible' } as never;
const alerte = (id: string, type: string, plus: object = {}) =>
  ({ id, type, etat: 'ouverte', gravite: 'alerte', message: `${id}.`, cible: { genre: 'equipement', id: 'f' }, ...plus }) as never;
const oubli = (plus: object = {}) => alerte('oubli', 'ouverture_oubliee', { ouverteLe: '2027-01-01T18:40:00Z', depuis: '2027-01-01T18:25:00Z', rappels: { nombre: 0 }, ...plus });
const passage = (plus: object = {}) => alerte('passage', 'ouverture_maison_vide', { ouverteLe: '2027-01-01T18:25:01Z', depuis: '2027-01-01T18:25:00Z', ...plus });

test('une ouverture maison vide restée ouverte : un seul point, depuis l’ouverture', () => { // E06-REQ-128
  const liste = reunirOuvertures([oubli(), passage()], [fenetre]);
  assert.equal(liste.length, 1);
  assert.equal(liste[0].id, 'oubli'); // « Laisser ouvert » vise cette alerte
  assert.deepEqual(liste[0].rappels, { nombre: 0 });
  assert.equal(liste[0].reunie, 'passage');
  const e = etatMaison([fenetre], liste, [], new Set());
  assert.equal(texteBilan(e.bilan), '1 point à surveiller');
  assert.equal(e.soucis[0].texte, 'Fenêtre A : ouverte maison vide, restée ouverte.');
  assert.equal(e.soucis[0].depuis, '2027-01-01T18:25:00Z');
});

test('l’heure la plus ancienne est gardée, même si une seule est connue', () => {
  const depuis = (a: object, b: object) => reunirOuvertures([oubli(a), passage(b)], [fenetre])[0].depuis;
  assert.equal(depuis({ depuis: '2027-01-01T19:00:00Z' }, {}), '2027-01-01T18:25:00Z');
  assert.equal(depuis({}, { depuis: '2027-01-01T19:00:00Z' }), '2027-01-01T18:25:00Z');
  assert.equal(depuis({ depuis: undefined }, {}), '2027-01-01T18:25:00Z');
});

test('seule, d’une autre ouverture, terminée ou d’un autre type : rien n’est réuni', () => {
  for (const liste of [
    [oubli()],
    [passage()],
    [oubli(), passage({ cible: { genre: 'equipement', id: 'porte' } })],
    [oubli(), passage({ etat: 'resolue' })],
    [passage(), alerte('pile', 'pile_faible')],
  ]) assert.deepEqual(reunirOuvertures(liste, [fenetre]), liste);
});

test('une ouverture oubliée seule dit l’heure de l’ouverture, pas celle de l’alerte', () => {
  assert.equal(etatMaison([fenetre], [oubli()], [], new Set()).soucis[0].depuis, '2027-01-01T18:25:00Z');
});
