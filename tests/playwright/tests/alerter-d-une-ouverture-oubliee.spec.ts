import { test, expect, APIRequestContext } from '@playwright/test';

// Story 3.3 « Être alerté d'une ouverture oubliée » (E03-REQ-31 à 34, 72) : la
// porte-fenêtre du faux deCONZ est laissée ouverte. tests/config/supervision.yaml
// la surveille : alerte à 3 s, rappels à 6 et 30 s. INV-1 : pile sans internet.

const CAPTEUR = '01a29939-765e-7abe-8cb3-ada53d70f694';

type Alerte = {
  id: string; type: string; etat: string; gravite: string; depuis?: string; cible?: { id: string };
  rappels?: { nombre: number; prochainLe?: string; arretesLe?: string };
};

// La plus récente alerte d'ouverture oubliée du capteur.
const oubli = async (request: APIRequestContext): Promise<Alerte | undefined> => {
  const { alertes } = await (await request.get('/api/v1/alertes?limite=200')).json();
  return alertes.find((a: Alerte) => a.type === 'ouverture_oubliee' && a.cible?.id === CAPTEUR);
};

const ouvrir = async (deconz: APIRequestContext, open: boolean) =>
  expect((await deconz.post('/controle/sensors/4', { data: { state: { open } } })).status()).toBe(204);

test('une ouverture oubliée alerte, rappelle, se laisse ouverte puis se résout', async ({ request, playwright }) => {
  const deconz = await playwright.request.newContext({ baseURL: process.env.NESTOR_IA_DECONZ_URL });
  try {
    await ouvrir(deconz, false);
    await ouvrir(deconz, true);
    await expect.poll(async () => (await oubli(request))?.etat, { timeout: 20_000 }).toBe('ouverte');
    await expect.poll(async () => (await oubli(request))?.rappels?.nombre, { timeout: 20_000 }).toBeGreaterThan(0);
    const alerte = (await oubli(request))!;
    expect(alerte.gravite).toBe('alerte');
    expect(Date.parse(alerte.depuis!)).not.toBeNaN();

    const r = await request.put(`/api/v1/alertes/${alerte.id}/rappels`, { data: { valeur: 'arretes' } });
    expect(r.status()).toBe(200);
    const arretee: Alerte = await r.json();
    expect(arretee.etat).toBe('ouverte');
    expect(arretee.rappels!.arretesLe).toBeTruthy();
    expect(arretee.rappels!.prochainLe).toBeUndefined();
    const { entrees } = await (await request.get('/api/v1/journal?limite=1')).json();
    expect(entrees[0]).toMatchObject({ action: 'laisser_ouvert', equipementId: CAPTEUR, resultat: 'succes' });

    await ouvrir(deconz, false);
    await expect.poll(async () => (await oubli(request))?.etat, { timeout: 20_000 }).toBe('resolue');
  } finally {
    await ouvrir(deconz, false);
    await deconz.dispose();
  }
});
