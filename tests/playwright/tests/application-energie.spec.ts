import { expect, Page, test } from '@playwright/test';

// Story 8.2 : la consommation Linky en graphes, dans la version web de
// l'application, contre la maison simulée. Les réponses sont fixes, à des dates
// passées : l'horloge du navigateur est arrêtée au 15 décembre 2026.
test.use({ baseURL: 'http://localhost:4173', extraHTTPHeaders: {}, viewport: { width: 1280, height: 800 }, locale: 'fr-FR', timezoneId: 'America/New_York' });
test.describe.configure({ mode: 'serial' });

const JETONS = { administrateur: process.env.NESTOR_IA_JETON, utilisateur: process.env.NESTOR_IA_JETON_UTILISATEUR, invite: process.env.NESTOR_IA_JETON_INVITE };
const HEURE = 3_600_000;
const MAINTENANT = new Date('2026-12-15T11:00:00Z');

async function relier(page: Page, profil: keyof typeof JETONS = 'administrateur') {
  await page.clock.setFixedTime(MAINTENANT);
  await page.goto('/');
  await page.getByLabel("Code d'accès").fill(`nestor-ia:1:${JETONS[profil]}`);
  await page.getByRole('button', { name: 'Relier avec ce code' }).click();
  await expect(page.getByTestId('plan')).toBeVisible();
}

/** Minuit à Paris ; l'heure d'été suffit au mois, d'avril à octobre. */
const minuit = (jour: string) => Date.parse(`${jour}T00:00:00+0${jour.slice(5, 7) >= '04' && jour.slice(5, 7) <= '10' ? 2 : 1}:00`);
const plus = (jour: string, n: number) => new Date(Date.parse(`${jour}T12:00:00Z`) + n * 24 * HEURE).toISOString().slice(0, 10);

/** 1 kWh par heure, 5 kWh par jour ; les 3 et 4 du mois manquent. */
function reponse(url: URL, detail: boolean) {
  const periode = url.searchParams.get('periode')!;
  const date = url.searchParams.get('date')!;
  const annee = Number(date.slice(0, 4));
  const mois = date.slice(0, 7);
  const lundi = plus(date, -((new Date(`${date}T12:00:00Z`).getUTCDay() + 6) % 7));
  const suivant = plus(`${mois}-28`, 4).slice(0, 7);
  const [de, a, pas] = {
    jour: [date, plus(date, 1), 'PT1H'], semaine: [lundi, plus(lundi, 7), 'P1D'],
    mois: [`${mois}-01`, `${suivant}-01`, 'P1D'], annee: [`${annee}-01-01`, `${annee + 1}-01-01`, 'P1M'],
  }[periode]!;
  const debuts: number[] = [];
  if (periode === 'jour') for (let t = minuit(de); t < minuit(a); t += HEURE) debuts.push(t);
  else if (periode === 'annee') for (let m = 1; m <= 12; m++) debuts.push(minuit(`${annee}-${String(m).padStart(2, '0')}-01`));
  else for (let j = de; j < a; j = plus(j, 1)) debuts.push(minuit(j));
  const lus = debuts.filter((t) => t < MAINTENANT.getTime());
  const jourDe = (t: number) => new Date(t + 2 * HEURE).toISOString().slice(0, 10);
  const unite = periode === 'jour' ? 1000 : periode === 'annee' ? 150_000 : annee < 2026 ? 4000 : 5000;
  const wh = lus.map((t) => {
    if (periode === 'jour') return detail ? unite : null;
    if (periode === 'annee') return unite;
    const jour = jourDe(t);
    return jour >= '2026-12-15' || /-(03|04)$/.test(jour) && annee === 2026 ? null : unite;
  });
  let jours = 0;
  for (let j = de; j < a && j < '2026-12-15'; j = plus(j, 1)) jours++;
  const manquants = periode === 'mois' ? Math.min(2, jours) : 0;
  const total = periode === 'jour' ? 24_000 : periode === 'annee' ? unite * lus.length : wh.reduce<number>((n, v) => n + (v ?? 0), 0);
  const long = periode === 'mois' || periode === 'annee';
  return {
    periode, pas, de: new Date(minuit(de)).toISOString(), a: new Date(minuit(a)).toISOString(),
    debuts: lus.map((t) => new Date(t).toISOString()), wh, eur: wh.map((v) => (v === null ? null : v / 5000)),
    total: { wh: total, eur: total / 5000, abonnementEur: long ? 15.6 : null, joursConnus: jours - manquants, jours },
    premiere: '2025-01-01', derniere: '2026-12-14', detailDepuis: '2026-12-01',
  };
}

/** Répond à la place de la base, et retient les demandes. */
async function energie(page: Page, detail = true) {
  const demandes: URL[] = [];
  await page.route('**/api/v1/energie?**', (route) => {
    const url = new URL(route.request().url());
    demandes.push(url);
    return route.fulfill({ json: reponse(url, detail) });
  });
  return demandes;
}

/** La vue Technique, fiche du Linky ouverte ; la maison simulée n'en a pas. */
async function ficheLinky(page: Page) {
  await page.route('**/api/v1/mesures-techniques', async (route) => {
    const lue = await route.fetch();
    const { mesures } = await lue.json();
    const autres = mesures.filter((m: { cle: string }) => m.cle !== 'linky');
    await route.fulfill({ response: lue, json: { mesures: [...autres, { cle: 'linky', nom: 'Linky', etat: 'normale' }] } });
  });
  await page.getByRole('tab', { name: 'État' }).click();
  await page.getByRole('button', { name: /^Technique/ }).click();
  await page.getByTestId('composant-linky').click();
}

async function ouvrir(page: Page) {
  await ficheLinky(page);
  await page.getByRole('button', { name: /^Électricité, hier : 24 kWh$/ }).click();
  await expect(page.getByTestId('historique')).toBeVisible();
}

test('la fiche du Linky ouvre le mois, en kWh et en euros (E08-REQ-10, 12)', async ({ page }) => {
  const demandes = await energie(page);
  await relier(page);
  await ouvrir(page);
  const graphe = page.getByTestId('graphe-Électricité');
  const chiffres = page.getByTestId('chiffres');
  await expect(page.getByTestId('periode')).toHaveText('Décembre 2026');
  await expect(graphe.getByTestId('barre')).toHaveCount(12);
  await expect(graphe.getByTestId('trou')).toHaveCount(2);
  await expect(chiffres).toContainText('60 kWh');
  await expect(chiffres).toContainText('12,00 €');
  await expect(chiffres).toContainText('15,60 €');
  await expect(chiffres).toContainText('27,60 €');
  await expect(chiffres).toContainText('Jours sans donnée : 2');
  await expect(page.getByRole('button', { name: 'Suivant ›' })).toBeDisabled();
  expect(demandes.some((u) => u.search === '?periode=mois&date=2026-12-14')).toBeTruthy();

  const zone = graphe.getByRole('img').first();
  const boite = (await zone.boundingBox())!;
  await page.mouse.move(boite.x + 45, boite.y + boite.height / 2);
  await expect(graphe.getByTestId('infobulle')).toContainText('5 kWh');
  // « Retour » rend la fiche d'où l'on vient.
  await page.getByRole('button', { name: 'Retour' }).click();
  await expect(page.getByRole('button', { name: /^Électricité, hier/ })).toBeVisible();
});

test('jour, semaine et année ; la comparaison (E08-REQ-10, 11)', async ({ page }) => {
  await energie(page);
  await relier(page);
  await ouvrir(page);
  const graphe = page.getByTestId('graphe-Électricité');
  const comparer = page.getByRole('switch', { name: "Comparer à l'an dernier" });

  await page.getByRole('button', { name: 'Jour' }).click();
  await expect(page.getByTestId('periode')).toContainText('14 décembre 2026');
  await expect(graphe.getByTestId('barre')).toHaveCount(24);
  await expect(comparer).toHaveCount(0);
  await expect(page.getByTestId('chiffres')).not.toContainText('Abonnement');

  await page.getByRole('button', { name: 'Semaine' }).click();
  await expect(graphe.getByTestId('barre')).toHaveCount(1);
  await expect(comparer).toHaveCount(0);

  await page.getByRole('button', { name: 'Mois' }).click();
  await comparer.click();
  await expect(graphe.getByTestId('barre-avant')).toHaveCount(12);
  // 12 jours connus des deux côtés : 60 kWh contre 48.
  await expect(page.getByTestId('chiffres')).toContainText('48 kWh');
  await expect(page.getByTestId('chiffres')).toContainText('+25 %');

  await page.getByRole('button', { name: 'Année' }).click();
  await expect(graphe.getByTestId('barre')).toHaveCount(12);
  await expect(graphe.getByTestId('barre-avant')).toHaveCount(12);
  await expect(page.getByTestId('chiffres')).toContainText('Écart');
});

test('un jour repris du passé n’a que son total (E08-REQ-10)', async ({ page }) => {
  await energie(page, false);
  await relier(page);
  await ouvrir(page);
  await page.getByRole('button', { name: 'Jour' }).click();
  await expect(page.getByTestId('graphe-Électricité')).toContainText('Pas de détail par heure');
  await expect(page.getByTestId('chiffres')).toContainText('24 kWh');
});

test('le hub ne répond pas : la phrase, puis « Réessayer » (E08-REQ-10)', async ({ page }) => {
  await energie(page);
  let casse = false;
  await page.route('**/api/v1/energie?**', (route) => (casse ? route.fulfill({ status: 503, json: {} }) : route.fallback()));
  await relier(page);
  await ouvrir(page);
  casse = true;
  await page.getByRole('button', { name: '‹ Précédent' }).click();
  await expect(page.getByTestId('historique-panne')).toContainText("L'historique ne répond pas.");
  casse = false;
  await page.getByRole('button', { name: 'Réessayer' }).click();
  await expect(page.getByTestId('periode')).toHaveText('Novembre 2026');
  await expect(page.getByTestId('graphe-Électricité').getByTestId('barre')).toHaveCount(28);
});

test('un hub ancien : mettre à jour (E08-REQ-10)', async ({ page }) => {
  await energie(page);
  let ancien = false;
  await page.route('**/api/v1/energie?**', (route) => (ancien ? route.fulfill({ status: 404, json: {} }) : route.fallback()));
  await relier(page);
  await ouvrir(page);
  ancien = true;
  await page.getByRole('button', { name: '‹ Précédent' }).click();
  await expect(page.getByTestId('historique-panne')).toContainText('Mettez à jour le hub');
});

test('écran étroit et invité : ni bouton, ni demande (E08-REQ-10)', async ({ page, browser }) => {
  const demandes = await energie(page);
  await page.setViewportSize({ width: 390, height: 844 });
  await relier(page);
  await page.getByRole('tab', { name: 'Températures' }).click();
  await expect(page.getByTestId('chauffage')).toBeVisible();
  await expect(page.getByRole('button', { name: /Électricité/ })).toHaveCount(0);
  expect(demandes).toEqual([]);

  const invite = await (await browser.newContext({ viewport: { width: 1280, height: 800 }, locale: 'fr-FR', baseURL: 'http://localhost:4173' })).newPage();
  const siennes = await energie(invite);
  await relier(invite, 'invite');
  await invite.getByRole('tab', { name: 'Températures' }).click();
  await expect(invite.getByTestId('chauffage')).toBeVisible();
  await expect(invite.getByRole('button', { name: /Électricité/ })).toHaveCount(0);
  expect(siennes).toEqual([]);
  await invite.context().close();
});
