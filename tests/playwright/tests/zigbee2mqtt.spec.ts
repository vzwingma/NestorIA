import { test, expect } from '@playwright/test';

// Story 4.1 « Basculer les équipements Zigbee sur Zigbee2MQTT », lot 1 : ce
// qu'un administrateur voit sur l'API locale (E04-REQ-06, 07, 11, 13).

test('un administrateur voit Mosquitto et Zigbee2MQTT en service', async ({ request }) => {
  const mesures = async () => {
    const r = await (await request.get('/api/v1/mesures-techniques')).json();
    return r.mesures.filter((m: { cle: string }) => ['mosquitto', 'zigbee2mqtt'].includes(m.cle)).map((m: { etat: string }) => m.etat);
  };
  await expect.poll(mesures, { timeout: 30_000 }).toEqual(['normale', 'normale']);
});

test('un administrateur voit les scénarios du bouton', async ({ request }) => {
  const { scenarios } = await (await request.get('/api/v1/scenarios')).json();
  const simple = scenarios.find((s: { alias: string }) => s.alias === 'bouton-veilleuse');
  expect(simple.quand).toEqual([{ bouton: '01a2a300-0012-7000-8000-000000000012', appui: 'simple' }]);
  expect(simple.actions).toEqual([{ equipementId: '01a2a300-0011-7000-8000-000000000011', inverser: true }]);
});

test('un équipement appairé mais non déclaré est hors inventaire', async ({ request }) => {
  const zigbee = async () => {
    const { elements } = await (await request.get('/api/v1/equipements/hors-inventaire')).json();
    return elements.filter((e: { protocole: string }) => e.protocole === 'zigbee2mqtt').map((e: { uniqueid: string }) => e.uniqueid);
  };
  await expect.poll(zigbee, { timeout: 30_000 }).toEqual(['0x00158d0000000099']);
});
