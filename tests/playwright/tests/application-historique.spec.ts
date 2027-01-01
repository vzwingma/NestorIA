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

/** Une journée ou une semaine d'il y a longtemps, avec un trou au milieu si « troue ». */
function reponse(url: URL, troue: boolean) {
  const periode = url.searchParams.get('periode')!;
  const fin = url.searchParams.get('pas') === 'PT10M';
  const de = Date.parse('2026-01-04T23:00:00Z');
  const [n, pas, nom] = fin ? [7 * 144, HEURE / 6, 'PT10M'] : periode === 'jour' ? [24, HEURE, 'PT1H'] : [7, 24 * HEURE, 'P1D'];
  const series = url.searchParams.get('series')!.split(',').map((serie, rang) => {
    const passages = /\.(marche|ouvert)$/.test(serie);
    const unite = passages ? 'proportion' : /temperature|consigne/i.test(serie) ? 'celsius' : 'pourcent';
    const moy = Array.from({ length: n }, (_, i) => {
      if (troue && i >= n / 4 && i < (3 * n) / 4) return null;
      // Allumé ou ouvert le premier quart du temps de chaque jour.
      if (passages) return i % (fin ? 144 : n) < (fin ? 36 : n / 4) ? 1 : 0;
      if (serie.endsWith('.consigne')) return i < n / 2 ? 19 : 21;
      return (unite === 'celsius' ? 19 : 45) + rang + (i % 5) / 10;
    });
    return { serie, unite, premiere: '2026-01-01T00:00:00Z', moy, ...(!fin && { min: moy, max: moy }), ...(passages && { nombre: moy.map((v, i) => (v && i === 0 ? 1 : 0)) }) };
  });
  return {
    periode, de: new Date(de).toISOString(), a: new Date(de + n * pas).toISOString(), pas: nom,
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
  expect(demandes.filter((u) => /temperature|humidite/.test(u.search)).map((u) => u.searchParams.get('periode'))).toEqual(['jour', 'jour']);

  // Pointer un graphe écrit l'heure et la valeur sur les deux.
  const zone = temperature.getByRole('img').first();
  const boite = (await zone.boundingBox())!;
  await page.mouse.move(boite.x + boite.width / 2, boite.y + boite.height / 2);
  await expect(temperature.getByTestId('infobulle')).toHaveText(/^\d{1,2}:00\d+(,\d)?°$/);
  await expect(page.getByTestId('graphe-Humidité').getByTestId('infobulle')).toHaveText(/^\d{1,2}:00\d+ %$/);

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
  await expect.poll(() => demandes.findLast((u) => u.search.includes('temperature'))?.searchParams.get('periode')).toBe('semaine');

  await page.getByRole('switch', { name: 'Comparer aux autres pièces' }).click();
  // La légende nomme chaque pièce avec sa moyenne (E06-REQ-120).
  const legende = page.getByTestId('graphe-Température').getByTestId('legende');
  await expect(legende).toContainText(/Salon : \d+(,\d)?°/);
  await expect(legende).toContainText(/Chambre : \d+(,\d)?°/);
  await expect.poll(() => demandes.findLast((u) => u.search.includes('temperature'))?.searchParams.get('series')?.split(',').length).toBeGreaterThan(1);
  // Une autre pièce choisie : elle passe devant, les autres restent en gris.
  const premiere = demandes.findLast((u) => u.search.includes('temperature'))!.searchParams.get('series')!.split(',')[0];
  await page.getByTestId('sujets').getByRole('button').nth(2).click();
  await expect.poll(() => demandes.findLast((u) => u.search.includes('temperature'))?.searchParams.get('series')?.split(',')[0]).not.toBe(premiere);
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
  expect(demandes.filter((u) => u.search.includes('consigne')).at(-1)?.searchParams.get('series')).toMatch(/\.temperature,.*\.consigne$/);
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
  // Un bouton par graphe et un pour les bandes : chacun disparaît une fois relu.
  const reessayer = page.getByRole('button', { name: 'Réessayer' });
  await expect(async () => {
    if (await reessayer.count()) await reessayer.first().click({ timeout: 1000 });
    await expect(reessayer).toHaveCount(0, { timeout: 1000 });
  }).toPass();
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

test('allumé et ouvert : le jour, la semaine, puis des heures (E06-REQ-109)', async ({ page }) => {
  const demandes = await historique(page);
  await relier(page);
  await ouvrirLaPremierePiece(page);
  await page.getByTestId('sujets').getByRole('button', { name: 'Chambre' }).click();
  const fenetre = page.getByTestId('bande-Fenêtre de la chambre');
  await expect(fenetre.getByTestId('texte-bande')).toHaveText('Ouverte 1 fois, 6 h');
  await expect(fenetre.getByTestId('allume')).toHaveCount(1);
  await expect(page.getByTestId('bande-Plafonnier de la chambre')).toContainText('Allumée 6 h');
  await expect(page.getByTestId('bande-Volet de la chambre')).toContainText('Ouvert 6 h');

  await page.getByRole('button', { name: 'Semaine' }).click();
  const carte = page.getByTestId('carte-Fenêtre de la chambre');
  await expect(carte.getByTestId('allume')).toHaveCount(7);
  const semaine = demandes.filter((u) => u.searchParams.get('pas') === 'PT10M');
  expect(semaine.length).toBeGreaterThan(0);
  expect(semaine.every((u) => u.searchParams.get('series')!.split(',').length <= 4)).toBeTruthy();

  await page.getByRole('button', { name: 'Mois' }).click();
  await expect(carte).toContainText('Ouvert, heures par jour');
  await expect(carte.getByTestId('barre').first()).toBeVisible();
});

test('toute la maison, sur un jour, et une requête ratée ne prend pas les autres (E06-REQ-110)', async ({ page }) => {
  await historique(page);
  // La première requête de la page « Toute la maison » échouera.
  let aCasser = 0;
  await page.route('**/api/v1/historique?**', (route) => (aCasser-- > 0 ? route.fulfill({ status: 503, json: {} }) : route.fallback()));
  await relier(page);
  await onglet(page, 'Températures').click();
  await page.getByRole('button', { name: "Voir l'historique", exact: true }).click();
  await expect(page.getByTestId('graphe-Chauffage')).toBeVisible();
  aCasser = 1;
  await page.getByRole('button', { name: 'Toute la maison' }).click();
  const maison = page.getByTestId('maison-entiere');
  await expect(maison.getByTestId('maison-Chambre')).toContainText('Fenêtre de la chambre');
  await expect(maison.getByTestId('maison-Salon')).toContainText('Volet du salon');
  await expect(maison).toContainText('Pas lu');
  await expect(maison.getByRole('button', { name: 'Réessayer' })).toBeVisible();
  await expect(maison).toContainText('Allumée 6 h');
  await expect(page.getByRole('button', { name: 'Semaine' })).toBeDisabled();
  await maison.getByRole('button', { name: 'Ouvrir Chambre' }).click();
  await expect(page.getByTestId('graphe-Température')).toBeVisible();
});

test('depuis l’onglet Maison, et « Retour » revient d’où l’on vient (E06-REQ-118)', async ({ page }) => {
  await historique(page);
  await relier(page);
  await page.getByRole('button', { name: /^Chambre/ }).click();
  await page.getByTestId('piece').getByRole('button', { name: "Voir l'historique" }).click();
  await expect(page.getByTestId('bande-Fenêtre de la chambre')).toBeVisible();
  await page.getByRole('button', { name: 'Retour' }).click();
  // La pièce choisie est restée ouverte.
  await expect(page.getByTestId('piece')).toBeVisible();

  // Les boutons d'historique sont sous les groupes (E06-REQ-126).
  const bas = async (id: string) => { const b = (await page.getByTestId(id).boundingBox())!; return b.y + b.height; };
  const maisonEntiere = page.getByRole('button', { name: 'Historique de la maison' });
  expect((await maisonEntiere.boundingBox())!.y).toBeGreaterThanOrEqual(await bas('groupes'));

  await maisonEntiere.click();
  // Des boutons d'une même largeur, par rangée (E06-REQ-126).
  const largeurs = async (noms: string[]) => {
    const boites = await Promise.all(noms.map((name) => page.getByRole('button', { name, exact: true }).boundingBox()));
    return new Set(boites.map((b) => Math.round(b!.width))).size;
  };
  expect(await largeurs(['Toute la maison', 'Salon', 'Chambre', 'Électricité'])).toBe(1);
  expect(await largeurs(['Jour', 'Semaine', 'Mois', 'Année'])).toBe(1);
  await page.getByRole('button', { name: 'Ouvrir Chambre' }).click();
  await expect(page.getByTestId('graphe-Température')).toBeVisible();
  await page.getByRole('button', { name: 'Retour' }).click();
  await expect(page.getByTestId('maison-entiere')).toBeVisible();
  await page.getByRole('button', { name: 'Retour' }).click();
  await expect(page.getByTestId('piece')).toBeVisible();
});

test('plein écran, et les valeurs de chaque pièce au curseur (E06-REQ-119, 120)', async ({ page }) => {
  await historique(page);
  await relier(page);
  await ouvrirLaPremierePiece(page);
  await page.getByRole('switch', { name: 'Comparer aux autres pièces' }).click();
  await expect(page.getByTestId('graphe-Température').getByTestId('legende')).toBeVisible();
  await page.getByRole('button', { name: 'Agrandir Température' }).click();
  const plein = page.getByTestId('plein-ecran');
  const courbe = plein.getByRole('img').first();
  // Rien ne répond au curseur avant que la zone soit mesurée, donc dessinée.
  await expect(courbe.locator('svg')).toBeVisible();
  const boite = (await courbe.boundingBox())!;
  expect(boite.height).toBeGreaterThan(300);
  await page.mouse.move(boite.x + boite.width / 3, boite.y + boite.height / 2);
  await expect(plein.getByTestId('infobulle')).toContainText(/Salon.*°.*Chambre.*°/);
  await plein.getByRole('button', { name: 'Réduire' }).click();
  await expect(plein).toHaveCount(0);

  await page.getByRole('button', { name: 'Agrandir Lumières, volets, ouvertures' }).click();
  const bande = page.getByTestId('plein-ecran').getByTestId('bande-Plafonnier du salon').or(page.getByTestId('plein-ecran').getByTestId(/^bande-/)).first();
  await expect(bande.getByTestId('allume').first()).toBeVisible();
  const place = (await bande.getByRole('img').first().boundingBox())!;
  await page.mouse.move(place.x + place.width / 8, place.y + place.height / 2);
  await expect(bande.getByTestId('infobulle')).toContainText(/Allumée|Éteinte|Ouvert|Fermé/);
  await page.keyboard.press('Escape');
  await expect(page.getByTestId('plein-ecran')).toHaveCount(0);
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
