import { test, expect, APIRequestContext } from '@playwright/test';

// Story 3.2 « Éclairer la maison selon la phase et la présence » : parcours d'un
// administrateur sur l'API locale (E03-REQ-24, 50 à 53, 57).

const DEPART = '01a2a300-0001-7000-8000-000000000001';
const LAMPE = '01a2a300-0010-7000-8000-000000000010';

const scenario = async (request: APIRequestContext, id: string) => {
  const { scenarios } = await (await request.get('/api/v1/scenarios')).json();
  return scenarios.find((s: { id: string }) => s.id === id);
};

test.afterAll(async ({ playwright, baseURL }) => {
  const request = await playwright.request.newContext({ baseURL, extraHTTPHeaders: { Authorization: `Bearer ${process.env.NESTOR_IA_JETON}` } });
  await request.put(`/api/v1/scenarios/${DEPART}/etat`, { data: { valeur: 'actif' } });
  await request.dispose();
});

test('un administrateur voit les phases et les scénarios', async ({ request }) => {
  const r = await request.get('/api/v1/scenarios');
  expect(r.status()).toBe(200);
  const { phases, scenarios } = await r.json();
  // Liste vide : horloge de la machine jamais synchronisée.
  expect([0, 5]).toContain(phases.length);
  expect(scenarios.map((s: { alias: string }) => s.alias)).toContain('lampes-du-soir');
});

test('un administrateur désactive puis réactive un scénario', async ({ request }) => {
  for (const valeur of ['inactif', 'actif']) {
    const r = await request.put(`/api/v1/scenarios/${DEPART}/etat`, { data: { valeur } });
    expect(r.status()).toBe(200);
    expect((await scenario(request, DEPART)).etat).toBe(valeur);
  }
  const { entrees } = await (await request.get('/api/v1/journal?type=commande&limite=1')).json();
  expect(entrees[0]).toMatchObject({ action: 'etat_scenario', scenarioId: DEPART, resultat: 'succes' });
});

test('un enfant ne change pas un scénario', async ({ baseURL, playwright, request }) => {
  const enfant = await playwright.request.newContext({ baseURL, extraHTTPHeaders: { Authorization: `Bearer ${process.env.NESTOR_IA_JETON_ENFANT}` } });
  const refus = await enfant.put(`/api/v1/scenarios/${DEPART}/etat`, { data: { valeur: 'inactif' } });
  expect(refus.status()).toBe(403);
  await enfant.dispose();
  expect((await scenario(request, DEPART)).etat).toBe('actif');
});

test('le départ éteint les lumières, sans internet', async ({ request, playwright }) => {
  const freebox = await playwright.request.newContext({ baseURL: process.env.NESTOR_IA_SIM_FREEBOX_URL });
  // Téléphone déclaré au hub de la pile de tests (docker-compose.e2e.yml).
  const present = { stations: { 'AA:BB:CC:00:00:01': 'telephone-simule' } };
  const marche = async () => (await (await request.get(`/api/v1/equipements/${LAMPE}`)).json()).etat.marche;
  const presence = async () => (await (await request.get('/api/v1/statuts')).json()).statuts[0].valeur;
  try {
    await freebox.post('/controle', { data: present });
    await expect.poll(presence, { timeout: 30_000 }).toBe('presents');
    const allumer = await request.post(`/api/v1/equipements/${LAMPE}/commandes`, { data: { capacite: 'marche', valeur: true } });
    expect(allumer.status()).toBe(200);
    await freebox.post('/controle', { data: { stations: {} } });
    await expect.poll(marche, { timeout: 60_000 }).toBe(false);
    expect((await scenario(request, DEPART)).derniere).toMatchObject({ declencheur: 'presence:absents', resultat: 'succes' });
  } finally {
    await freebox.post('/controle', { data: present });
    await expect.poll(presence, { timeout: 30_000 }).toBe('presents');
    await freebox.dispose();
  }
});
