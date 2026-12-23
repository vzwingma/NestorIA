import { test, expect } from '@playwright/test';

// Story 2.2 « Piloter le chauffage par Tydom », sur la fausse box de la pile
// e2e. Identifiant : tests/config/.

const THERMOSTAT = '01a29b0c-9000-7000-8000-000000000003';

test('un administrateur règle la consigne du chauffage (E02-REQ-22, 25, 28)', async ({ request }) => {
  const lire = async () => (await request.get(`/api/v1/equipements/${THERMOSTAT}`)).json();
  const commander = (valeur: number) =>
    request.post(`/api/v1/equipements/${THERMOSTAT}/commandes`, { data: { capacite: 'consigne', valeur } });
  await expect.poll(async () => (await lire()).etat?.temperature, { timeout: 15_000 }).toBe(19.5);
  expect((await commander(9)).status()).toBe(422);
  for (const valeur of [10, 21]) {
    expect([200, 202]).toContain((await commander(valeur)).status());
    await expect.poll(async () => (await lire()).etat.consigne, { timeout: 15_000 }).toBe(valeur);
    expect((await lire()).demande).toBeUndefined();
  }
});
