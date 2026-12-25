import { test, expect, APIRequestContext } from '@playwright/test';

// Story 3.1 « Connaître la phase de la journée et le mode du domicile » :
// parcours d'un administrateur sur l'API locale (E03-REQ-01, 08, 13 à 17, 47 à 49).

const PHASES = ['petit_matin', 'reveil', 'journee', 'soiree', 'nuit'];

const statut = async (request: APIRequestContext, cle: string) => {
  const { statuts } = await (await request.get('/api/v1/statuts')).json();
  return statuts.find((s: { cle: string }) => s.cle === cle);
};

test.afterAll(async ({ playwright, baseURL }) => {
  const request = await playwright.request.newContext({ baseURL, extraHTTPHeaders: { Authorization: `Bearer ${process.env.NESTOR_IA_JETON}` } });
  await request.put('/api/v1/statuts/mode', { data: { valeur: 'normal' } });
  await request.put('/api/v1/statuts/ete', { data: { valeur: 'inactif' } });
  await request.dispose();
});

test('un administrateur voit la phase en cours et la suivante', async ({ request }) => {
  const phase = await statut(request, 'phase');
  // « inconnue » : horloge de la machine jamais synchronisée.
  if (phase.valeur === 'inconnue') {
    expect(phase.prochaine).toBeUndefined();
    return;
  }
  expect(PHASES).toContain(phase.valeur);
  expect(PHASES).toContain(phase.prochaine.valeur);
  expect(Date.parse(phase.prochaine.prevueLe)).toBeGreaterThan(Date.parse(phase.depuis));
});

test('un administrateur passe en Vacances et active l’Été, et le journal le montre', async ({ request }) => {
  for (const [cle, valeur] of [['mode', 'vacances'], ['ete', 'actif']]) {
    const r = await request.put(`/api/v1/statuts/${cle}`, { data: { valeur } });
    expect(r.status()).toBe(200);
    expect(await r.json()).toMatchObject({ cle, valeur });
  }
  expect((await statut(request, 'mode')).valeur).toBe('vacances');
  expect((await statut(request, 'ete')).valeur).toBe('actif');
  const { entrees } = await (await request.get('/api/v1/journal?limite=2')).json();
  expect(entrees.map((e: { action: string; resultat: string }) => `${e.action}:${e.resultat}`)).toEqual(['ete:succes', 'mode:succes']);
});

test('un invité ou une valeur inconnue ne changent rien', async ({ request, baseURL, playwright }) => {
  const avant = (await statut(request, 'mode')).valeur;
  const invite = await playwright.request.newContext({ baseURL, extraHTTPHeaders: { Authorization: `Bearer ${process.env.NESTOR_IA_JETON_INVITE}` } });
  const refus = await invite.put('/api/v1/statuts/mode', { data: { valeur: 'normal' } });
  expect(refus.status()).toBe(403);
  expect((await refus.json()).motif).toBe('role_insuffisant');
  await invite.dispose();

  const inconnue = await request.put('/api/v1/statuts/mode', { data: { valeur: 'ete' } });
  expect(inconnue.status()).toBe(422);
  expect((await inconnue.json()).motif).toBe('valeur_invalide');
  expect((await statut(request, 'mode')).valeur).toBe(avant);
});

test('les jours fériés d’une année se consultent', async ({ request }) => {
  const r = await request.get('/api/v1/configuration/jours-feries?annee=2027');
  expect(r.status()).toBe(200);
  const { joursFeries } = await r.json();
  expect(joursFeries).toHaveLength(11);
  expect(joursFeries).toContainEqual({ date: '2027-05-06', nom: 'Ascension' });
  expect((await request.get('/api/v1/configuration/jours-feries?annee=1900')).status()).toBe(422);
});
