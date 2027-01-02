import { expect, test } from '@playwright/test';

// E09 AD-29 : les demandes d'un assistant n'arrivent que par son canal ; un
// appareil de la maison commande ses volets directement.
test('les routes d’un assistant sont fermées sur le Wi-Fi', async ({ request }) => {
  const appels: [string, object][] = [
    ['volets', { cibleId: '01a29b0c-9000-7000-8000-000000000001', position: 40 }],
    ['volets/confirmation', { code: '0000' }],
  ];
  for (const [chemin, data] of appels) {
    const r = await request.post(`/api/v1/assistant/${chemin}`, { data });
    expect(r.status()).toBe(403);
    expect((await r.json()).motif).toBe('assistant_seulement');
  }
});
