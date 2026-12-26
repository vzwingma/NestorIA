import { expect, Page, test } from '@playwright/test';

// Story 6.3 : l'application hors de la maison, dans sa version web en ligne :
// vraie règle de sécurité du site, faux Cognito et fausse API distante
// (relais.mjs) devant la maison simulée.
test.use({ baseURL: 'http://localhost:4174', extraHTTPHeaders: {}, viewport: { width: 390, height: 844 }, locale: 'fr-FR' });
test.describe.configure({ mode: 'serial' });

const google = (page: Page) => page.getByRole('button', { name: 'Se connecter avec Google' });
const plan = (page: Page) => page.getByTestId('plan');
const lumiere = (page: Page) => page.getByTestId('tuiles').getByRole('button', { name: /^Lumière du salon,/ });

async function connecter(page: Page) {
  await page.goto('/');
  await google(page).click();
  await expect(plan(page)).toBeVisible();
}

// Aucune pièce n'est ouverte au départ.
const ouvrirSalon = (page: Page) => page.getByRole('button', { name: /^Salon,/ }).click();

const refuser = (page: Page, chemin: string, status: number, motif: string) =>
  page.route(chemin, (route) => route.fulfill({ status, contentType: 'application/problem+json', body: JSON.stringify({ motif }) }));

test('la connexion Google ouvre la maison, sans code dans l’adresse', async ({ page }) => { // E06-REQ-24, 25
  const refus: string[] = [];
  page.on('console', (m) => m.text().includes('Content Security Policy') && refus.push(m.text()));
  await page.goto('/');
  await expect(page.getByLabel("Code d'accès")).toBeHidden();
  await connecter(page);
  await expect(page.getByTestId('a-distance')).toBeVisible();
  await expect(page).toHaveURL('http://localhost:4174/');
  expect(refus).toEqual([]);
  await page.getByRole('tab', { name: 'Réglages' }).click();
  await expect(page.getByTestId('synthese')).toContainText('En ligne, à distance');
  await expect(page.getByTestId('synthese')).toContainText('Hub ');
  await expect(page.getByTestId('acces')).toContainText('Compte Google : connecté');
  await expect(page.getByTestId('acces')).toContainText('essai@example.org');
});

test('une lumière se commande à distance', async ({ page }) => { // E06-REQ-25
  await connecter(page);
  await ouvrirSalon(page);
  const avant = (await lumiere(page).getAttribute('aria-label')) ?? '';
  await lumiere(page).click();
  await expect(lumiere(page)).toHaveAccessibleName(avant.includes('Allumée') ? /Éteinte/ : /Allumée/);
});

test('la connexion est renouvelée sans question après une heure', async ({ page }) => { // E06 AD-17
  await connecter(page);
  // Le jeton d'accès n'est qu'en mémoire : recharger la page oblige à le renouveler.
  for (let i = 0; i < 2; i++) {
    await page.reload();
    await expect(page.getByTestId('a-distance')).toBeVisible();
    await expect(plan(page)).toBeVisible();
  }
});

test('une connexion expirée redemande Google', async ({ page }) => {
  await connecter(page);
  await page.evaluate(() => localStorage.setItem('nestor-ia.google', 'perime'));
  await page.reload();
  await expect(google(page)).toBeVisible();
  await expect(page.getByText(/connexion Google a expiré/)).toBeVisible();
});

test('un compte Google inconnu est refusé avec sa phrase', async ({ page }) => { // E06-REQ-46
  await page.route('**/cognito/oauth2/authorize*', (route) => {
    const q = new URL(route.request().url()).searchParams;
    const erreur = new URLSearchParams({ state: q.get('state') ?? '', error: 'invalid_request', error_description: 'PreSignUp failed with error refus.' });
    return route.fulfill({ status: 302, headers: { Location: `${q.get('redirect_uri')}?${erreur}` } });
  });
  await page.goto('/');
  await google(page).click();
  await expect(page.getByText("Ce compte Google n'a pas accès à NestorIA.")).toBeVisible();
  await expect(google(page)).toBeVisible();
});

test('une réponse d’une autre demande est refusée', async ({ page }) => {
  await page.goto('/connexion?code=vole&state=autre');
  await expect(google(page)).toBeVisible();
  await expect(page).not.toHaveURL(/code=/);
  await expect(plan(page)).toBeHidden();
});

test('hub à mettre à jour : une phrase, aucune lecture automatique', async ({ page }) => { // E05-REQ-43
  let lectures = 0;
  await page.clock.install();
  await page.route('**/api/v1/maison', (route) => {
    lectures++;
    return route.fulfill({ status: 503, contentType: 'application/problem+json', body: '{"motif":"hub_a_mettre_a_jour"}' });
  });
  await page.goto('/');
  await google(page).click();
  await expect(page.getByText("Le hub doit être mis à jour pour l'accès à distance.")).toBeVisible();
  await page.clock.runFor(60_000); // deux fois la période de lecture à distance
  expect(lectures).toBe(1);
  await page.unroute('**/api/v1/maison');
  await page.getByRole('button', { name: 'Réessayer maintenant' }).click();
  await expect(plan(page)).toBeVisible();
});

test('maison coupée d’internet, puis appareil sans réseau', async ({ page }) => { // E06-REQ-46
  test.slow(); // plusieurs lectures à 10 s d'intervalle
  await connecter(page);
  await refuser(page, '**/api/v1/maison', 503, 'hub_injoignable');
  await expect(page.getByText("La maison n'est pas connectée à internet.")).toBeVisible({ timeout: 25_000 });
  await expect(page.getByRole('button', { name: 'Tout éteindre' })).toBeDisabled();
  await page.unroute('**/api/v1/maison');
  await page.route('**/api/v1/maison', (route) => route.abort());
  await expect(page.getByText('Pas de connexion internet.')).toBeVisible({ timeout: 12_000 });
  await page.unroute('**/api/v1/maison');
  await expect(page.getByText('La maison ne répond pas')).toBeHidden({ timeout: 12_000 });
});

test('une commande sans réponse n’est pas renvoyée', async ({ page }) => { // E05 AD-21
  await connecter(page);
  let commandes = 0;
  await page.route('**/commandes', (route) => {
    commandes++;
    return route.fulfill({ status: 504, contentType: 'application/problem+json', body: '{"motif":"sans_reponse"}' });
  });
  await ouvrirSalon(page);
  await lumiere(page).click();
  await expect(page.getByTestId('message')).toContainText('peut-être été exécutée');
  expect(commandes).toBe(1);
});

test('un renouvellement en cours ne sert qu’une fois et n’annule pas la déconnexion', async ({ page }) => { // E06 AD-17
  await connecter(page);
  let renouvellements = 0;
  let liberer = () => {};
  const barriere = new Promise<void>((r) => { liberer = r; });
  await page.route('**/cognito/oauth2/token', async (route) => {
    renouvellements++;
    const reponse = await route.fetch();
    await barriere;
    await route.fulfill({ response: reponse }).catch(() => undefined);
  });
  // La page de fin de session recharge le site : retenue, pour observer l'application.
  await page.route('**/cognito/logout*', (route) => route.fulfill({ status: 204 }));
  await page.reload();
  await page.getByRole('tab', { name: 'Réglages' }).click();
  await expect.poll(() => renouvellements).toBe(1);
  await page.getByRole('button', { name: 'Se déconnecter' }).click();
  await expect(google(page)).toBeVisible();
  const revocation = page.waitForRequest('**/cognito/oauth2/revoke');
  liberer();
  await revocation;
  const reste = await page.evaluate(() => Object.keys(localStorage));
  expect(reste).not.toContain('nestor-ia.google');
  expect(reste).not.toContain('nestor-ia.maison');
  expect(renouvellements).toBe(1);
});

test('une panne de la page de connexion se distingue d’une absence de réseau', async ({ page }) => {
  await connecter(page);
  await page.route('**/cognito/oauth2/token', (route) => route.fulfill({ status: 500, contentType: 'application/json', body: '{"error":"server_error"}' }));
  await page.reload();
  await expect(page.getByText('La connexion Google ne répond pas.')).toBeVisible({ timeout: 15_000 });
});

test('le site refuse un script étranger et une page qui l’encadre', async ({ page, request }) => { // E06 AD-18
  await page.goto('/');
  await expect(google(page)).toBeVisible();
  const execute = await page.evaluate(() => {
    const s = document.createElement('script');
    s.textContent = 'globalThis.intrus = true';
    document.head.append(s);
    return 'intrus' in globalThis;
  });
  expect(execute).toBe(false);
  await expect(page.evaluate(() => fetch('https://exemple.org').then(() => 'parti', () => 'refusé'))).resolves.toBe('refusé');
  expect((await request.get('/')).headers()['content-security-policy']).toContain("frame-ancestors 'none'");
});

test('se déconnecter efface l’accès et le dernier état', async ({ page }) => { // E06 AD-17
  await connecter(page);
  await page.getByRole('tab', { name: 'Réglages' }).click();
  // La page part fermer la session Cognito, puis revient : la recharger pendant
  // ce trajet échouerait.
  const retour = page.waitForEvent('load');
  await page.getByRole('button', { name: 'Se déconnecter' }).click();
  await retour;
  await expect(google(page)).toBeVisible();
  const reste = await page.evaluate(() => Object.keys(localStorage));
  expect(reste).not.toContain('nestor-ia.google');
  expect(reste).not.toContain('nestor-ia.maison');
  await page.reload();
  await expect(google(page)).toBeVisible();
});

test('un scénario se désactive et se réactive à distance', async ({ page }) => { // E06-REQ-39, story 6.8
  await connecter(page);
  await page.getByRole('tab', { name: 'Scénarios' }).click();
  await page.getByRole('button', { name: /, Extinction de 1 h,/ }).click();
  await page.getByRole('button', { name: 'Désactiver', exact: true }).click();
  await expect(page.getByTestId('bandeau-scenarios')).toContainText('1 scénario désactivé');
  await page.getByRole('button', { name: 'Réactiver', exact: true }).click();
  await expect(page.getByTestId('bandeau-scenarios')).not.toContainText('désactivé');
});
