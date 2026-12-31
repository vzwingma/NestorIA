import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  aUnAvant, cheminHistorique, echelle, enCours, instantDe, intervalles, jourDe, moment, parJour, pointsDe, quand, reperes, resumer,
  titreDe, troncons, trous, valeurEcrite, voisine, type Historique,
} from '../src/domaine/historique.ts';

const H = 3_600_000;
const serie = (moy: (number | null)[], extra: object = {}) => ({ serie: 'c.temperature', unite: 'celsius', premiere: null, moy, ...extra }) as never;
const historique = (periode: string, pas: string, de: string, a: string, debuts: string[]) => ({ periode, pas, de, a, debuts, series: [] }) as unknown as Historique;
/** Intervalles d'une heure depuis minuit, à Paris en hiver. */
const heures = (n: number, debut = '2026-01-09T23:00:00Z') => Array.from({ length: n }, (_, i) => new Date(Date.parse(debut) + i * H).toISOString());

test('les dates sont celles de la maison, changements d\'heure compris (E06-REQ-102)', () => {
  assert.equal(jourDe(Date.parse('2026-01-09T23:30:00Z')), '2026-01-10');
  assert.equal(new Date(instantDe('2026-01-10')).toISOString(), '2026-01-09T23:00:00.000Z');
  // 23 heures le jour du passage à l'été, 25 à celui de l'hiver.
  assert.equal(instantDe('2026-03-30') - instantDe('2026-03-29'), 23 * H);
  assert.equal(instantDe('2026-10-26') - instantDe('2026-10-25'), 25 * H);
  const axe = reperes('jour', instantDe('2026-03-29'));
  assert.deepEqual(axe.map((r) => r.texte), ['0 h', '6 h', '12 h', '18 h', '24 h']);
  assert.equal(axe[4].t - axe[0].t, 23 * H);
  assert.equal(axe[1].t - axe[0].t, 5 * H);
});

test('période d\'avant, d\'après, et bornes des flèches (E06-REQ-102)', () => {
  assert.equal(voisine('jour', '2026-03-01', -1), '2026-02-28');
  assert.equal(voisine('semaine', '2026-12-31', -1), '2026-12-21');
  assert.equal(voisine('mois', '2026-03-31', -1), '2026-02-01');
  assert.equal(voisine('annee', '2026-06-15', 1), '2027-01-01');
  assert.equal(titreDe('jour', '2026-12-24'), 'Jeudi 24 décembre 2026');
  assert.equal(titreDe('semaine', '2026-12-24'), 'Semaine du 21 décembre au 27 décembre 2026');
  assert.equal(titreDe('mois', '2026-11-24'), 'Novembre 2026');
  assert.equal(titreDe('annee', '2026-11-24'), '2026');
  const maintenant = Date.parse('2026-12-31T12:00:00Z');
  assert.equal(enCours('jour', '2026-12-31', maintenant), true);
  assert.equal(enCours('jour', '2026-12-30', maintenant), false);
  assert.equal(enCours('annee', '2026-01-01', maintenant), true);
  const depuis = (premiere: string | null) => [serie([], { premiere })];
  assert.equal(aUnAvant('jour', '2026-01-11', depuis('2026-01-10T12:00:00Z')), true);
  assert.equal(aUnAvant('jour', '2026-01-10', depuis('2026-01-10T12:00:00Z')), false);
  assert.equal(aUnAvant('jour', '2026-01-10', depuis(null)), false);
  assert.equal(cheminHistorique(['a.temperature', 'b.temperature'], 'mois', '2026-01-10'), '/historique?series=a.temperature,b.temperature&periode=mois&date=2026-01-10');
});

test('un trou coupe la courbe, une valeur isolée reste un point (E06-REQ-34)', () => {
  const h = historique('jour', 'PT1H', '2026-01-09T23:00:00Z', '2026-01-10T23:00:00Z', heures(6));
  const points = intervalles(h, serie([19, null, null, 20, null, 21]));
  assert.equal(trous(points).length, 2);
  assert.equal(trous(points)[0].a - trous(points)[0].de, 2 * H);
  assert.deepEqual(troncons(points).map((t) => t.length), [1, 1, 1]);
  // Une période en cours : le dernier intervalle ne dépasse pas la fin.
  assert.equal(points[5].a - points[5].de, H);
});

test('le résumé ignore les trous et pèse les durées (E06-REQ-104)', () => {
  const h = historique('jour', 'PT1H', '2026-01-09T23:00:00Z', '2026-01-10T23:00:00Z', heures(3));
  const r = resumer(intervalles(h, serie([18, null, 22], { min: [17.5, null, 21], max: [19, null, 23] })))!;
  assert.equal(r.moy, 20);
  assert.deepEqual([r.min.valeur, r.max.valeur], [17.5, 23]);
  assert.equal(quand(r.min.a, 'jour'), 'à 0:00');
  assert.equal(moment(r.max.a, 'jour'), '2:00');
  assert.equal(resumer(intervalles(h, serie([null, null, null]))), null);
});

test('sur un mois, un point par jour (AD-83)', () => {
  const h = historique('mois', 'PT3H', '2025-12-31T23:00:00Z', '2026-01-31T23:00:00Z',
    Array.from({ length: 24 }, (_, i) => new Date(Date.parse('2025-12-31T23:00:00Z') + i * 3 * H).toISOString()));
  const moy = Array.from({ length: 24 }, (_, i) => (i < 8 ? 20 : i < 16 ? null : 18));
  const jours = pointsDe(h, serie(moy, { min: moy.map((v) => v && v - 1), max: moy.map((v) => v && v + 1) }));
  assert.deepEqual(jours.map((j) => [j.moy, j.min, j.max]), [[20, 19, 21], [null, null, null], [18, 17, 19]]);
  assert.equal(jours[0].a - jours[0].de, 24 * H);
  assert.equal(parJour([]).length, 0);
  // Un jour connu 3 h à 10°, un autre entier à 20° : la moyenne pèse les heures connues.
  const troue = pointsDe(h, serie(moy.map((_, i) => (i === 0 ? 10 : i < 8 || i >= 16 ? null : 20))));
  assert.equal(Math.round(resumer(troue)!.moy * 10) / 10, 18.9);
});

test('l\'échelle ne grossit pas un petit écart (AD-84)', () => {
  const t = echelle([20.1, 20.3], 'celsius');
  assert.ok(t.max - t.min >= 4);
  assert.ok(t.min <= 20.1 && t.max >= 20.3);
  const h = echelle([47, 49], 'pourcent');
  assert.ok(h.max - h.min >= 20);
  assert.deepEqual(echelle([3], 'pourcent', true).traits, [0, 20, 40, 60, 80, 100]);
  assert.equal(valeurEcrite(21.46, 'celsius'), '21,5°');
  assert.equal(valeurEcrite(46.6, 'pourcent'), '47 %');
});
