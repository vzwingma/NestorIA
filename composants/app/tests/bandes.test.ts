import assert from 'node:assert/strict';
import { test } from 'node:test';
import { aBandes, bandes, barres, dureeEcrite, etatA, joursDeSemaine, paquets, resumeDeBande, seriesDe, temps } from '../src/domaine/bandes.ts';
import type { Historique, Point } from '../src/domaine/historique.ts';

const M = 60_000;
const points = (...moy: (number | null)[]): Point[] => moy.map((v, i) => ({ de: i * 10 * M, a: (i + 1) * 10 * M, moy: v, min: v, max: v }));
const equipement = (id: string, type: string, capacites: string[], pieceId = 'p') => ({ id, type, capacites, pieceId }) as never;

test('les équipements à bande et leurs séries (E06-REQ-109)', () => {
  const tous = [
    equipement('f', 'capteur_ouverture', ['ouvert']),
    equipement('v', 'volet', ['ouvert', 'position']),
    equipement('l', 'lumiere', ['marche', 'niveau']),
    equipement('t', 'thermostat', ['consigne']),
    equipement('x', 'lumiere', ['marche'], 'ailleurs'),
  ];
  assert.deepEqual(aBandes(tous, 'p').map((e) => e.id), ['l', 'v', 'f']);
  assert.deepEqual(seriesDe(tous[2], 'jour'), { etat: 'l.marche', hauteur: 'l.niveau' });
  assert.deepEqual(seriesDe(tous[1], 'mois'), { etat: 'v.ouvert' });
  assert.deepEqual(paquets(aBandes(tous, 'p').map((e) => seriesDe(e, 'semaine')), 4), [['l.marche', 'l.niveau', 'v.ouvert', 'v.position'], ['f.ouvert']]);
});

test('une bande commence et finit à sa part ; un pas isolé est centré (E06-REQ-109)', () => {
  assert.deepEqual(bandes(points(0, 0.5, 1, 0.2, 0)).map((b) => [b.de / M, b.a / M]), [[15, 32]]);
  assert.deepEqual(bandes(points(0, 0.05, 0)).map((b) => [b.de / M, b.a / M]), [[14.75, 15.25]]);
  assert.equal(bandes(points(null, 0, null)).length, 0);
  // La hauteur suit l'intensité ; celle d'un volet ne compte que le temps ouvert.
  assert.equal(bandes(points(1), points(40))[0].haut, 0.4);
  assert.equal(bandes(points(0.5), points(40), 'volet')[0].haut, 0.8);
  assert.equal(bandes(points(1, 1), points(40, 80)).length, 2);
});

test('durées et textes (E06-REQ-109)', () => {
  assert.equal(dureeEcrite(30_000), 'moins de 10 min');
  assert.equal(dureeEcrite(340 * M), '5 h 40');
  assert.equal(dureeEcrite(40 * M), '40 min');
  assert.equal(dureeEcrite(120 * M), '2 h');
  assert.equal(resumeDeBande('ouverture', points(0, 0.05, 0), [0, 1, 0]), 'Ouverte 1 fois, moins de 10 min');
  assert.equal(resumeDeBande('ouverture', points(0, 0), [0, 0]), 'Pas ouverte');
  assert.equal(resumeDeBande('lumiere', points(1, 1, 1, null)), 'Allumée 30 min');
  assert.equal(resumeDeBande('volet', points(null, null)), 'Pas de donnée');
  assert.equal(temps(points(1, null, 0.5)), 15 * M);
});

test('une semaine jour par jour, puis des heures par jour (AD-88)', () => {
  const jours = joursDeSemaine(Date.parse('2026-03-22T23:00:00Z'));
  assert.equal(jours.length, 7);
  // La semaine du passage à l'heure d'été : le dimanche n'a que 23 heures.
  assert.equal((jours[6].a - jours[6].de) / (60 * M), 23);
  const historique = (periode: string, pas: string, de: string, a: string, debuts: string[]) => ({ periode, pas, de, a, debuts }) as unknown as Historique;
  const debuts = Array.from({ length: 16 }, (_, i) => new Date(Date.parse('2025-12-31T23:00:00Z') + i * 180 * M).toISOString());
  const h = historique('mois', 'PT3H', debuts[0], '2026-01-31T23:00:00Z', debuts);
  const serie = { serie: 'l.marche', unite: 'proportion', premiere: null, moy: debuts.map((_, i) => (i < 8 ? (i < 2 ? 1 : 0) : null)) } as never;
  assert.deepEqual(barres(h, serie).map((b) => b.heures), [6, null]);
  // Une année : un jour entamé, allumé depuis minuit, compte pour sa part et pas pour 24 h de plus.
  const annee = historique('annee', 'P1D', '2025-12-31T23:00:00Z', '2026-12-31T23:00:00Z', ['2025-12-31T23:00:00Z', '2026-01-01T23:00:00Z']);
  const moitie = { serie: 'l.marche', unite: 'proportion', premiere: null, moy: [0.5, 1] } as never;
  const uneHeure = Date.parse('2026-01-02T00:00:00Z');
  assert.equal(barres(annee, moitie, uneHeure)[0].heures, (24 * 13) / 25);
});

test('l’infobulle d’une bande dit ce que le dessin montre (E06-REQ-120)', () => {
  const porte = points(0, 0.05, 0);
  assert.equal(etatA('ouverture', 15 * M, porte), 'Ouverte');
  assert.equal(etatA('ouverture', 11 * M, porte), 'Fermée');
  assert.equal(etatA('volet', 5 * M, points(0.5), points(40)), 'Ouvert à 80 %');
  assert.equal(etatA('lumiere', 5 * M, points(null)), 'pas de donnée');
});
