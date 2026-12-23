import { test, expect } from '@playwright/test';

// Story 3.4 « Piloter les volets et le chauffage selon la phase, le mode et la
// présence », sur la fausse box de la pile e2e. Parité dzVents :
// Device_Mode_Domicile.lua. Identifiants : tests/config/.

const SCENARIO = '01a2a300-0030-7000-8000-000000000030';
const VOLET = '01a29b0c-9000-7000-8000-000000000002';

test.afterAll(async ({ playwright, baseURL }) => {
  const request = await playwright.request.newContext({ baseURL, extraHTTPHeaders: { Authorization: `Bearer ${process.env.NESTOR_IA_JETON}` } });
  await request.put('/api/v1/statuts/ete', { data: { valeur: 'inactif' } });
  await request.dispose();
});

test('activer l’Été baisse le volet, sans internet (E03-REQ-45, 61)', async ({ request }) => {
  const lire = async () => (await (await request.get('/api/v1/scenarios')).json()) as {
    phases: unknown[];
    scenarios: { id: string; actions: { valeurRetenue?: number }[] }[];
  };
  const retenue = async () => (await lire()).scenarios.find((s) => s.id === SCENARIO)?.actions[0].valeurRetenue;
  // Sans heure sûre, rien n'est rejoué.
  test.skip((await lire()).phases.length === 0, 'horloge jamais synchronisée');

  await request.put('/api/v1/statuts/ete', { data: { valeur: 'inactif' } });
  expect(await retenue()).toBeUndefined();
  await request.post(`/api/v1/equipements/${VOLET}/commandes`, { data: { capacite: 'position', valeur: 60 } });
  const position = async () => (await (await request.get(`/api/v1/equipements/${VOLET}`)).json()).etat.position;
  await expect.poll(position, { timeout: 15_000 }).toBe(60);

  await request.put('/api/v1/statuts/ete', { data: { valeur: 'actif' } });
  expect(await retenue()).toBe(10);
  await expect.poll(position, { timeout: 15_000 }).toBe(10);
});
