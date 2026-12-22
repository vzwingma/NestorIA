import { test, expect, type APIRequestContext } from '@playwright/test';

// Story 2.1 « Piloter les volets par Tydom » : parcours d'un administrateur sur
// la fausse box de la pile e2e (nestor-ia-sim tydom). Identifiants :
// tests/config/ ; volets de la box : composants/hub/internal/tydom/faux.

const VOLET = '01a29b0c-9000-7000-8000-000000000001';
const TOUS = '01a29b0c-9000-7000-8000-000000000012';

async function attendrePosition(request: APIRequestContext, position: number) {
  await expect
    .poll(async () => {
      const v = await (await request.get(`/api/v1/equipements/${VOLET}`)).json();
      return { position: v.etat.position, mouvement: v.mouvement };
    }, { timeout: 15_000 })
    .toEqual({ position, mouvement: undefined });
}

const commander = (request: APIRequestContext, capacite: string, valeur: unknown) =>
  request.post(`/api/v1/equipements/${VOLET}/commandes`, { data: { capacite, valeur } });

test('un administrateur règle un volet, le ferme, puis le rouvre à sa position (E02-REQ-01 à 05)', async ({ request }) => {
  for (const [capacite, valeur, cible] of [['position', 40, 40], ['ouvert', false, 0], ['ouvert', true, 40]] as const) {
    const r = await commander(request, capacite, valeur);
    expect([200, 202]).toContain(r.status());
    if (r.status() === 202) expect((await r.json()).equipement.mouvement.cible).toBe(cible);
    await attendrePosition(request, cible);
  }
});

test('fermer tous les volets les ferme chacun, et le groupe le montre (E02-REQ-10)', async ({ request }) => {
  await commander(request, 'position', 60);
  await attendrePosition(request, 60);
  const r = await request.post(`/api/v1/groupes/${TOUS}/commandes`, { data: { capacite: 'ouvert', valeur: false } });
  expect(r.status()).toBe(202);
  const { resultats } = await r.json();
  expect(resultats.map((m: { resultat: string }) => m.resultat)).toEqual(['succes', 'succes']);
  await expect
    .poll(async () => (await (await request.get(`/api/v1/groupes/${TOUS}`)).json()).etat, { timeout: 15_000 })
    .toEqual({ ouvert: { valeur: false, mixte: false }, position: { valeur: 0, mixte: false } });
});

test('une position hors limites est refusée', async ({ request }) => {
  const r = await commander(request, 'position', 101);
  expect(r.status()).toBe(422);
  expect((await r.json()).motif).toBe('valeur_invalide');
});
