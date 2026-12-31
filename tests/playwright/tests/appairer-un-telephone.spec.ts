import { expect, test } from '@playwright/test';

// E05-REQ-27, 28, 51 : sans internet, un code comme celui affiché sur le Pi
// s'échange en HTTPS contre l'accès d'un téléphone, qui commande une lumière.
const lumiere = '01a28e1d-9f6a-7b74-b2cd-02d7616c5602';
const https = process.env.NESTOR_IA_URL_HTTPS;
const code = process.env.NESTOR_IA_CODE_APPAIRAGE;

// E05-REQ-54 : l'administrateur choisit une personne, crée un code et relit la
// liste ; un accès provisoire n'a rien à renouveler.
test('créer un code et lister les appareils', async ({ request }) => {
  const { profils } = await (await request.get('/api/v1/profils')).json();
  const soi = profils.find((p: { alias?: string }) => p.alias === 'admin-e2e');
  const cree = await request.post('/api/v1/appareils', { data: { profilId: soi.id } });
  expect(cree.status()).toBe(201);
  const { appareil } = await cree.json();
  const liste = await (await request.get('/api/v1/appareils')).json();
  expect(liste.appareils).toContainEqual(expect.objectContaining({ id: appareil.id, etat: 'attendu' }));
  expect((await request.post('/api/v1/appareils/moi/jeton', { data: {} })).status()).toBe(204);
});

test('appairer un téléphone en HTTPS puis commander', async ({ playwright, request }) => {
  test.skip(!https || !code, 'pile de tests seulement');
  const corps = { code, nom: 'Parcours' };
  const enHttp = await request.post('/api/v1/appareils/echange', { data: corps });
  expect(enHttp.status()).toBe(403);

  const sansJeton = await playwright.request.newContext({ baseURL: https, extraHTTPHeaders: {} });
  const echange = await sansJeton.post('/api/v1/appareils/echange', { data: corps });
  expect(echange.status()).toBe(200);
  const { jeton } = await echange.json();
  expect((await sansJeton.post('/api/v1/appareils/echange', { data: corps })).status()).toBe(401);

  const telephone = await playwright.request.newContext({
    baseURL: https,
    extraHTTPHeaders: { Authorization: `Bearer ${jeton}` },
  });
  await expect
    .poll(async () =>
      (
        await telephone.post(`/api/v1/equipements/${lumiere}/commandes`, {
          data: { capacite: 'marche', valeur: true },
        })
      ).status(),
    )
    .toBe(200);
  expect((await request.get('/api/v1/maison', { headers: { Authorization: `Bearer ${jeton}` } })).status()).toBe(403);
  // E05-REQ-21 : le téléphone appairé obtient un ticket ; il ne s'utilise qu'à
  // distance.
  const ticket = await telephone.post('/api/v1/appareils/moi/association', { data: {} });
  expect(ticket.status()).toBe(201);
  const local = await request.post('/api/v1/comptes/association', { data: { ticket: 'x' } });
  expect((await local.json()).motif).toBe('a_distance_seulement');
  await sansJeton.dispose();
  await telephone.dispose();
});

// E05-REQ-83 : l'adresse Google déclarée se lit à la place de l'alias, par
// l'administrateur seulement.
test('déclarer son adresse Google', async ({ request }) => {
  const courriel = 'parcours@exemple.test';
  const chemin = '/api/v1/profil/courriel';
  const utilisateur = { Authorization: `Bearer ${process.env.NESTOR_IA_JETON_UTILISATEUR}` };
  const invite = { Authorization: `Bearer ${process.env.NESTOR_IA_JETON_INVITE}` };
  expect((await request.put(chemin, { data: { courriel }, headers: utilisateur })).status()).toBe(204);
  expect((await request.put(chemin, { data: { courriel }, headers: invite })).status()).toBe(403);
  expect((await request.put(chemin, { data: { courriel: 'pas-une-adresse' } })).status()).toBe(400);
  const { profils } = await (await request.get('/api/v1/profils')).json();
  expect(profils).toContainEqual(expect.objectContaining({ alias: 'utilisateur-test', courriel }));
  expect((await request.get('/api/v1/profils', { headers: utilisateur })).status()).toBe(403);
});

// E05-REQ-80, 81 : les téléphones appairés par les tests d'intégration comptent
// dans la présence, sans liste ; aucune adresse ne sort.
test('compter les téléphones appairés dans la présence', async ({ request }) => {
  test.skip(!https, 'pile de tests seulement : téléphones reconnus par la fausse Freebox');
  const statuts = await request.get('/api/v1/statuts');
  expect((await statuts.json()).statuts[0].telephones.declares).toBeGreaterThan(0);
  expect((await statuts.text()).toLowerCase()).not.toContain('aa:bb:cc');
});
