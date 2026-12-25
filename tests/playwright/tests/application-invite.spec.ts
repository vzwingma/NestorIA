import { Browser, expect, Page, test } from '@playwright/test';

// Epic E07, story 1 : du bouton « Inviter » d'un administrateur à la lampe
// allumée par son invité, dans deux navigateurs, par la fausse API distante.
const SITE = 'http://localhost:4174';
const TELEPHONE = { width: 390, height: 844 };
const GRAND = { width: 1280, height: 800 };
test.use({ baseURL: SITE, extraHTTPHeaders: {}, viewport: GRAND, locale: 'fr-FR' });
test.describe.configure({ mode: 'serial' });

const lumiere = (page: Page) => page.getByTestId('tuiles').getByRole('button', { name: /^Lumière du salon,/ });
const invites = (page: Page) => page.getByTestId('invites');

async function administrer(page: Page) {
  await page.goto('/');
  await page.getByRole('button', { name: 'Se connecter avec Google' }).click();
  await expect(page.getByTestId('plan')).toBeVisible();
  await page.getByRole('tab', { name: 'Réglages' }).click();
  await expect(invites(page)).toBeVisible();
}

/** Crée un invité et rend l'adresse que porte son QR code. */
async function inviter(page: Page, repere: string): Promise<string> {
  await page.getByRole('button', { name: 'Inviter', exact: true }).click();
  await page.getByLabel('Repère').fill(repere);
  const reponse = page.waitForResponse((r) => r.url().endsWith('/api/v1/invites') && r.request().method() === 'POST');
  await page.getByRole('button', { name: 'Afficher le QR code' }).click();
  const { code } = await (await reponse).json();
  await expect(page.getByTestId('qr-code')).toBeVisible();
  return `${SITE}/invitation#${code}`;
}

/** Le téléphone de l'invité : un autre navigateur, sans rien de la famille. */
async function telephone(browser: Browser, viewport = TELEPHONE): Promise<Page> {
  const contexte = await browser.newContext({ baseURL: SITE, viewport, locale: 'fr-FR', extraHTTPHeaders: {} });
  return contexte.newPage();
}

async function retirer(page: Page, repere: string) {
  await invites(page).getByTestId('invite').filter({ hasText: repere }).getByRole('button', { name: 'Retirer' }).click();
  await page.getByRole('button', { name: "Retirer l'accès" }).click();
  await expect(invites(page).getByTestId('invite').filter({ hasText: repere })).toContainText('Retiré');
}

const cadre = async (page: Page, repere: string) => (await page.getByTestId(repere).boundingBox())!;

test('Réglages occupe la largeur, à hauteurs égales, et oublie un invité retiré', async ({ page }) => {
  await administrer(page);
  const [modes, acces, liste] = [await cadre(page, 'modes'), await cadre(page, 'acces'), await cadre(page, 'invites')];
  expect(acces.height).toBeCloseTo(modes.height, 0);
  expect(liste.height).toBeGreaterThanOrEqual(modes.height - 1);
  expect(liste.width).toBeCloseTo(modes.width, 0);
  expect(liste.x + liste.width).toBeGreaterThan(GRAND.width - 40);

  await inviter(page, 'Éphémère');
  await page.getByRole('button', { name: 'Fermer', exact: true }).click();
  const invite = invites(page).getByTestId('invite').filter({ hasText: 'Éphémère' });
  const nouveau = (await invite.getByRole('button', { name: 'Nouveau code' }).boundingBox())!;
  const retrait = (await invite.getByRole('button', { name: 'Retirer' }).boundingBox())!;
  expect(retrait.width).toBeCloseTo(nouveau.width, 0);
  expect((await cadre(page, 'acces')).height).toBeCloseTo(modes.height, 0);
  await retirer(page, 'Éphémère');
  await page.reload();
  await page.getByRole('tab', { name: 'Réglages' }).click();
  await expect(invites(page).getByRole('button', { name: 'Inviter', exact: true })).toBeEnabled();
  await expect(invite).toHaveCount(0);
});

test('un invité scanne le code, allume une lampe, puis perd son accès', async ({ page, browser }) => { // E07-REQ-01 à 04, 07
  test.slow();
  await administrer(page);
  const lien = await inviter(page, 'Essai du parcours');
  const invite = await telephone(browser);
  const refuses: string[] = [];
  invite.on('response', (r) => r.status() === 403 && refuses.push(r.url()));
  await invite.goto(lien);
  await expect(invite.getByTestId('plan')).toBeVisible();
  await expect(invite.getByTestId('fin-invite')).toContainText("Accès invité jusqu'au");
  expect(invite.url()).toBe(`${SITE}/`);
  await expect(page.getByText('Relié', { exact: true })).toBeVisible({ timeout: 15_000 });
  await page.getByRole('button', { name: 'Terminé' }).click();
  await expect(invites(page)).toContainText("Relié, jusqu'au");

  await invite.getByRole('button', { name: /^Salon,/ }).click();
  const avant = (await lumiere(invite).getAttribute('aria-label')) ?? '';
  await lumiere(invite).click();
  await expect(lumiere(invite)).toHaveAccessibleName(avant.includes('Allumée') ? /Éteinte/ : /Allumée/);
  await expect(invite.getByRole('tab', { name: 'Alertes' })).toHaveCount(0);
  await invite.getByRole('tab', { name: 'Réglages' }).click();
  await expect(invite.getByTestId('synthese')).toContainText('Invité');
  await expect(invites(invite)).toHaveCount(0);
  // L'accès reste après un rechargement.
  await invite.reload();
  await expect(invite.getByTestId('synthese')).toContainText('Invité');
  expect(refuses).toEqual([]);

  // Le même code, scanné par un autre téléphone, est refusé.
  const second = await telephone(browser);
  await second.goto(lien);
  await expect(second.getByText(/a déjà servi ou n'est plus valable/)).toBeVisible();
  await expect(second.getByTestId('plan')).toHaveCount(0);

  await retirer(page, 'Essai du parcours');
  await expect(invite.getByText('Votre accès invité est terminé.')).toBeVisible({ timeout: 25_000 });
  const reste = await invite.evaluate(() => Object.keys(localStorage));
  expect(reste).not.toContain('nestor-ia.invite');
  expect(reste).not.toContain('nestor-ia.maison');
});

test('sur un grand écran, l’invité garde une colonne de téléphone', async ({ page, browser }) => { // E07-REQ-08
  await administrer(page);
  const invite = await telephone(browser, GRAND);
  await invite.goto(await inviter(page, 'Grand écran'));
  await expect(invite.getByTestId('fin-invite')).toBeVisible();
  for (const nom of ['Maison', 'Températures', 'État', 'Scénarios', 'Réglages']) {
    await invite.getByRole('tab', { name: nom }).click();
    const boite = await invite.getByTestId('ecrans').boundingBox();
    expect(boite?.width).toBeLessThanOrEqual(480);
    expect(boite?.x).toBeGreaterThanOrEqual(399);
  }
  await page.getByRole('button', { name: 'Terminé' }).click({ timeout: 15_000 });
  await retirer(page, 'Grand écran');
});

test('un navigateur déjà relié demande avant de devenir invité', async ({ page, browser }) => { // E07 AD-2
  await administrer(page);
  const lien = await inviter(page, 'Déjà relié');
  const autre = await telephone(browser);
  await autre.goto('/');
  await autre.getByRole('button', { name: 'Se connecter avec Google' }).click();
  await expect(autre.getByTestId('plan')).toBeVisible();
  await autre.goto(lien);
  await expect(autre.getByText('Ce navigateur a déjà un accès à NestorIA.')).toBeVisible();
  expect(autre.url()).not.toContain('#');
  await autre.getByRole('button', { name: 'Garder mon accès' }).click();
  await expect(autre.getByTestId('plan')).toBeVisible();
  await expect(autre.getByTestId('fin-invite')).toHaveCount(0);
  await page.getByRole('button', { name: 'Fermer', exact: true }).click();
  await retirer(page, 'Déjà relié');
});

test('un utilisateur n’invite personne', async ({ page }) => { // E07-REQ-02
  await page.setExtraHTTPHeaders({ 'x-sujet': 'utilisateur-test' });
  await page.goto('/');
  await page.getByRole('button', { name: 'Se connecter avec Google' }).click();
  await page.getByRole('tab', { name: 'Réglages' }).click();
  await expect(page.getByTestId('synthese')).toContainText('Utilisateur');
  await expect(invites(page)).toHaveCount(0);
});
