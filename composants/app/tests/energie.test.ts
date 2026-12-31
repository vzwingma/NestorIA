import assert from 'node:assert/strict';
import { test } from 'node:test';
import { barres, cheminEnergie, comparer, euros, hier, kwh, parJour, unAnPlusTot, type Energie } from '../src/domaine/energie.ts';
import { instantDe, jourDe, voisine } from '../src/domaine/historique.ts';

/** Une réponse du hub : « wh » jour par jour depuis « de ». */
function mois(de: string, a: string, wh: (number | null)[]): Energie {
  const debuts: string[] = [];
  for (let j = de, i = 0; i < wh.length; j = voisine('jour', j, 1), i++) debuts.push(new Date(instantDe(j)).toISOString());
  return {
    periode: 'mois', pas: 'P1D', de: new Date(instantDe(de)).toISOString(), a: new Date(instantDe(a)).toISOString(), debuts, wh,
    eur: wh.map(() => null), total: { wh: null, eur: null, abonnementEur: null, joursConnus: 0, jours: 0 },
    premiere: null, derniere: null, detailDepuis: null,
  };
}

test('chemin, veille et écritures', () => {
  assert.equal(cheminEnergie('mois', '2026-12-30'), '/energie?periode=mois&date=2026-12-30');
  assert.equal(hier(Date.parse('2026-12-31T23:30:00Z')), '2026-12-31');
  assert.equal(kwh(5240), '5,2 kWh');
  assert.equal(euros(1.2), '1,20 €');
  assert.equal(unAnPlusTot('2026-03-01'), '2025-03-01');
  assert.equal(unAnPlusTot('2028-02-29'), null);
});

test('un mois en cours a tous ses jours, et seuls les jours finis manquent (E08-REQ-10, 12)', () => {
  const r = mois('2026-11-01', '2026-12-01', [1000, null, 3000, null]);
  const b = barres(r, instantDe('2026-11-04', 12));
  assert.equal(b.length, 30);
  assert.deepEqual(b.slice(0, 5).map((x) => x.manque), [false, true, false, false, false]);
});

test('un jour de changement d’heure a 23 ou 25 heures', () => {
  for (const [jour, n] of [['2026-03-29', 23], ['2026-10-25', 25], ['2026-11-02', 24]] as const) {
    const r = { ...mois(jour, voisine('jour', jour, 1), []), periode: 'jour' as const };
    assert.equal(barres(r, instantDe('2026-12-01')).length, n);
  }
});

test('une année a douze barres', () => {
  const r = { ...mois('2026-01-01', '2027-01-01', []), periode: 'annee' as const };
  assert.deepEqual(barres(r, instantDe('2026-03-10')).map((b) => [jourDe(b.de).slice(5), b.manque]).slice(0, 4),
    [['01-01', true], ['02-01', true], ['03-01', false], ['04-01', false]]);
});

test('l’écart porte sur les mêmes jours, connus des deux côtés (E08-REQ-11, 12)', () => {
  const cette = mois('2026-11-01', '2026-12-01', [1100, null, 2200]);
  const derniere = mois('2025-11-01', '2025-12-01', [1000, 5000, 2000, 9000]);
  const c = comparer(barres(cette, instantDe('2026-11-04', 12)), 'mois', parJour([cette]), parJour([derniere]), '2026-11-03');
  // Le 4 n'est pas fini cette année ; le 2 n'a pas de mesure.
  assert.deepEqual(c.avant.slice(0, 4), [1000, null, 2000, null]);
  assert.equal(c.totalAvant, 3000);
  assert.equal(c.ecartPct, 10);

  const rien = comparer(barres(cette, instantDe('2026-11-04', 12)), 'mois', parJour([cette]), new Map(), '2026-11-03');
  assert.equal(rien.ecartPct, null);
  assert.equal(rien.totalAvant, null);
});

test('sur une année, chaque mois additionne ses jours', () => {
  const an = { ...mois('2026-01-01', '2027-01-01', []), periode: 'annee' as const };
  const cette = new Map([['2026-01-01', 100], ['2026-02-01', 300]]);
  const derniere = new Map([['2025-01-01', 100], ['2025-01-02', 50], ['2025-02-01', 200], ['2025-02-05', 999]]);
  const c = comparer(barres(an, instantDe('2026-02-03')), 'annee', cette, derniere, '2026-02-02');
  // Le 2 janvier manque cette année : exclu des deux côtés.
  assert.deepEqual(c.avant.slice(0, 3), [100, 200, null]);
  assert.equal(c.totalAvant, 300);
  assert.equal(c.ecartPct, 33);
});
