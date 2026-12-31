import { expect, Page, test } from '@playwright/test';

// Story 6.4 : ajouter un téléphone depuis la version web, de bout en bout
// (E06-REQ-36, 27). Le « nouveau téléphone » échange le code en HTTPS, comme
// l'APK.
test.use({ baseURL: 'http://localhost:4173', extraHTTPHeaders: {}, viewport: { width: 390, height: 844 }, locale: 'fr-FR' });

const https = process.env.NESTOR_IA_URL_HTTPS;

async function ouvrirReglages(page: Page, jeton = process.env.NESTOR_IA_JETON ?? '') {
  await page.goto('/');
  await page.getByLabel("Code d'accès").fill(`nestor-ia:1:${jeton}`);
  await page.getByRole('button', { name: 'Relier avec ce code' }).click();
  await expect(page.getByTestId('plan')).toBeVisible();
  await page.getByRole('tab', { name: 'Réglages' }).click();
}

test('un administrateur ajoute un téléphone et le voit dans la liste', async ({ page, playwright }) => {
  // L'adresse Google remplace l'alias du profil (E05-REQ-83).
  const courriel = 'ecran@exemple.test'; // propre à ce parcours : d'autres tests en déclarent pour d'autres personnes
  const declare = await page.request.put('/api/v1/profil/courriel', {
    headers: { Authorization: `Bearer ${process.env.NESTOR_IA_JETON ?? ''}` }, data: { courriel },
  });
  expect(declare.status()).toBe(204);
  await ouvrirReglages(page);
  await page.getByRole('button', { name: 'Ajouter un téléphone' }).click();
  await page.getByTestId('profils').getByRole('button', { name: courriel }).click();
  const reponse = page.waitForResponse((r) => r.url().endsWith('/api/v1/appareils') && r.request().method() === 'POST');
  await page.getByRole('button', { name: 'Afficher le QR code' }).click();
  const { code } = await (await reponse).json();
  await expect(page.getByTestId('qr-code')).toBeVisible();
  await expect(page.getByText(/encore [45]:\d\d/)).toBeVisible();
  // Liste sans code.
  await expect(page.getByTestId('telephones')).not.toContainText(code);
  await expect(page.getByTestId('telephone').filter({ hasText: 'Attendu' }).first()).toBeVisible();

  test.skip(!https, 'pile de tests seulement : échange en HTTPS');
  const nouveau = await playwright.request.newContext({ baseURL: https, extraHTTPHeaders: {} });
  const echange = await nouveau.post('/api/v1/appareils/echange', { data: { code, nom: 'Pixel des parcours' } });
  expect(echange.status()).toBe(200);
  await nouveau.dispose();
  await expect(page.getByText('Téléphone ajouté')).toBeVisible({ timeout: 15_000 });
  await page.getByRole('button', { name: 'Terminé' }).click();
  await expect(page.getByTestId('telephone').filter({ hasText: `Pixel des parcours · ${courriel}` }).first()).toContainText('Relié');
});

test('un utilisateur ne peut pas ajouter de téléphone', async ({ page }) => {
  await ouvrirReglages(page, process.env.NESTOR_IA_JETON_UTILISATEUR ?? '');
  await expect(page.getByTestId('synthese')).toContainText('Utilisateur');
  await expect(page.getByRole('button', { name: 'Ajouter un téléphone' })).toHaveCount(0);
  await expect(page.getByTestId('telephones')).toHaveCount(0);
});
