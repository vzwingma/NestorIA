import { test, expect } from '@playwright/test';

// Story 1.3 « Connaître la présence et la connexion par la Freebox » : parcours
// d'un administrateur sur l'API locale (E01-REQ-18, E01-REQ-49).

test('un administrateur voit la présence, la Freebox, le Player et les alertes', async ({ request }) => {
  await expect
    .poll(async () => (await (await request.get('/api/v1/statuts')).json()).statuts[0].valeur, { timeout: 30_000 })
    .toBe('presents');

  await expect
    .poll(async () => {
      const { mesures } = await (await request.get('/api/v1/mesures-techniques')).json();
      return mesures.map((m: { cle: string; etat: string }) => `${m.cle}:${m.etat}`);
    }, { timeout: 30_000 })
    .toEqual(['freebox:normale', 'player:normale']);

  const r = await request.get('/api/v1/alertes?etat=ouverte');
  expect(r.status()).toBe(200);
  const { alertes } = await r.json();
  expect(alertes.map((a: { type: string }) => a.type)).not.toContain('internet_coupe');
});
