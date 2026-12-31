import { test, expect, request } from '@playwright/test';

// Story 1.1 « Piloter en local un équipement simulé » : parcours d'un
// administrateur sur l'API locale (E01-REQ-48). Identifiants : tests/config/.

const SALON = '01a28e1d-9f65-79de-990e-9a89139f2dbb';
const LUMIERE_SALON = '01a28e1d-9f6a-7b74-b2cd-02d7616c5602';
const COMMANDES = `/api/v1/equipements/${LUMIERE_SALON}/commandes`;

test.beforeAll(() => {
  if (!process.env.NESTOR_IA_JETON) throw new Error('NESTOR_IA_JETON manquant');
});

test('un administrateur allume puis éteint la lumière du salon, et le journal le montre', async ({ request }) => {
  const liste = await request.get(`/api/v1/equipements?pieceId=${SALON}`);
  expect(liste.status()).toBe(200);
  const { equipements } = await liste.json();
  const lumiere = equipements.find((e: { id: string }) => e.id === LUMIERE_SALON);
  expect(lumiere).toMatchObject({ alias: 'lumiere-salon', pieceId: SALON, type: 'lumiere', capacites: ['marche', 'niveau'] });

  for (const valeur of [true, false]) {
    const r = await request.post(COMMANDES, { data: { capacite: 'marche', valeur } });
    expect(r.status()).toBe(200);
    const corps = await r.json();
    expect(corps.equipement.etat.marche).toBe(valeur);
    expect(corps.delaiMs).toBeGreaterThan(0);
  }

  const journal = await (await request.get('/api/v1/journal?limite=2')).json();
  expect(journal.entrees).toHaveLength(2);
  for (const e of journal.entrees) {
    expect(e).toMatchObject({ type: 'commande', equipementId: LUMIERE_SALON, resultat: 'succes', nature: 'humain', origine: { canal: 'locale' } });
    expect(e.auteur.sujet).toBeTruthy();
  }
});

test('éteindre garde le niveau, rallumer y revient', async ({ request }) => {
  const commande = async (capacite: string, valeur: unknown) => {
    const r = await request.post(COMMANDES, { data: { capacite, valeur } });
    expect(r.status()).toBe(200);
    return (await r.json()).equipement.etat;
  };
  await commande('niveau', 30);
  expect(await commande('marche', false)).toMatchObject({ marche: false, niveau: 30 });
  expect(await commande('marche', true)).toMatchObject({ marche: true, niveau: 30 });
});

test('la configuration en service se lit pour l’écran technique', async ({ request }) => {
  const r = await request.get('/api/v1/configuration');
  expect(r.status()).toBe(200);
  const { empreinte, fichiers } = await r.json();
  expect(empreinte).toMatch(/^[0-9a-f]{64}$/);
  expect(fichiers.map((f: { nom: string }) => f.nom)).toEqual(['pieces.yaml', 'equipements.yaml', 'groupes.yaml', 'mesures.yaml', 'profils.yaml', 'phases.yaml', 'supervision.yaml', 'scenarios.yaml', 'energie.yaml']);
});

test('une commande impossible est refusée avec son motif', async ({ request }) => {
  const r = await request.post(COMMANDES, { data: { capacite: 'consigne', valeur: 20 } });
  expect(r.status()).toBe(422);
  expect((await r.json()).motif).toBe('capacite_absente');
});

test('une requête mal formée est refusée avec son motif (E01-REQ-69 à 71)', async ({ request }) => {
  const methode = await request.post('/api/v1/pieces');
  expect(methode.status()).toBe(405);
  expect(methode.headers()['allow']).toBe('GET, HEAD');
  const envoyer = (data: string) => request.post(COMMANDES, { data: Buffer.from(data), headers: { 'Content-Type': 'application/json' } });
  const commande = JSON.stringify({ capacite: 'marche', valeur: true });
  for (const [corps, statut, motif] of [[commande + ' '.repeat(5000), 413, 'corps_trop_grand'], [commande + commande, 400, 'requete_invalide']] as const) {
    const r = await envoyer(corps);
    expect(r.status()).toBe(statut);
    expect((await r.json()).motif).toBe(motif);
  }
});

test('sans jeton, la lumière ne s’allume pas (INV-3)', async ({ baseURL }) => {
  const anonyme = await request.newContext({ baseURL, extraHTTPHeaders: {} });
  const r = await anonyme.post(COMMANDES, { data: { capacite: 'marche', valeur: true } });
  expect(r.status()).toBe(401);
  await anonyme.dispose();
});

test('latence locale : p95 de 50 commandes au plus 160 ms (OKR-3)', async ({ request }) => {
  const delais: number[] = [];
  for (let i = 0; i < 50; i++) {
    const t0 = performance.now();
    const r = await request.post(COMMANDES, { data: { capacite: 'marche', valeur: i % 2 === 0 } });
    expect(r.status()).toBe(200);
    delais.push(performance.now() - t0);
  }
  delais.sort((a, b) => a - b);
  const p95 = delais[Math.ceil(0.95 * delais.length) - 1];
  console.log(`p95 = ${p95.toFixed(1)} ms, médiane = ${delais[delais.length / 2].toFixed(1)} ms`);
  expect(p95).toBeLessThanOrEqual(160);
});

test('les équipements hors inventaire se listent, sans commande possible (E01-REQ-39)', async ({ request }) => {
  const r = await request.get('/api/v1/equipements/hors-inventaire');
  expect(r.status()).toBe(200);
  const { elements } = await r.json();
  expect(Array.isArray(elements)).toBe(true);
  for (const e of elements) {
    expect(e).toEqual(expect.objectContaining({ protocole: expect.any(String), uniqueid: expect.any(String), vuLe: expect.any(String) }));
  }
});
