import { test, expect } from '@playwright/test';

// Story 1.5 « Piloter les vrais équipements Zigbee par deCONZ » : parcours sur
// le faux deCONZ de la pile e2e (nestor-ia-sim deconz). Identifiants :
// tests/config/ ; données du faux : composants/hub/internal/deconz/faux.
// Propre à deCONZ (AD-10) : à supprimer avec l'adaptateur après la bascule.

const SALON = '01a28e1d-9f65-79de-990e-9a89139f2dbb';
const LUMIERE_DECONZ = '01a29939-7590-79cd-85d3-3df55c013a10';
const CLIMAT_DECONZ = '01a29939-761d-75c7-a18f-a6a37fdc401f';
const COMMANDES = `/api/v1/equipements/${LUMIERE_DECONZ}/commandes`;

test.beforeAll(() => {
  if (!process.env.NESTOR_IA_JETON) throw new Error('NESTOR_IA_JETON manquant');
});

test('un administrateur allume puis éteint la lumière deCONZ, et le journal le montre (E01-REQ-35)', async ({ request }) => {
  const lumiere = await (await request.get(`/api/v1/equipements/${LUMIERE_DECONZ}`)).json();
  expect(lumiere).toMatchObject({ protocole: 'deconz', type: 'lumiere', disponibilite: 'disponible' });
  const avant = await (await request.get('/api/v1/journal?limite=2')).json();

  for (const valeur of [true, false]) {
    const r = await request.post(COMMANDES, { data: { capacite: 'marche', valeur } });
    expect(r.status()).toBe(200);
    const corps = await r.json();
    expect(corps.equipement.etat.marche).toBe(valeur);
    expect(corps.delaiMs).toBeGreaterThan(0);
    // Garde-fou du parcours simulé, pas la mesure matérielle ≤ 160 ms (OKR-3).
    expect(corps.delaiMs).toBeLessThan(500);
  }
  const journal = await (await request.get('/api/v1/journal?limite=2')).json();
  expect(journal.entrees).toHaveLength(2);
  [false, true].forEach((valeur, i) => {
    const entree = journal.entrees[i];
    expect(entree).toMatchObject({
      type: 'commande', equipementId: LUMIERE_DECONZ, capacite: 'marche', valeur, resultat: 'succes',
      auteur: { sujet: 'admin-e2e', role: 'admin' }, origine: { canal: 'locale', appareil: 'e2e' },
    });
    expect(avant.entrees).not.toContainEqual(entree);
  });
});

test('la mesure du salon vient du capteur climat deCONZ, sans pression (E01-REQ-51, 52)', async ({ request }) => {
  const { pieces } = await (await request.get('/api/v1/pieces')).json();
  const salon = pieces.find((p: { id: string }) => p.id === SALON);
  expect(salon.mesure).toMatchObject({ equipementId: CLIMAT_DECONZ, temperature: 21.5, humidite: 48 });
  const climat = await (await request.get(`/api/v1/equipements/${CLIMAT_DECONZ}`)).json();
  expect(Object.keys(climat.etat).sort()).toEqual(['humidite', 'temperature']);
});

test('les équipements deCONZ non déclarés sont hors inventaire (E01-REQ-39)', async ({ request }) => {
  const { elements } = await (await request.get('/api/v1/equipements/hors-inventaire')).json();
  const deconz = elements.filter((e: { protocole: string }) => e.protocole === 'deconz');
  expect(deconz.map((e: { uniqueid: string }) => e.uniqueid)).toEqual([
    '00:15:8d:00:00:00:00:05-01',
    '00:17:88:01:00:00:00:06-0b',
  ]);
});
