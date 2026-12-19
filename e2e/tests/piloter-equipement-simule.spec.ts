import { test, expect, request } from '@playwright/test';

// Story 1.1 « Piloter en local un équipement simulé » : parcours d'un
// administrateur sur l'API locale (E01-REQ-48).

test.beforeAll(() => {
  if (!process.env.NESTORIA_JETON) throw new Error('NESTORIA_JETON manquant');
});

test('un administrateur allume puis éteint la lumière du salon, et le journal le montre', async ({ request }) => {
  const liste = await request.get('/api/v1/equipements');
  expect(liste.status()).toBe(200);
  const { equipements } = await liste.json();
  const lumiere = equipements.find((e: { id: string }) => e.id === 'lumiere-salon');
  expect(lumiere).toMatchObject({ piece: 'salon', type: 'lumiere', capacites: ['marche', 'niveau'] });

  for (const valeur of [true, false]) {
    const r = await request.post('/api/v1/equipements/lumiere-salon/commandes', { data: { capacite: 'marche', valeur } });
    expect(r.status()).toBe(200);
    const corps = await r.json();
    expect(corps.equipement.etat.marche).toBe(valeur);
    expect(corps.delaiMs).toBeGreaterThan(0);
  }

  const journal = await (await request.get('/api/v1/journal?limite=2')).json();
  expect(journal.entrees).toHaveLength(2);
  for (const e of journal.entrees) {
    expect(e).toMatchObject({ type: 'commande', equipement: 'lumiere-salon', resultat: 'succes', nature: 'humain', origine: { canal: 'locale' } });
    expect(e.auteur.sujet).toBeTruthy();
  }
});

test('une commande impossible est refusée avec son motif', async ({ request }) => {
  const r = await request.post('/api/v1/equipements/lumiere-salon/commandes', { data: { capacite: 'consigne', valeur: 20 } });
  expect(r.status()).toBe(422);
  expect((await r.json()).motif).toBe('capacite_absente');
});

test('sans jeton, la lumière ne s’allume pas (INV-3)', async ({ baseURL }) => {
  const anonyme = await request.newContext({ baseURL, extraHTTPHeaders: {} });
  const r = await anonyme.post('/api/v1/equipements/lumiere-salon/commandes', { data: { capacite: 'marche', valeur: true } });
  expect(r.status()).toBe(401);
  await anonyme.dispose();
});

test('latence locale : p95 de 50 commandes au plus 160 ms (OKR-3)', async ({ request }) => {
  const delais: number[] = [];
  for (let i = 0; i < 50; i++) {
    const t0 = performance.now();
    const r = await request.post('/api/v1/equipements/lumiere-salon/commandes', { data: { capacite: 'marche', valeur: i % 2 === 0 } });
    expect(r.status()).toBe(200);
    delais.push(performance.now() - t0);
  }
  delais.sort((a, b) => a - b);
  const p95 = delais[Math.ceil(0.95 * delais.length) - 1];
  console.log(`p95 = ${p95.toFixed(1)} ms, médiane = ${delais[delais.length / 2].toFixed(1)} ms`);
  expect(p95).toBeLessThanOrEqual(160);
});
