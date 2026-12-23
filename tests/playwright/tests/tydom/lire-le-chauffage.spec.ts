import { test, expect } from '@playwright/test';

// Story 2.2 « Piloter le chauffage par Tydom », lot 1 : lecture seule, sur la
// fausse box de la pile e2e. Identifiant : tests/config/.

const THERMOSTAT = '01a29b0c-9000-7000-8000-000000000003';

test('un administrateur lit le chauffage, sans pouvoir encore le commander (E02-REQ-23, 24)', async ({ request }) => {
  await expect
    .poll(async () => (await (await request.get(`/api/v1/equipements/${THERMOSTAT}`)).json()).etat, { timeout: 15_000 })
    .toEqual({ consigne: 21, temperature: 19.5, regime: 'normal' });
  const r = await request.post(`/api/v1/equipements/${THERMOSTAT}/commandes`, { data: { capacite: 'consigne', valeur: 19 } });
  expect(r.status()).toBe(422);
});
