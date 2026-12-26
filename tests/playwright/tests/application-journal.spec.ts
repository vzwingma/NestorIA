import { expect, Page, test } from '@playwright/test';

// Story 6.10 : le journal du hub à droite des alertes, pour l'administrateur
// sur grand écran, par le même chemin que le site web (E06-REQ-97 à 100).
test.use({ baseURL: 'http://localhost:4174', extraHTTPHeaders: {}, viewport: { width: 1280, height: 800 }, locale: 'fr-FR' });

const onglet = (page: Page, nom: string) => page.getByRole('tab', { name: nom });
const lignes = (page: Page) => page.getByTestId('ligne-journal');

async function ouvrirLesAlertes(page: Page) {
  await page.goto('/');
  await page.getByRole('button', { name: 'Se connecter avec Google' }).click();
  await expect(page.getByTestId('a-distance')).toBeVisible();
  await onglet(page, 'Alertes').click();
  await expect(page.getByRole('button', { name: /^Erreurs/ })).toBeVisible();
}

test('alertes à gauche, journal à droite, avec la commande qui vient de partir', async ({ page }) => { // E06-REQ-97 à 99
  const recus: string[] = [];
  page.on('response', async (r) => r.url().includes('/journal') && recus.push(await r.text()));
  await page.goto('/');
  await page.getByRole('button', { name: 'Se connecter avec Google' }).click();
  await page.getByTestId('plan').getByRole('button', { name: /^Salon,/ }).click();
  const lumiere = page.getByTestId('tuiles').getByRole('button', { name: /^Lumière du salon,/ });
  const allumer = !(await lumiere.getAttribute('aria-label'))?.includes('Allumée');
  await lumiere.click();
  await expect(lumiere).toHaveAccessibleName(allumer ? /Allumée/ : /Éteinte/);

  await onglet(page, 'Alertes').click();
  const premiere = lignes(page).first();
  await expect(premiere).toContainText(`Lumière du salon : ${allumer ? 'allumée' : 'éteinte'}`);
  await expect(premiere).toContainText('Vous · à distance');
  const [gauche, droite] = [await page.getByTestId('alertes').boundingBox(), await page.getByTestId('journal').boundingBox()];
  expect(gauche!.x + gauche!.width).toBeLessThanOrEqual(droite!.x);
  expect(recus.join('')).not.toMatch(/"(sujet|adresse|appareil)"/);

  const filtres = page.getByTestId('filtres-journal').getByRole('button');
  const largeurs = await filtres.evaluateAll((b) => b.map((x) => x.getBoundingClientRect().width));
  expect(largeurs).toHaveLength(3);
  expect(Math.max(...largeurs) - Math.min(...largeurs)).toBeLessThan(2);
  await page.getByTestId('journal').getByRole('button', { name: 'Commandes' }).click();
  await expect(lignes(page).filter({ hasText: 'Vous · à distance' })).toHaveCount(0);
});

test('journal illisible : c’est dit à droite, les alertes restent', async ({ page }) => { // E06-REQ-100
  await page.route('**/api/v1/journal**', (route) => route.fulfill({ status: 503, json: { motif: 'essai' } }));
  await ouvrirLesAlertes(page);
  await expect(page.getByTestId('journal')).toContainText('Le journal n’a pas pu être lu.');
  await expect(page.getByTestId('alertes')).toBeVisible();
});

test('écran étroit ou utilisateur : les alertes seules, journal jamais demandé', async ({ page }) => { // E06-REQ-97
  let demandes = 0;
  page.on('request', (r) => { if (r.url().includes('/journal')) demandes++; });
  await page.setExtraHTTPHeaders({ 'x-sujet': 'utilisateur-test' });
  await ouvrirLesAlertes(page);
  await onglet(page, 'Réglages').click();
  await expect(page.getByTestId('synthese')).toContainText('Utilisateur');
  await onglet(page, 'Alertes').click();
  await expect(page.getByTestId('journal')).toHaveCount(0);

  await page.setExtraHTTPHeaders({});
  await page.setViewportSize({ width: 390, height: 844 });
  await page.reload();
  await onglet(page, 'Réglages').click();
  await expect(page.getByTestId('synthese')).toContainText('Administrateur');
  await onglet(page, 'État').click(); // sur téléphone, les alertes sont là (AD-91)
  await expect(page.getByRole('button', { name: /^Erreurs/ })).toBeVisible();
  await expect(page.getByTestId('journal')).toHaveCount(0);
  expect(demandes).toBe(0);
});
