import assert from 'node:assert/strict';
import { test } from 'node:test';
import { bilanAvecAlertes, detailPasserelle, etatMaison, etatPiece, etatPlayer, lignesDePiece, texteBilan } from '../src/domaine/etat.ts';

const eq = (id: string, plus: object = {}) =>
  ({ id, nom: id, pieceId: 'salon', type: 'lumiere', protocole: 'deconz', disponibilite: 'disponible', ...plus }) as never;
const alerte = (id: string, gravite: string, genre = 'equipement') =>
  ({ gravite, message: `alerte ${id}`, ouverteLe: '2026-12-24T10:00:00Z', cible: { genre, id } }) as never;
const mesure = (cle: string, etat?: string) => ({ cle, nom: cle, etat }) as never;
const aucune = new Set<string>();

test('bilan : pannes et points à surveiller, sinon tout va bien', () => {
  const e = etatMaison([eq('a'), eq('b')], [alerte('a', 'erreur'), alerte('b', 'alerte')], [], aucune);
  assert.equal(texteBilan(e.bilan), '1 panne, 1 point à surveiller');
  assert.deepEqual(etatPiece('salon', [eq('a'), eq('b')], e), { niveau: 'panne', texte: '1 panne, 1 à surveiller' });
  assert.equal(texteBilan(etatMaison([eq('a')], [], [], aucune).bilan), 'Tout va bien');
});

test('une alerte sans cible ou sur le NAS n’est pas comptée ici', () => {
  const sansCible = { gravite: 'erreur', message: 'Pi', ouverteLe: '2026-12-24T10:00:00Z' } as never;
  const e = etatMaison([eq('a')], [sansCible, alerte('nas', 'erreur', 'mesure')], [mesure('nas', 'injoignable')], aucune);
  assert.equal(e.bilan.pannes, 0);
});

test('avec les alertes à l’écran, celles d’ailleurs sont comptées une fois (AD-91)', () => {
  const sansCible = { gravite: 'alerte', message: 'Pi', ouverteLe: '2026-12-24T10:00:00Z' } as never;
  const alertes = [sansCible, alerte('nas', 'erreur', 'mesure'), alerte('deconz', 'erreur', 'mesure'), alerte('a', 'erreur')];
  const e = etatMaison([eq('a', { protocole: 'tydom' })], alertes, [mesure('deconz', 'injoignable')], aucune);
  assert.deepEqual(bilanAvecAlertes(e, alertes), { pannes: 3, surveiller: 1 });
});

test('ordre des états d’un équipement', () => {
  const liste = [
    eq('prise', { disponibilite: 'injoignable' }),
    eq('mur', { disponibilite: 'injoignable' }),
    eq('neuf', { disponibilite: 'inconnue' }),
    eq('pile', { disponibilite: 'injoignable' }),
    eq('ok'),
  ];
  const e = etatMaison(liste, [alerte('pile', 'alerte')], [], new Set(['mur']));
  assert.equal(e.equipements.get('prise')!.texte, "Injoignable, pas encore d'alerte");
  assert.equal(e.equipements.get('mur')!.texte, 'Coupée au mur');
  assert.equal(e.equipements.get('neuf')!.texte, 'Pas encore de nouvelles');
  assert.equal(e.equipements.get('pile')!.niveau, 'panne');
  assert.equal(e.equipements.get('ok')!.texte, 'Répond');
  assert.deepEqual(e.bilan, { pannes: 2, surveiller: 1 });
});

test('deCONZ arrêté : une seule panne, ses équipements sans nouvelles, les volets normaux', () => {
  const liste = [eq('a', { disponibilite: 'injoignable' }), eq('b'), eq('volet', { protocole: 'tydom' })];
  const alertes = [alerte('deconz', 'erreur', 'mesure'), alerte('a', 'erreur')];
  const e = etatMaison(liste, alertes, [mesure('deconz', 'injoignable'), mesure('tydom', 'normale')], aucune);
  assert.deepEqual(e.bilan, { pannes: 1, surveiller: 0 });
  assert.equal(e.passerelles[0].texte, 'alerte deconz');
  assert.equal(e.equipements.get('a')!.texte, 'Sans nouvelles');
  assert.equal(e.equipements.get('volet')!.texte, 'Répond');
});

test('Mosquitto arrêté : une panne, les équipements Zigbee2MQTT sans nouvelles', () => {
  // Le hub publie alors les deux mesures injoignables.
  const mesures = [mesure('mosquitto', 'injoignable'), mesure('zigbee2mqtt', 'injoignable')];
  const e = etatMaison([eq('a', { protocole: 'zigbee2mqtt' })], [], mesures, aucune);
  assert.equal(e.bilan.pannes, 1);
  assert.equal(e.equipements.get('a')!.niveau, 'sans');
});

test('une alerte sur un équipement inconnu reste visible et comptée', () => {
  const e = etatMaison([], [alerte('x', 'erreur')], [], aucune);
  assert.equal(e.soucis[0].nom, 'Équipement inconnu');
  assert.equal(e.bilan.pannes, 1);
});

test('télévision', () => {
  assert.equal(etatPlayer([mesure('player', 'normale')])!.texte, 'Répond');
  assert.equal(etatPlayer([mesure('player', 'injoignable')])!.texte, 'Éteint ou en veille');
  assert.equal(etatPlayer([mesure('player')])!.texte, 'Pas encore de nouvelles');
  assert.equal(etatPlayer([mesure('player', 'normale'), mesure('freebox', 'injoignable')])!.texte, 'Sans nouvelles');
  assert.equal(etatPlayer(undefined)!.texte, 'Pas encore lu');
  assert.equal(etatPlayer([]), null);
});

test('dans une pièce, ce qui ne va pas vient d’abord ; la passerelle dit ce qu’elle emporte', () => {
  const liste = [eq('a'), eq('b'), eq('volet', { protocole: 'tydom' })];
  const e = etatMaison(liste, [alerte('b', 'erreur')], [], aucune);
  assert.deepEqual(lignesDePiece('salon', liste, e).map((l) => l.constat.id), ['b', 'a', 'volet']);
  assert.equal(detailPasserelle('deconz', liste), '2 équipements sont sans nouvelles.');
  assert.equal(detailPasserelle('tydom', liste), '1 équipement est sans nouvelles.');
});

test('coupée au mur reste dit avec une alerte ouverte ; une pièce muette ne va pas « bien »', () => {
  const liste = [eq('mur')];
  const e = etatMaison(liste, [alerte('mur', 'alerte')], [], new Set(['mur']));
  assert.deepEqual(lignesDePiece('salon', liste, e).map((l) => l.constat.texte), ['alerte mur', 'Coupée au mur']);
  const neuf = [eq('n', { disponibilite: 'inconnue' })];
  assert.deepEqual(etatPiece('salon', neuf, etatMaison(neuf, [], [], aucune)), { niveau: 'gris', texte: 'Pas encore de nouvelles' });
});
