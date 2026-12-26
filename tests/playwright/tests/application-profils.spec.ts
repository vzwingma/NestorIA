import { expect, Page, test } from '@playwright/test';

// Story 6.9 : ce que voient l'administrateur, l'utilisateur et l'invité, à la
// maison puis à distance (E06-REQ-87 à 94).
test.use({ baseURL: 'http://localhost:4173', extraHTTPHeaders: {}, viewport: { width: 390, height: 844 }, locale: 'fr-FR' });
test.describe.configure({ mode: 'serial' });

const JETONS = {
  Administrateur: process.env.NESTOR_IA_JETON,
  Utilisateur: process.env.NESTOR_IA_JETON_UTILISATEUR,
  Invité: process.env.NESTOR_IA_JETON_INVITE,
};
type Profil = keyof typeof JETONS;
const LARGE = { width: 1280, height: 800 };
const onglet = (page: Page, nom: string) => page.getByRole('tab', { name: nom });
const lumiere = (page: Page) => page.getByTestId('tuiles').getByRole('button', { name: /^Lumière du salon,/ });

async function relier(page: Page, profil: Profil) {
  await page.addInitScript(() => {
    Object.assign(globalThis, { nestorIaTelephone: { permission: 'accordee', adresse: 'adresse-profils' } });
  });
  await page.goto('/');
  await page.getByLabel("Code d'accès").fill(`nestor-ia:1:${JETONS[profil]}`);
  await page.getByRole('button', { name: 'Relier avec ce code' }).click();
  await expect(page.getByTestId('plan')).toBeVisible();
}

/** Le profil est lu et affiché : à partir de là, les écrans sont les siens. */
async function verifierLeProfil(page: Page, profil: Profil) {
  await onglet(page, 'Réglages').click();
  await expect(page.getByTestId('synthese')).toContainText(profil);
}

/** Les demandes que le hub refuse à ce profil : l'application n'en fait aucune. */
function refus(page: Page): string[] {
  const recus: string[] = [];
  page.on('response', (r) => r.status() === 403 && recus.push(r.url()));
  return recus;
}

async function commanderLaLumiere(page: Page) {
  await onglet(page, 'Maison').click();
  await page.getByTestId('plan').getByRole('button', { name: /^Salon,/ }).click();
  const avant = (await lumiere(page).getAttribute('aria-label')) ?? '';
  await lumiere(page).click();
  await expect(lumiere(page)).toHaveAccessibleName(avant.includes('Allumée') ? /Éteinte/ : /Allumée/);
}

async function verifierLInvite(page: Page) {
  await verifierLeProfil(page, 'Invité');
  await expect(onglet(page, 'Alertes')).toHaveCount(0);
  await expect(onglet(page, 'État')).toHaveCount(0);
  await expect(page.getByTestId('modes').getByLabel(/^Mode : (Normal|Vacances)$/)).toBeVisible();
  await expect(page.getByTestId('modes').getByLabel(/^Été : (Oui|Non)$/)).toBeVisible();
  await expect(page.getByTestId('modes').getByRole('button')).toHaveCount(0);
  await expect(page.getByTestId('notifications')).toHaveCount(0);
  await onglet(page, 'Scénarios').click();
  // La phase en cours et la suivante, puis les changements sur toute la largeur.
  await expect(page.getByTestId(/^phase-/)).toHaveCount(2);
  await expect(page.getByTestId(/^phase-/).first()).toContainText('en cours');
  const changements = page.getByTestId('changements');
  const largeur = (await changements.boundingBox())?.width;
  for (const carte of await changements.getByTestId('scenario').all()) expect((await carte.boundingBox())?.width).toBe(largeur);
  await page.getByTestId('scenario').first().click();
  await expect(page.getByTestId('detail')).toBeVisible();
  await expect(page.getByRole('button', { name: /^(Désactiver|Réactiver)$/ })).toHaveCount(0);
  await page.getByLabel('Fermer le panneau').click({ position: { x: 5, y: 5 } });
  await commanderLaLumiere(page);
}

test('un invité voit et commande la maison, sans alerte ni réglage', async ({ page }) => { // E06-REQ-91 à 94
  const refuses = refus(page);
  await relier(page, 'Invité');
  await verifierLInvite(page);
  await expect(page.getByTestId('carte-notifications')).toHaveCount(0);
  for (const interdit of ['/alertes', '/etat']) {
    await page.goto(interdit);
    await expect(page.getByTestId('plan')).toBeVisible();
  }
  expect(refuses).toEqual([]);
});

test('un utilisateur garde alertes et réglages, sans vue technique', async ({ page }) => { // E06-REQ-90, 94
  const refuses = refus(page);
  await page.setViewportSize(LARGE);
  await relier(page, 'Utilisateur');
  await verifierLeProfil(page, 'Utilisateur');
  const noms = (await page.getByRole('tab').allInnerTexts()).map((t) => t.split('\n').pop());
  expect(noms).toEqual(['Maison', 'Températures', 'Scénarios', 'État', 'Alertes', 'Réglages']); // E06 AD-57
  await expect(page.getByRole('button', { name: 'Vacances' })).toBeEnabled();
  await expect(page.getByTestId('notifications')).toBeVisible();
  await onglet(page, 'Alertes').click();
  await expect(page.getByRole('button', { name: /^Erreurs/ })).toBeVisible();
  await onglet(page, 'État').click();
  await expect(page.getByTestId('bilan')).toBeVisible();
  await expect(page.getByTestId('vues')).toHaveCount(0);
  expect(refuses).toEqual([]);
});

test('un administrateur a tout, vues techniques comprises', async ({ page }) => { // E06-REQ-94
  await page.setViewportSize(LARGE);
  await relier(page, 'Administrateur');
  await verifierLeProfil(page, 'Administrateur');
  await expect(onglet(page, 'Alertes')).toBeVisible();
  await onglet(page, 'État').click();
  await expect(page.getByTestId('vues').getByRole('button', { name: /^Technique/ })).toBeVisible();
});

test('un rôle abaissé ferme la vue technique ouverte', async ({ page }) => { // E06-REQ-94
  await page.setViewportSize(LARGE);
  await relier(page, 'Administrateur');
  await onglet(page, 'État').click();
  await page.getByTestId('vues').getByRole('button', { name: /^Technique/ }).click();
  await expect(page.getByTestId('composant-hub')).toBeVisible();
  // Changer un rôle redémarre le hub : coupure, puis profil relu.
  await page.route('**/api/v1/**', (route) => route.abort());
  await expect(page.getByText('La maison ne répond pas').last()).toBeVisible({ timeout: 20_000 });
  await page.unroute('**/api/v1/**');
  await page.route('**/api/v1/profil', (route) => route.fulfill({ json: { couleur: 'bleu', role: 'utilisateur' } }));
  await expect(page.getByTestId('vues')).toHaveCount(0, { timeout: 20_000 });
  await expect(page.getByTestId('bilan')).toBeVisible();
});

test.describe('à distance', () => {
  test.use({ baseURL: 'http://localhost:4174' });

  test('un compte Google sans profil n\'a pas accès', async ({ page }) => { // E05-REQ-53
    await page.setExtraHTTPHeaders({ 'x-sujet': 'compte-sans-profil' });
    await page.goto('/');
    await page.getByRole('button', { name: 'Se connecter avec Google' }).click();
    await expect(page.getByText("Ce compte Google n'a pas accès à NestorIA.").last()).toBeVisible();
    await expect(page.getByRole('button', { name: 'Se déconnecter de Google' })).toBeVisible();
  });
});
