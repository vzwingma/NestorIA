import { expect, test } from '@playwright/test';

// Story 6.6 : « Laisser ouvert » dans l'application, sur une ouverture oubliée
// (E06-REQ-33, 83). La porte-fenêtre du faux deCONZ est laissée ouverte ;
// tests/config/supervision.yaml la surveille (alerte à 3 s, rappels à 6 et 30 s).
test.use({ baseURL: 'http://localhost:4173', extraHTTPHeaders: {}, viewport: { width: 390, height: 844 }, locale: 'fr-FR' });

test('une ouverture oubliée se laisse ouverte, depuis l’onglet État et depuis sa pièce', async ({ page, playwright }) => {
  const deconz = await playwright.request.newContext({ baseURL: process.env.NESTOR_IA_DECONZ_URL });
  const ouvrir = async (open: boolean) =>
    expect((await deconz.post('/controle/sensors/4', { data: { state: { open } } })).status()).toBe(204);
  try {
    await ouvrir(false);
    await page.goto('/');
    await page.getByLabel("Code d'accès").fill(`nestor-ia:1:${process.env.NESTOR_IA_JETON}`);
    await page.getByRole('button', { name: 'Relier avec ce code' }).click();
    await expect(page.getByTestId('plan')).toBeVisible();
    await ouvrir(true);
    await page.getByRole('tab', { name: 'État' }).click();
    const bouton = page.getByRole('button', { name: 'Laisser ouvert' });
    await expect(bouton).toBeVisible({ timeout: 20_000 });
    await bouton.click();
    await expect(page.getByText("Rappels arrêtés jusqu'à la fermeture")).toBeVisible();
    await expect(bouton).toHaveCount(0);

    // Sous l'ouverture, dans sa pièce.
    await page.getByRole('tab', { name: 'Maison' }).click();
    await page.getByTestId('plan').getByRole('button', { name: /^Salon,/ }).click();
    await expect(page.getByTestId('ouvertures')).toContainText("Rappels arrêtés jusqu'à la fermeture");
  } finally {
    await ouvrir(false);
    await deconz.dispose();
  }
});
