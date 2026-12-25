import { expect, Page, test } from '@playwright/test';

// Story 6.6 : l'onglet « Températures » et le réglage du chauffage, dans la
// version web de l'application, contre la maison simulée.
test.use({ baseURL: 'http://localhost:4173', extraHTTPHeaders: {}, viewport: { width: 360, height: 780 }, locale: 'fr-FR' });
test.describe.configure({ mode: 'serial' });

const jeton = () => process.env.NESTOR_IA_JETON ?? '';
const THERMOSTAT = '01a29b0c-9000-7000-8000-000000000003';

async function relier(page: Page) {
  await page.goto('/');
  await page.getByLabel("Code d'accès").fill(`nestor-ia:1:${jeton()}`);
  await page.getByRole('button', { name: 'Relier avec ce code' }).click();
  await expect(page.getByTestId('plan')).toBeVisible();
}

const ouvrir = (page: Page) => page.getByRole('tab', { name: 'Températures' }).click();

async function regler(page: Page, valeur: number) {
  const r = await page.request.post(`/api/v1/equipements/${THERMOSTAT}/commandes`, {
    data: { capacite: 'consigne', valeur },
    headers: { Authorization: `Bearer ${jeton()}` },
  });
  expect(r.ok()).toBeTruthy();
}

/** Les consignes envoyées par l'application. */
function commandes(page: Page): number[] {
  const envois: number[] = [];
  page.on('request', (r) => {
    if (r.method() === 'POST' && r.url().includes(`${THERMOSTAT}/commandes`)) envois.push(r.postDataJSON().valeur);
  });
  return envois;
}

const confirmee = (page: Page) =>
  expect(page.getByTestId('etat-consigne')).toHaveText('Consigne confirmée par le thermostat', { timeout: 15000 });

test.beforeEach(async ({ page }) => {
  await relier(page);
  await regler(page, 21);
});

test('la tuile du Salon ouvre l’onglet, qui montre le thermostat et les pièces (E06-REQ-84)', async ({ page }) => {
  await page.getByRole('button', { name: /^Salon,/ }).click();
  await page.getByRole('button', { name: /^Chauffage, / }).click();
  await expect(page.getByTestId('chauffage')).toBeVisible();
  await expect(page.getByTestId('consigne')).toHaveText('21,0°', { timeout: 15000 });
  await expect(page.getByTestId('mesures')).toContainText('Salon');
  await expect(page.getByTestId('mesures')).not.toContainText('Entrée');
  // À 360 px, l'onglet s'abrège au lieu d'être coupé, et se lit en entier (AD-57).
  const nom = page.getByRole('tab', { name: 'Températures' }).getByText('Temp.');
  expect(await nom.evaluate((e) => e.scrollWidth <= e.clientWidth)).toBeTruthy();
});

test('plusieurs appuis font une seule commande, puis le hors gel (E06-REQ-31, 77)', async ({ page }) => {
  await ouvrir(page);
  await expect(page.getByTestId('consigne')).toHaveText('21,0°', { timeout: 15000 });
  const envois = commandes(page);
  for (let i = 0; i < 3; i++) await page.getByRole('button', { name: 'Baisser' }).click();
  await expect(page.getByTestId('consigne')).toHaveText('19,5°');
  await confirmee(page);
  await expect(page.getByTestId('consigne')).toHaveText('19,5°');
  expect(envois).toEqual([19.5]);

  await page.getByRole('button', { name: 'Hors gel, 10°' }).click();
  await expect(page.getByRole('button', { name: 'Hors gel actif' })).toBeDisabled({ timeout: 15000 });
  await confirmee(page);
  expect(envois).toEqual([19.5, 10]);
});

test('le curseur se fait glisser, l’arc seul ne fait rien (AD-52)', async ({ page }) => {
  await ouvrir(page);
  await expect(page.getByTestId('consigne')).toHaveText('21,0°', { timeout: 15000 });
  const envois = commandes(page);
  const c = (await page.getByTestId('cadran').boundingBox())!;
  const centre = { x: c.x + c.width / 2, y: c.y + c.height / 2 };
  // Bout droit de l'arc (30°) : sans le curseur, rien.
  await page.mouse.click(centre.x + 86, centre.y + 86);
  const p = (await page.getByTestId('curseur-consigne').boundingBox())!;
  await page.mouse.move(p.x + p.width / 2, p.y + p.height / 2);
  await page.mouse.down();
  await page.mouse.move(centre.x - 100, centre.y - 70, { steps: 5 });
  await page.mouse.move(centre.x - 122, centre.y, { steps: 5 });
  expect(envois).toEqual([]);
  await page.mouse.up();
  await confirmee(page);
  expect(envois).toEqual([13.5]);
  await expect(page.getByTestId('consigne')).toHaveText('13,5°');
});

/** Le thermostat tel que le hub le donnerait, retouché. */
async function retoucher(page: Page, retouche: (e: Record<string, unknown>) => void) {
  await page.route('**/api/v1/equipements', async (route) => {
    const reponse = await route.fetch();
    const corps = await reponse.json();
    retouche(corps.equipements.find((e: { id: string }) => e.id === THERMOSTAT));
    await route.fulfill({ response: reponse, json: corps });
  });
}

test('quitter l’onglet envoie la valeur affichée (E06-REQ-77)', async ({ page }) => {
  await ouvrir(page);
  await expect(page.getByTestId('consigne')).toHaveText('21,0°', { timeout: 15000 });
  const envois = commandes(page);
  await page.getByRole('button', { name: 'Monter' }).click();
  await page.getByRole('tab', { name: 'Maison' }).click();
  await expect.poll(() => envois, { timeout: 800 }).toEqual([21.5]);
});

test('la demande est montrée, puis l’absence de confirmation (E06-REQ-78, 79)', async ({ page }) => {
  let demande: object | undefined = { capacite: 'consigne', valeur: 19.5, depuis: new Date().toISOString() };
  await retoucher(page, (e) => { e.demande = demande; });
  await ouvrir(page);
  await expect(page.getByTestId('consigne')).toHaveText('19,5°', { timeout: 15000 });
  await expect(page.getByTestId('etat-consigne')).toContainText('En attente du thermostat, réglé sur 21°.');
  demande = undefined;
  await expect(page.getByTestId('etat-consigne')).toHaveText("Le thermostat n'a pas confirmé 19,5°. Il reste réglé sur 21°.", { timeout: 15000 });
});

test('chauffage arrêté ailleurs, et hub sans limites (E06-REQ-80, 82)', async ({ page }) => {
  let sansLimites = false;
  await retoucher(page, (e) => {
    (e.etat as Record<string, unknown>).regime = 'arret';
    if (sansLimites) delete e.limites;
  });
  await ouvrir(page);
  await expect(page.getByTestId('chauffage')).toContainText('Chauffage arrêté depuis l', { timeout: 15000 });
  await expect(page.getByRole('button', { name: 'Monter' })).toBeEnabled();
  sansLimites = true;
  await expect(page.getByRole('button', { name: 'Monter' })).toHaveCount(0, { timeout: 15000 });
  await expect(page.getByRole('button', { name: /^Hors gel/ })).toHaveCount(0);
  await expect(page.getByTestId('consigne')).toHaveText('21,0°');
});

test('maison injoignable : le cadran se lit sans se régler', async ({ page }) => {
  await ouvrir(page);
  await expect(page.getByTestId('consigne')).toHaveText('21,0°', { timeout: 15000 });
  await page.route('**/api/v1/**', (route) => route.abort());
  await expect(page.getByRole('button', { name: 'Monter' })).toBeDisabled({ timeout: 20000 });
});

test('le prochain réglage automatique est annoncé (E06-REQ-81)', async ({ page }) => {
  // La maison simulée n'a pas de scénario de chauffage : la réponse est donnée.
  const prevueLe = new Date(Date.now() + 60_000).toISOString();
  await page.route('**/api/v1/scenarios', (route) =>
    route.fulfill({
      json: {
        phases: [],
        scenarios: [{ id: 'a', nom: 'Soir', etat: 'actif', quand: [], actions: [{ equipementId: THERMOSTAT, valeurRetenue: 19 }], prochaine: { declencheur: 'heure', prevueLe } }],
      },
    }),
  );
  await ouvrir(page);
  await expect(page.getByTestId('reglage-automatique')).toHaveText(/^Réglage automatique (demain )?à \d\d:\d\d : 19°$/);
});

test('sur écran large, les mesures sont sur le plan et le thermostat à droite (E06-REQ-85)', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await ouvrir(page);
  const panneau = page.getByTestId('chauffage');
  await expect(panneau).toBeVisible();
  // L'onglet « Maison » reste monté derrière : seul le plan des mesures compte.
  const plan = page.getByTestId('plan-mesures');
  await expect(plan).toContainText('Salon');
  await expect(plan).toContainText('Humidité');
  const gauche = (await plan.boundingBox())!;
  expect((await panneau.boundingBox())!.x).toBeGreaterThan(gauche.x + gauche.width - 1);
});
