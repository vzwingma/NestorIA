import { expect, Page, test } from '@playwright/test';

// Story 6.5 : carte de proposition, ligne des Réglages et ouverture sur une
// alerte, dans la version web avec un téléphone simulé. Un navigateur ne reçoit
// pas de vraie notification : la recette se fait sur les téléphones.
test.use({ baseURL: 'http://localhost:4173', extraHTTPHeaders: {}, viewport: { width: 390, height: 844 }, locale: 'fr-FR' });
test.describe.configure({ mode: 'serial' });

const jeton = () => process.env.NESTOR_IA_JETON ?? '';
const entetes = () => ({ Authorization: `Bearer ${jeton()}` });

async function relier(page: Page) {
  await page.addInitScript(() => {
    Object.assign(globalThis, { nestorIaTelephone: { permission: 'accordee', adresse: 'adresse-playwright' } });
  });
  await page.goto('/');
  await page.getByLabel("Code d'accès").fill(`nestor-ia:1:${jeton()}`);
  await page.getByRole('button', { name: 'Relier avec ce code' }).click();
  await expect(page.getByTestId('plan')).toBeVisible();
}

const actifs = async (page: Page) => {
  const r = await page.request.get('/api/v1/notifications', { headers: entetes() });
  const { appareils } = await r.json();
  return (appareils as { actives: boolean }[]).map((a) => a.actives);
};

test('activer depuis la carte, envoyer un essai, puis couper dans les Réglages', async ({ page }) => {
  await relier(page);
  const carte = page.getByTestId('carte-notifications');
  await carte.getByRole('button', { name: 'Activer' }).click();
  await expect(carte).toBeHidden();
  await expect.poll(() => actifs(page)).toContain(true);

  await page.getByRole('tab', { name: 'Réglages' }).click();
  const ligne = page.getByTestId('notifications');
  await expect(ligne).toContainText('État : activées');
  await ligne.getByRole('button', { name: 'Envoyer un essai' }).click();
  await expect(ligne).toContainText('Notification d’essai envoyée.');
  await ligne.getByRole('button', { name: 'Couper les notifications' }).click();
  await expect(ligne).toContainText('État : coupées');
  await expect.poll(() => actifs(page)).not.toContain(true);
});

test('« Plus tard » ferme la carte', async ({ page }) => {
  await relier(page);
  await page.getByTestId('carte-notifications').getByRole('button', { name: 'Plus tard' }).click();
  await expect(page.getByTestId('carte-notifications')).toBeHidden();
});

test("une notification ouvre l'alerte, ou dit qu'elle n'est plus là", async ({ page }) => {
  await relier(page);
  const r = await page.request.get('/api/v1/alertes?etat=ouverte', { headers: entetes() });
  const [alerte] = (await r.json()).alertes as { id: string; message: string }[];
  if (alerte) {
    await page.goto(`/alertes?alerte=${alerte.id}`);
    await expect(page.getByTestId('alerte-appelee')).toContainText(alerte.message);
  }
  await page.goto('/alertes?alerte=inconnue');
  await expect(page).toHaveURL(/\/etat/); // sur téléphone, les alertes sont là (AD-91)
  await expect(page.getByTestId('annonce')).toHaveText('Cette alerte n’est plus dans la liste.');
});
