import { expect, Page, test } from '@playwright/test';

// Story 6.7 : l'historique des mesures en graphes, dans la version web de
// l'application, contre la maison simulée. Les réponses d'historique sont
// fixes : la base n'a que quelques minutes de mesures.
test.use({ baseURL: 'http://localhost:4173', extraHTTPHeaders: {}, viewport: { width: 1280, height: 800 }, locale: 'fr-FR',
  // Un navigateur d'ailleurs affiche quand même l'heure de la maison.
  timezoneId: 'America/New_York' });
test.describe.configure({ mode: 'serial' });

const JETONS = { admin: process.env.NESTOR_IA_JETON, utilisateur: process.env.NESTOR_IA_JETON_UTILISATEUR, invite: process.env.NESTOR_IA_JETON_INVITE };

async function relier(page: Page, profil: keyof typeof JETONS = 'admin') {
  await page.goto('/');
  await page.getByLabel("Code d'accès").fill(`nestor-ia:1:${JETONS[profil]}`);
  await page.getByRole('button', { name: 'Relier avec ce code' }).click();
  await expect(page.getByTestId('plan')).toBeVisible();
}

const onglet = (page: Page, nom: string) => page.getByRole('tab', { name: nom });
const HEURE = 3_600_000;

/** Une journée d'il y a longtemps, avec 12 h sans mesure si « troue ». */
function reponse(url: URL, troue: boolean) {
  const periode = url.searchParams.get('periode')!;
  const de = Date.parse('2026-01-09T23:00:00Z');
  const pas = periode === 'jour' ? HEURE : 24 * HEURE;
  const n = periode === 'jour' ? 24 : 7;
  const series = url.searchParams.get('series')!.split(',').map((serie, rang) => {
    const unite = /temperature|consigne/i.test(serie) ? 'celsius' : 'pourcent';
    const moy = Array.from({ length: n }, (_, i) => {
      if (troue && i >= n / 4 && i < (3 * n) / 4) return null;
      if (serie.endsWith('.consigne')) return i < n / 2 ? 19 : 21;
      return (unite === 'celsius' ? 19 : 45) + rang + (i % 5) / 10;
    });
    return { serie, unite, premiere: '2026-01-01T00:00:00Z', moy, min: moy, max: moy };
  });
  return {
    periode, de: new Date(de).toISOString(), a: new Date(de + n * pas).toISOString(), pas: periode === 'jour' ? 'PT1H' : 'P1D',
    debuts: Array.from({ length: n }, (_, i) => new Date(de + i * pas).toISOString()), series,
  };
}

/** Répond à la place de la base, et retient les demandes. */
async function historique(page: Page, troue = false) {
  const demandes: URL[] = [];
  await page.route('**/api/v1/historique?**', (route) => {
    const url = new URL(route.request().url());
    demandes.push(url);
    return route.fulfill({ json: reponse(url, troue) });
  });
  return demandes;
}

async function ouvrirLaPremierePiece(page: Page) {
  await onglet(page, 'Températures').click();
  await page.getByTestId('plan-mesures').getByRole('button', { name: /voir l'historique/ }).first().click();
  await expect(page.getByTestId('historique')).toBeVisible();
}

test('une pièce du plan ouvre ses courbes du jour, lisibles au doigt (E06-REQ-101, 103, 104)', async ({ page }) => {
  const demandes = await historique(page);
  await relier(page);
  await ouvrirLaPremierePiece(page);
  const temperature = page.getByTestId('graphe-Température');
  await expect(temperature).toContainText('Min 19°');
  await expect(temperature).toContainText('Max 19,4°');
  await expect(page.getByTestId('graphe-Humidité')).toContainText('Moy. 45 %');
  expect(demandes.map((u) => u.searchParams.get('periode'))).toEqual(['jour', 'jour']);

  // Pointer un graphe écrit l'heure et la valeur sur les deux.
  const zone = temperature.getByRole('img').first();
  const boite = (await zone.boundingBox())!;
  await page.mouse.move(boite.x + boite.width / 2, boite.y + boite.height / 2);
  await expect(temperature.getByTestId('lecture')).toHaveText(/^\d{1,2}:00, \d+(,\d)?°$/);
  await expect(page.getByTestId('graphe-Humidité').getByTestId('lecture')).toHaveText(/^\d{1,2}:00, \d+ %$/);

  await page.getByRole('button', { name: 'Retour' }).click();
  await expect(page.getByTestId('plan-mesures')).toBeVisible();
});

test('les périodes, les flèches et la comparaison (E06-REQ-102, 105)', async ({ page }) => {
  const demandes = await historique(page);
  await relier(page);
  await ouvrirLaPremierePiece(page);
  await expect(page.getByTestId('graphe-Température')).toBeVisible();
  await expect(page.getByRole('button', { name: 'Suivant ›' })).toBeDisabled();
  await expect(page.getByRole('button', { name: 'Actualiser' })).toBeVisible();
  await page.getByRole('button', { name: '‹ Précédent' }).click();
  await expect(page.getByRole('button', { name: 'Suivant ›' })).toBeEnabled();
  await page.getByRole('button', { name: 'Semaine' }).click();
  await expect(page.getByTestId('periode')).toContainText('Semaine du');
  await expect.poll(() => demandes.at(-1)?.searchParams.get('periode')).toBe('semaine');

  await page.getByRole('switch', { name: 'Comparer aux autres pièces' }).click();
  await expect(page.getByTestId('graphe-Température')).toContainText('autres pièces en gris');
  await expect.poll(() => demandes.at(-1)?.searchParams.get('series')?.split(',').length).toBeGreaterThan(1);
  // Une autre pièce choisie : elle passe devant, les autres restent en gris.
  const premiere = demandes.at(-1)!.searchParams.get('series')!.split(',')[0];
  await page.getByTestId('sujets').getByRole('button').nth(1).click();
  await expect.poll(() => demandes.at(-1)?.searchParams.get('series')?.split(',')[0]).not.toBe(premiere);
});

test('« Précédent » s’arrête à la première mesure (E06-REQ-102)', async ({ page }) => {
  await page.route('**/api/v1/historique?**', (route) => {
    const corps = reponse(new URL(route.request().url()), false);
    for (const s of corps.series) s.premiere = new Date().toISOString();
    return route.fulfill({ json: corps });
  });
  await relier(page);
  await ouvrirLaPremierePiece(page);
  await expect(page.getByTestId('graphe-Température')).toBeVisible();
  await expect(page.getByRole('button', { name: '‹ Précédent' })).toBeDisabled();
});

test('un trou se voit, et le chauffage montre la consigne (E06-REQ-34, 106)', async ({ page }) => {
  const demandes = await historique(page, true);
  await relier(page);
  await ouvrirLaPremierePiece(page);
  const temperature = page.getByTestId('graphe-Température');
  await expect(temperature.getByTestId('trou')).toHaveCount(1);
  await expect(temperature).toContainText('Pas de donnée');

  await page.getByRole('button', { name: 'Retour' }).click();
  await page.getByRole('button', { name: "Voir l'historique", exact: true }).click();
  await expect(page.getByTestId('graphe-Chauffage')).toBeVisible();
  await expect(page.getByTestId('historique')).toContainText('Pointillés : consigne.');
  expect(demandes.at(-1)?.searchParams.get('series')).toMatch(/\.temperature,.*\.consigne$/);
});

test('historique injoignable ou hub ancien : la phrase, et le reste marche (E06-REQ-108)', async ({ page }) => {
  let statut = 503;
  await page.route('**/api/v1/historique?**', (route) =>
    statut === 200
      ? route.fulfill({ json: reponse(new URL(route.request().url()), false) })
      : route.fulfill({ status: statut, json: { motif: 'historique_injoignable' } }));
  await relier(page);
  await ouvrirLaPremierePiece(page);
  await expect(page.getByTestId('historique-panne').first()).toContainText("L'historique ne répond pas.");
  statut = 200;
  for (const bouton of await page.getByRole('button', { name: 'Réessayer' }).all()) await bouton.click();
  await expect(page.getByTestId('graphe-Température')).toContainText('Min 19°');
  statut = 404;
  await page.getByRole('button', { name: 'Mois' }).click();
  await expect(page.getByTestId('historique-panne').first()).toContainText('Mettez à jour le hub');
  await page.getByRole('button', { name: 'Retour' }).click();
  await expect(page.getByTestId('chauffage')).toBeVisible();
});

test('le Raspberry Pi a ses quatre graphes, dans la vue Technique (E06-REQ-107)', async ({ page }) => {
  await historique(page);
  await relier(page);
  await onglet(page, 'État').click();
  await page.getByRole('button', { name: /^Technique/ }).click();
  await page.getByTestId('composant-raspberry_pi').click();
  await page.getByRole('button', { name: "Voir l'historique" }).click();
  for (const titre of ['Température', 'Processeur', 'Mémoire', 'Disque']) {
    await expect(page.getByTestId(`graphe-${titre}`)).toBeVisible();
  }
  await page.getByRole('button', { name: 'Retour' }).click();
  await expect(page.getByTestId('schema')).toBeVisible();
});

test('écran étroit et invité : ni appui, ni demande (E06-REQ-101)', async ({ page, browser }) => {
  const demandes = await historique(page);
  await page.setViewportSize({ width: 390, height: 844 });
  await relier(page, 'utilisateur');
  await onglet(page, 'Températures').click();
  await expect(page.getByTestId('chauffage')).toBeVisible();
  await expect(page.getByRole('button', { name: /historique/ })).toHaveCount(0);
  expect(demandes).toEqual([]);

  const invite = await (await browser.newContext({ viewport: { width: 1280, height: 800 }, locale: 'fr-FR', baseURL: 'http://localhost:4173' })).newPage();
  const siennes = await historique(invite);
  await relier(invite, 'invite');
  await onglet(invite, 'Températures').click();
  await expect(invite.getByRole('button', { name: /historique/ })).toHaveCount(0);
  expect(siennes).toEqual([]);
  await invite.context().close();
});
