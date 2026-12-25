import { test, expect } from '@playwright/test';

// Story 3.5 « Être prévenu d'une ouverture quand la maison est vide »
// (E03-REQ-79, 81) : le téléphone déclaré quitte la Freebox simulée, puis la
// porte-fenêtre du faux deCONZ s'ouvre et se referme. INV-1 : pile sans internet.

const CAPTEUR = '01a29939-765e-7abe-8cb3-ada53d70f694';

type Alerte = { type: string; etat: string; gravite: string; depuis?: string; refermeeLe?: string; rappels?: unknown; cible?: { id: string } };

test('une ouverture maison vide est signalée, puis résolue à la fermeture', async ({ request, playwright }) => {
  const freebox = await playwright.request.newContext({ baseURL: process.env.NESTOR_IA_SIM_FREEBOX_URL });
  const deconz = await playwright.request.newContext({ baseURL: process.env.NESTOR_IA_DECONZ_URL });
  const present = { stations: { 'AA:BB:CC:00:00:01': 'telephone-simule' } };
  const presence = async () => (await (await request.get('/api/v1/statuts')).json()).statuts[0].valeur;
  const ouvrir = async (open: boolean) =>
    expect((await deconz.post('/controle/sensors/4', { data: { state: { open } } })).status()).toBe(204);
  const passage = async (): Promise<Alerte | undefined> => {
    const { alertes } = await (await request.get('/api/v1/alertes?limite=200')).json();
    return alertes.find((a: Alerte) => a.type === 'ouverture_maison_vide' && a.cible?.id === CAPTEUR);
  };
  try {
    await ouvrir(false);
    await freebox.post('/controle', { data: { stations: {} } });
    await expect.poll(presence, { timeout: 60_000 }).toBe('absents');
    await ouvrir(true);
    await expect.poll(async () => (await passage())?.etat, { timeout: 20_000 }).toBe('ouverte');
    expect(await passage()).toMatchObject({ gravite: 'alerte', depuis: expect.any(String) });
    await ouvrir(false);
    await expect.poll(async () => (await passage())?.etat, { timeout: 20_000 }).toBe('resolue');
    const fin = (await passage())!;
    expect(fin.refermeeLe).toBeTruthy();
    expect(fin.rappels).toBeUndefined();
  } finally {
    await ouvrir(false);
    await freebox.post('/controle', { data: present });
    await expect.poll(presence, { timeout: 30_000 }).toBe('presents');
    await freebox.dispose();
    await deconz.dispose();
  }
});
