import { test, expect } from '@playwright/test';

// Story 1.2 « Piloter des groupes natifs » : parcours d'un administrateur sur
// l'API locale (E01-REQ-12, E01-REQ-14, E01-REQ-48). Identifiants : tests/config/.

const TOUTES = '01a29a9a-0002-7000-8000-000000000002';
const LUMIERE_SALON = '01a28e1d-9f6a-7b74-b2cd-02d7616c5602';

test('un administrateur éteint toutes les lumières, puis en allume une seule', async ({ request }) => {
  const commandes = `/api/v1/groupes/${TOUTES}/commandes`;
  const r = await request.post(commandes, { data: { capacite: 'marche', valeur: false } });
  expect(r.status()).toBe(200);
  const { commandeId, resultats } = await r.json();
  expect(resultats).toHaveLength(3);

  const journal = await (await request.get('/api/v1/journal?limite=4')).json();
  expect(journal.entrees.map((e: { commandeId: string }) => e.commandeId)).toEqual(Array(4).fill(commandeId));

  const seule = await request.post(`/api/v1/equipements/${LUMIERE_SALON}/commandes`, { data: { capacite: 'marche', valeur: true } });
  expect(seule.status()).toBe(200);
  const groupe = await (await request.get(`/api/v1/groupes/${TOUTES}`)).json();
  expect(groupe.etat.marche).toEqual({ valeur: true, mixte: true });
});

test('la liste des groupes donne leurs équipements', async ({ request }) => {
  const r = await request.get('/api/v1/groupes');
  expect(r.status()).toBe(200);
  const { groupes } = await r.json();
  expect(groupes.map((g: { alias: string }) => g.alias)).toEqual(['lumieres-salon', 'toutes-lumieres', 'lumieres-chevet', 'volets-chambre', 'tous-volets']);
});
