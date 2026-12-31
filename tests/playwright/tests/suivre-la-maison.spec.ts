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
    .toEqual(['freebox:normale', 'player:normale', 'nas:normale', 'deconz:normale', 'tydom:normale', 'mosquitto:normale', 'zigbee2mqtt:normale', 'raspberry_pi:normale', 'acces_distant:normale', 'notifications:normale', 'historique:normale']);

  const r = await request.get('/api/v1/alertes?etat=ouverte');
  expect(r.status()).toBe(200);
  const { alertes } = await r.json();
  expect(alertes.map((a: { type: string }) => a.type)).not.toContain('internet_coupe');
});

// Story 1.4 « Superviser les équipements » : carte Zigbee et maillage
// (E01-REQ-40, E01-REQ-41).
test('un administrateur voit la carte Zigbee et demande un relevé du maillage', async ({ request }) => {
  await expect
    .poll(async () => (await (await request.get('/api/v1/supervision/zigbee')).json()).maillage?.liens.length ?? 0, { timeout: 90_000 })
    .toBeGreaterThan(0);
  const { pieces } = await (await request.get('/api/v1/supervision/zigbee')).json();
  expect(pieces.length).toBeGreaterThan(0);
  const r = await request.post('/api/v1/supervision/zigbee/maillage');
  expect([202, 409]).toContain(r.status());
});

// Story 8.1 : l'électricité d'un mois, pour un utilisateur, pas pour un invité
// (E08-REQ-06, E08-REQ-07).
test('un utilisateur lit l’électricité du mois, un invité non', async ({ request }) => {
  const lire = (jeton: string | undefined) =>
    request.get('/api/v1/energie?periode=mois&date=2026-11-30', { headers: { Authorization: `Bearer ${jeton}` } });
  const r = await lire(process.env.NESTOR_IA_JETON_UTILISATEUR);
  expect(r.status()).toBe(200);
  const mois = await r.json();
  expect(mois.wh).toHaveLength(30);
  // Rangés par les tests d'intégration, qui passent avant : 2 400 et 4 800 Wh.
  expect(mois.total).toMatchObject({ wh: 7200, eur: 1.68, joursConnus: 2, jours: 30 });
  expect((await lire(process.env.NESTOR_IA_JETON_INVITE)).status()).toBe(403);
});
