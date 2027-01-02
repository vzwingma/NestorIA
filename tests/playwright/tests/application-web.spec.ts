import { expect, Page, test } from '@playwright/test';

// Story 6.1 : parcours de l'application, dans sa version web, contre la maison
// simulée (E06-REQ-16). Le jeton « admin-e2e » a un profil bleu.
test.use({ baseURL: 'http://localhost:4173', extraHTTPHeaders: {}, viewport: { width: 390, height: 844 }, locale: 'fr-FR' });
test.describe.configure({ mode: 'serial' });

const jeton = () => process.env.NESTOR_IA_JETON ?? '';

async function relier(page: Page, ouvrirSalon = true) {
  await page.goto('/');
  await page.getByLabel("Code d'accès").fill(`nestor-ia:1:${jeton()}`);
  await page.getByRole('button', { name: 'Relier avec ce code' }).click();
  await expect(page.getByTestId('plan')).toBeVisible();
  if (ouvrirSalon) await page.getByRole('button', { name: /^Salon,/ }).click();
}

const tuile = (page: Page, nom: string) => page.getByTestId('tuiles').getByRole('button', { name: new RegExp(`^${nom},`) });
const onglet = (page: Page, nom: string) => page.getByRole('tab', { name: nom });

async function commander(page: Page, id: string, capacite: string, valeur: boolean | number) {
  const r = await page.request.post(`/api/v1/equipements/${id}/commandes`, {
    data: { capacite, valeur },
    headers: { Authorization: `Bearer ${jeton()}` },
  });
  expect(r.ok()).toBeTruthy();
}
const VOLETS = '01a29b0c-9000-7000-8000-000000000001';
const VOLET_CHAMBRE = '01a29b0c-9000-7000-8000-000000000002';
const VOLETS_CHAMBRE = '01a29b0c-9000-7000-8000-000000000011';
const TOUS_VOLETS = '01a29b0c-9000-7000-8000-000000000012';
const SALON = '01a28e1d-9f6a-7b74-b2cd-02d7616c5602';
const SALON_DECONZ = '01a29939-7590-79cd-85d3-3df55c013a10';

test('un code étranger est refusé, puis le code du hub relie le téléphone', async ({ page }) => {
  await page.goto('/');
  await page.getByLabel("Code d'accès").fill('https://exemple.org');
  await page.getByRole('button', { name: 'Relier avec ce code' }).click();
  await expect(page.getByText('Ce code ne vient pas de NestorIA.')).toBeVisible();
  await relier(page, false);
  // Aucune pièce ouverte au départ ; le second appui referme.
  await expect(page.getByTestId('piece')).toBeHidden();
  const salon = page.getByRole('button', { name: /^Salon,/ });
  await salon.click();
  await expect(page.getByTestId('piece')).toBeVisible();
  await expect(salon).toHaveAccessibleName(/choisie/);
  await salon.click();
  await expect(page.getByTestId('piece')).toBeHidden();
});

test('une lumière se commande, se règle, et un changement fait ailleurs se voit', async ({ page }) => {
  await relier(page);
  await commander(page, SALON, 'marche', false);
  const lumiere = tuile(page, 'Lumière du salon');
  await expect(lumiere).toHaveAccessibleName(/Éteinte/, { timeout: 6000 });
  await lumiere.click();
  await expect(lumiere).toHaveAccessibleName(/Allumée/);
  await commander(page, SALON, 'niveau', 40);
  await expect(lumiere).toHaveAccessibleName(/40 %/, { timeout: 6000 });
  await lumiere.click({ delay: 800 });
  // L'ampoule se tire de bas en haut : la commande part quand le doigt se lève.
  // Le verre va de 6 à 212 points sous son bord haut.
  const place = (await page.getByTestId('ampoule').boundingBox())!;
  await page.mouse.move(place.x + place.width / 2, place.y + 170);
  await page.mouse.down();
  await page.mouse.move(place.x + place.width / 2, place.y + 212 - 206 * 0.8, { steps: 8 });
  await expect(page.getByTestId('ampoule')).toContainText('80 %');
  await page.mouse.up();
  await expect(page.getByTestId('etat-reglage')).toHaveText('Allumée, 80 %', { timeout: 6000 });
  await page.getByRole('button', { name: 'Éteindre', exact: true }).click();
  await expect(page.getByTestId('etat-reglage')).toHaveText('Éteinte');
});

test('un volet se tire, finement dans le bas, et s’entrouvre à 10 %', async ({ page }) => {
  await relier(page);
  const volet = tuile(page, 'Volet du salon');
  await commander(page, VOLETS, 'position', 100);
  await expect(volet).toHaveAccessibleName('Volet du salon, Ouvert', { timeout: 25000 });
  await volet.click({ delay: 800 });
  // Les trois boutons se partagent la largeur.
  const largeurs = await Promise.all(['Fermer', 'Entrouvrir', 'Ouvrir'].map(async (nom) => (await page.getByRole('button', { name: nom, exact: true }).boundingBox())!.width));
  expect(Math.max(...largeurs) - Math.min(...largeurs)).toBeLessThan(2);
  await page.getByRole('button', { name: 'Entrouvrir' }).click();
  await expect(page.getByTestId('etat-reglage')).toHaveText('Ouvert à 10 %', { timeout: 25000 });
  // 14 px de doigt : 3 % ; la commande part au doigt levé.
  const dessin = page.getByTestId('volet-a-tirer');
  const place = (await dessin.boundingBox())!;
  const x = place.x + place.width / 2;
  const y = place.y + place.height / 2;
  await page.mouse.move(x, y);
  await page.mouse.down();
  await page.mouse.move(x, y + 14, { steps: 7 });
  await expect(dessin).toContainText('7 %');
  await page.mouse.up();
  await expect(page.getByTestId('etat-reglage')).toHaveText('Ouvert à 7 %', { timeout: 25000 });
});

test('tout éteindre et fermer les volets commandent les groupes', async ({ page }) => {
  await relier(page);
  await commander(page, SALON, 'marche', true);
  await expect(tuile(page, 'Lumière du salon')).toHaveAccessibleName(/Allumée/, { timeout: 6000 });
  await page.getByRole('button', { name: 'Tout éteindre' }).click();
  await expect(tuile(page, 'Lumière du salon')).toHaveAccessibleName(/Éteinte/);

  // « ouvert » rendrait la position mémorisée par un parcours précédent (E02).
  await commander(page, VOLETS, 'position', 100);
  await expect(tuile(page, 'Volet du salon')).toHaveAccessibleName('Volet du salon, Ouvert', { timeout: 25000 });
  await expect(tuile(page, 'Volet du salon').getByTestId('volet-lattes-0')).toBeVisible();
  // Le plan montre la même icône.
  await expect(page.getByRole('button', { name: /^Salon,/ }).getByTestId('volet-lattes-0').first()).toBeVisible();
  await page.getByRole('button', { name: 'Fermer les volets' }).click();
  await expect(page.getByText('Fermer tous les volets ?')).toBeVisible();
  // Les deux choix se partagent la largeur.
  const [non, oui] = await Promise.all(['Annuler', 'Fermer'].map((nom) => page.getByTestId('choix').getByRole('button', { name: nom }).boundingBox()));
  expect(Math.abs(non!.width - oui!.width)).toBeLessThan(2);
  await page.getByRole('button', { name: 'Fermer', exact: true }).click();
  await expect(tuile(page, 'Volet du salon')).toHaveAccessibleName(/Fermé/, { timeout: 15000 });
  await expect(tuile(page, 'Volet du salon').getByTestId('volet-lattes-3')).toBeVisible();
  // Tout est fermé : le raccourci ne sert plus.
  await expect(page.getByRole('button', { name: 'Fermer les volets' })).toBeDisabled({ timeout: 15000 });
});

test('un groupe mixte ouvre son panneau sans rien commander (E06-REQ-112, 114, 116)', async ({ page }) => {
  await relier(page);
  await commander(page, SALON, 'marche', true);
  await commander(page, SALON_DECONZ, 'marche', false);
  const groupe = page.getByTestId('groupes-piece').getByRole('button', { name: /^Lumières du salon,/ });
  await expect(groupe).toHaveAccessibleName(/Mixte : 1 allumée sur 2/, { timeout: 6000 });

  const envoyees: unknown[] = [];
  page.on('request', (r) => r.url().endsWith('/commandes') && envoyees.push(r.postDataJSON()));
  await groupe.click();
  await expect(page.getByTestId('membres')).toContainText('2 lumières pilotées');
  expect(envoyees).toEqual([]);

  await page.getByRole('button', { name: 'Tout éteindre' }).last().click();
  await expect(groupe).toHaveAccessibleName(/Éteintes/, { timeout: 6000 });
  expect(envoyees).toEqual([{ capacite: 'marche', valeur: false }]);
});

test('un appui long pilote le groupe de volets comme une unité (E06-REQ-111, 113, 115)', async ({ page }) => {
  await relier(page, false);
  await commander(page, VOLET_CHAMBRE, 'position', 100);
  await page.getByRole('button', { name: /^Chambre,/ }).click();
  const groupe = page.getByTestId('groupes-piece').getByRole('button', { name: /^Volets de la chambre,/ });
  await expect(groupe).toHaveAccessibleName(/Ouverts/, { timeout: 25000 });
  await expect(groupe.getByTestId('volet-lattes-0')).toBeVisible();

  await groupe.click({ delay: 800 });
  await expect(page.getByTestId('membres')).toContainText('1 volet piloté');
  const envoi = page.waitForRequest((r) => r.url().endsWith(`/groupes/${VOLETS_CHAMBRE}/commandes`));
  await page.getByRole('button', { name: 'Tout fermer' }).click();
  expect((await envoi).postDataJSON()).toEqual({ capacite: 'position', valeur: 0 });
  await expect(groupe).toHaveAccessibleName(/Fermés/, { timeout: 25000 });
});

test('« Tous les volets » pilote toute la maison, sa fermeture se confirme', async ({ page }) => {
  await relier(page);
  await commander(page, VOLETS, 'position', 100);
  await commander(page, VOLET_CHAMBRE, 'position', 100);
  const groupe = page.getByTestId('groupes').getByRole('button', { name: /^Tous les volets,/ });
  await expect(groupe).toHaveAccessibleName('Tous les volets, Ouverts', { timeout: 25000 });
  await expect(groupe.getByTestId('volet-lattes-0')).toHaveCount(2);

  const envoyees: string[] = [];
  page.on('request', (r) => r.url().endsWith('/commandes') && envoyees.push(r.url()));
  await groupe.click();
  await expect(page.getByText('Fermer tous les volets ?')).toBeVisible();
  expect(envoyees).toEqual([]);
  await page.getByRole('button', { name: 'Fermer', exact: true }).click();
  await expect(groupe).toHaveAccessibleName('Tous les volets, Fermés', { timeout: 25000 });
  expect(envoyees).toEqual([expect.stringContaining(`/groupes/${TOUS_VOLETS}/commandes`)]);

  await groupe.click({ delay: 800 });
  await expect(page.getByTestId('membres')).toContainText('2 volets pilotés');
});

test('une commande refusée laisse l’ancien état et dit la cause', async ({ page }) => {
  await relier(page);
  await commander(page, SALON, 'marche', false);
  await expect(tuile(page, 'Lumière du salon')).toHaveAccessibleName(/Éteinte/, { timeout: 6000 });
  await page.route('**/commandes', (route) =>
    route.fulfill({ status: 504, contentType: 'application/json', body: '{"motif":"sans_accuse"}' }),
  );
  await tuile(page, 'Lumière du salon').click();
  await expect(page.getByTestId('message')).toContainText("n'a pas répondu");
  await expect(tuile(page, 'Lumière du salon')).toHaveAccessibleName(/Éteinte/);
});

test('un équipement injoignable ou coupé au mur est dit et bloqué', async ({ page }) => {
  await page.route('**/api/v1/maison', async (route) => {
    const corps = await (await route.fetch()).json();
    for (const e of corps.equipements) if (e.id === SALON) e.disponibilite = 'injoignable';
    corps.coupeesAuMur = ['01a29939-7590-79cd-85d3-3df55c013a10'];
    await route.fulfill({ json: corps });
  });
  await relier(page);
  await expect(tuile(page, 'Lumière du salon')).toHaveAccessibleName(/Injoignable/);
  await expect(tuile(page, 'Lumière du salon')).toBeDisabled();
  await expect(tuile(page, 'Lumière deCONZ du salon')).toHaveAccessibleName(/Coupée au mur/);
  await expect(tuile(page, 'Lumière deCONZ du salon')).toBeDisabled();
});

test('les alertes se filtrent et les réglages montrent le hub et le profil', async ({ page }) => {
  await relier(page);
  // Ordre des onglets, et alertes réunies à l'état sur téléphone (E06 AD-57, AD-91).
  const noms = (await page.getByRole('tab').allInnerTexts()).map((t) => t.split('\n').pop());
  expect(noms).toEqual(['Maison', 'Températures', 'Scénarios', 'État', 'Réglages']);
  await onglet(page, 'État').click();
  const terminees = page.getByRole('button', { name: /^Terminées/ });
  await expect(terminees).toHaveAttribute('aria-pressed', 'false');
  await terminees.click();
  await expect(terminees).toHaveAttribute('aria-pressed', 'true');
  await expect(page.getByRole('button', { name: /^Erreurs/ })).toHaveAttribute('aria-pressed', 'true');
  await onglet(page, 'Réglages').click();
  await expect(page.getByTestId('synthese')).toContainText('En ligne');
  await expect(page.getByTestId('synthese')).toContainText('Hub ');
  await expect(page.getByTestId('synthese')).toContainText('Administrateur');
  await expect(page.getByLabel('NestorIA, gilet bleu')).toBeVisible();
  await page.getByRole('button', { name: 'Vacances' }).click();
  await expect(page.getByRole('button', { name: 'Vacances' })).toHaveCSS('background-color', 'rgb(92, 184, 255)');
  await page.getByRole('button', { name: 'Normal' }).click();
  await expect(page.getByRole('button', { name: 'Normal' })).toHaveCSS('background-color', 'rgb(92, 184, 255)');
});

test('maison injoignable : dernier état, commandes bloquées, retour seul', async ({ page }) => {
  await relier(page);
  await page.route('**/api/**', (route) => route.abort());
  await expect(page.getByText('La maison ne répond pas')).toBeVisible({ timeout: 20000 });
  await expect(page.getByText(/Dernier état connu à/)).toBeVisible();
  await expect(page.getByRole('button', { name: 'Tout éteindre' })).toBeDisabled();
  await page.unroute('**/api/**');
  await expect(page.getByText('La maison ne répond pas')).toBeHidden({ timeout: 15000 });
});

test('au démarrage, la relecture en cours est dite, puis l’indicateur disparaît', async ({ page }) => { // E06-REQ-117
  await relier(page, false);
  const indicateur = page.getByTestId('mise-a-jour');
  // Sans réponse, l'indicateur laisse la place à « La maison ne répond pas »
  // après 3 s : chaque onglet est donc ouvert par une lecture à lui.
  await page.route('**/api/v1/maison', () => {});
  for (const adresse of ['/temperatures', '/scenarios', '/etat']) {
    await page.goto(adresse);
    await expect(indicateur).toBeVisible();
  }
  await page.goto('/reglages');
  await expect(page.getByTestId('synthese')).toContainText('Mise à jour…');
  await page.unroute('**/api/v1/maison');
  await page.route('**/api/v1/maison', async (route) => {
    await new Promise((r) => setTimeout(r, 1500));
    await route.continue();
  });
  await page.goto('/');
  await expect(indicateur).toHaveText(/^Mise à jour… État de \d\d:\d\d$/);
  // Le dernier état connu reste lisible dessous.
  await expect(page.getByTestId('plan')).toBeVisible();
  await expect(indicateur).toHaveCount(0);
  await expect(page.getByText('La maison ne répond pas')).toBeHidden();
});

test('un accès refusé est effacé et un nouveau code demandé', async ({ page }) => {
  await relier(page);
  await page.route('**/api/**', (route) => route.fulfill({ status: 401, json: { motif: 'non_authentifie' } }));
  await expect(page.getByText('Relier ce téléphone')).toBeVisible({ timeout: 10000 });
  await page.unroute('**/api/**');
  await page.reload();
  await expect(page.getByText('Relier ce téléphone')).toBeVisible();
});

test('sur un écran large, le plan est à gauche et la pièce à droite', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await relier(page);
  const gauche = (await page.getByTestId('gauche').boundingBox())!;
  const panneau = (await page.getByTestId('panneau').boundingBox())!;
  expect(gauche.width).toBeGreaterThan(panneau.width * 1.8);
  expect(panneau.x).toBeGreaterThanOrEqual(gauche.x + gauche.width);
  await expect(page.getByTestId('panneau').getByTestId('piece')).toBeVisible();
  // Statut dans le bandeau, raccourcis de la maison à droite, panneau aligné sur le plan.
  await expect(page.getByTestId('statut')).toContainText(/lumière/);
  await expect(page.getByTestId('bandeau').getByRole('button')).toHaveCount(0);
  await expect(page.getByTestId('maison').getByRole('button', { name: 'Tout éteindre' })).toBeAttached();
  const plan = (await page.getByTestId('plan').boundingBox())!;
  expect(Math.abs(plan.y - panneau.y)).toBeLessThan(2);
  expect(Math.abs(plan.height - panneau.height)).toBeLessThan(2);
});

// Un capteur muet, que la passerelle dit joignable : sa mesure est estompée partout (E06-REQ-86).
test('une température peu fiable se remarque sur tous les écrans', async ({ page }) => {
  await page.route('**/api/v1/maison', async (route) => {
    const corps = await (await route.fetch()).json();
    const piece = corps.pieces.find((p: { plan?: object }) => p.plan);
    const capteur = corps.equipements.find((e: { type: string; pieceId: string }) => e.type === 'capteur_climat' && e.pieceId === piece.id);
    capteur.disponibilite = 'disponible';
    piece.nom = 'Pièce muette';
    piece.mesure = { equipementId: capteur.id, temperature: 20.31, humidite: 48 };
    corps.alertes = [{
      id: '01a29939-0000-7000-8000-000000000009', type: 'equipement_muet', etat: 'ouverte', gravite: 'erreur',
      message: 'Capteur muet', ouverteLe: '2026-12-22T10:00:00Z', cible: { genre: 'equipement', id: capteur.id },
    }];
    await route.fulfill({ json: corps });
  });
  await relier(page, false);
  const piece = page.getByTestId('plan').getByRole('button', { name: /^Pièce muette, 20,31°, mesure peu fiable/ });
  await expect(piece.getByTestId('douteuse')).toHaveText(/20,31°/);
  await piece.click();
  await expect(page.getByTestId('releves').getByTestId('douteuse')).toHaveText(/20,31°/);
  await onglet(page, 'Températures').click();
  await expect(page.getByTestId('mesures').getByTestId('douteuse')).toHaveText(/20,31°/);
});

// Story 6.2, lot 1 : la vue Maison de l'onglet État. Les pannes sont posées
// sur les réponses du hub, pour ne pas dépendre de ses délais d'alerte.
/** Tout répond et aucune passerelle n'est en panne, quoi qu'aient laissé les autres parcours. */
async function toutRepond(page: Page, mesures: object[], alertes?: object[]) {
  await page.route('**/api/v1/maison', async (route) => {
    const corps = await (await route.fetch()).json();
    for (const e of corps.equipements) e.disponibilite = 'disponible';
    await route.fulfill({ json: { ...corps, coupeesAuMur: [], ...(alertes && { alertes }) } });
  });
  await page.route('**/api/v1/mesures-techniques', (route) => route.fulfill({ json: { mesures } }));
}

test('État montre où est la panne, sans vue technique', async ({ page }) => {
  const interdites: string[] = [];
  page.on('request', (r) => {
    if (/\/api\/v1\/(configuration|supervision)/.test(r.url())) interdites.push(r.url());
  });
  await toutRepond(page, [{ cle: 'player', nom: 'Player Freebox', etat: 'injoignable' }], [
    {
      id: '01a29939-0000-7000-8000-000000000001', type: 'equipement_muet', etat: 'ouverte', gravite: 'erreur',
      message: 'Lumière du salon muette', ouverteLe: '2026-12-24T10:00:00Z', cible: { genre: 'equipement', id: SALON },
    },
    {
      id: '01a29939-0000-7000-8000-000000000002', type: 'mesure_injoignable', etat: 'ouverte', gravite: 'erreur',
      message: 'NAS ne répond plus', ouverteLe: '2026-12-24T10:00:00Z', cible: { genre: 'mesure', id: 'nas' },
    },
  ]);
  await relier(page, false);
  await onglet(page, 'État').click();
  // Le NAS n'est dans aucune pièce, mais son alerte est comptée et lue ici.
  await expect(page.getByTestId('bilan')).toHaveText('2 pannes');
  await expect(page.getByTestId('alertes')).toContainText('Lumière du salon muette');
  await expect(page.getByTestId('alertes')).toContainText('NAS ne répond plus');
  await expect(page.getByTestId('soucis')).toHaveCount(0); // rien n'est dit deux fois
  await expect(page.getByTestId('television')).toContainText('Éteint ou en veille');
  const salon = page.getByTestId('plan-etat').getByRole('button', { name: /^Salon,/ });
  await expect(salon).toHaveAccessibleName(/1 panne/);
  await salon.click();
  await expect(page.getByTestId('piece-etat')).toContainText('Lumière du salon muette');
  await expect(page.getByTestId('vues')).toHaveCount(0); // téléphone : la maison seule
  expect(interdites).toEqual([]);
});

test('une passerelle arrêtée ne fait qu’une panne', async ({ page }) => {
  await toutRepond(page, [{ cle: 'deconz', nom: 'deCONZ', etat: 'injoignable' }], []);
  await relier(page, false);
  await onglet(page, 'État').click();
  await expect(page.getByTestId('passerelle')).toContainText('deCONZ ne répond plus');
  await expect(page.getByTestId('bilan')).toHaveText('1 panne');
});

test('sur téléphone, une passerelle en panne est dite une fois, dans son alerte', async ({ page }) => { // E06 AD-91
  await toutRepond(page, [{ cle: 'deconz', nom: 'deCONZ', etat: 'injoignable' }], [
    {
      id: '01a29939-0000-7000-8000-000000000003', type: 'mesure_injoignable', etat: 'ouverte', gravite: 'erreur',
      message: 'deCONZ ne répond plus', ouverteLe: '2026-12-24T10:00:00Z', cible: { genre: 'mesure', id: 'deconz' },
    },
  ]);
  await relier(page, false);
  await onglet(page, 'État').click();
  await expect(page.getByTestId('bilan')).toHaveText('1 panne');
  await expect(page.getByTestId('alerte').filter({ hasText: 'deCONZ' })).toContainText('sans nouvelles');
  await expect(page.getByTestId('passerelle')).toHaveCount(0);
});

test('une fenêtre ouverte maison vide et restée ouverte ne fait qu’un point à surveiller', async ({ page }) => { // E06-REQ-128
  const cible = { genre: 'equipement', id: '01a29939-765e-7abe-8cb3-ada53d70f694' };
  const commune = { etat: 'ouverte', gravite: 'alerte', depuis: '2027-01-01T18:25:00Z', cible };
  await toutRepond(page, [], [
    { ...commune, id: '01a29939-0000-7000-8000-000000000004', type: 'ouverture_oubliee', message: 'restée ouverte.', ouverteLe: '2027-01-01T18:40:00Z', rappels: { nombre: 0, prochainLe: '2027-01-01T19:10:00Z' } },
    { ...commune, id: '01a29939-0000-7000-8000-000000000005', type: 'ouverture_maison_vide', message: 'ouverture, maison vide.', ouverteLe: '2027-01-01T18:25:01Z' },
  ]);
  await relier(page, false);
  await onglet(page, 'État').click();
  await expect(page.getByTestId('bilan')).toHaveText('1 point à surveiller');
  await expect(page.getByTestId('alerte')).toHaveCount(1);
  await expect(page.getByTestId('alerte')).toContainText('ouverte maison vide, restée ouverte.');
  await expect(page.getByRole('button', { name: 'Laisser ouvert' })).toBeVisible();
});

test('sur un écran large, État met le plan à gauche et le détail à droite', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await toutRepond(page, [{ cle: 'player', nom: 'Player Freebox', etat: 'normale' }]);
  await relier(page, false);
  await onglet(page, 'État').click();
  const plan = (await page.getByTestId('plan-etat').boundingBox())!;
  const television = (await page.getByTestId('television').boundingBox())!;
  expect(television.x).toBeGreaterThan(plan.x + plan.width);
});

// Lot 2 de la story 6.2 : vues techniques, sur tablette et ordinateur
// seulement (E06-REQ-51, AD-29). Le téléphone est couvert plus haut.
test('le Linky se lit sous la box Tydom, relié au hub (E08 AD-7)', async ({ page }) => {
  await page.route('**/api/v1/mesures-techniques', async (route) => {
    const reponse = await route.fetch();
    const { mesures } = await reponse.json();
    const autres = mesures.filter((m: { cle: string }) => !['tydom', 'linky'].includes(m.cle));
    await route.fulfill({
      response: reponse,
      json: { mesures: [...autres, { cle: 'linky', nom: 'Linky', etat: 'normale' }, { cle: 'tydom', nom: 'Box Tydom', etat: 'normale' }] },
    });
  });
  await page.setViewportSize({ width: 1280, height: 800 });
  await relier(page, false);
  await onglet(page, 'État').click();
  await page.getByTestId('vues').getByRole('button', { name: /^Technique/ }).click();
  const linky = page.getByTestId('composant-linky');
  await expect(linky).toContainText('Compteur Enedis');
  await expect(linky).toContainText('Premier relevé attendu');
  const tydom = (await page.getByTestId('composant-tydom').boundingBox())!;
  const boite = (await linky.boundingBox())!;
  expect(boite.y).toBeGreaterThan(tydom.y + tydom.height);
  expect(Math.abs(boite.x - tydom.x)).toBeLessThan(2);
  if (process.env.CAPTURE) await page.screenshot({ path: process.env.CAPTURE + '/technique.png' });
});

test('sur une tablette, le détail de l’historique montre la place prise dans MongoDB', async ({ page }) => { // E06-REQ-127
  const base = { utiliseOctets: 460_225, offertsOctets: 512 * 1024 * 1024, releveLe: '2027-01-01T21:05:00Z' };
  await page.route('**/api/v1/mesures-techniques', async (route) => {
    const reponse = await route.fetch();
    const { mesures } = await reponse.json();
    const autres = mesures.filter((m: { cle: string }) => m.cle !== 'historique');
    const historique = { cle: 'historique', nom: 'Historique', etat: 'normale', misAJour: base.releveLe, enAttente: 0, base };
    await route.fulfill({ response: reponse, json: { mesures: [...autres, historique] } });
  });
  await page.setViewportSize({ width: 1280, height: 800 });
  await relier(page, false);
  await onglet(page, 'État').click();
  await page.getByTestId('vues').getByRole('button', { name: /^Technique/ }).click();
  const place = page.getByTestId('place-base');
  await expect(place).toHaveCount(0);
  await page.getByTestId('composant-historique').click();
  await expect(place).toContainText('0,44 Mo utilisés sur 512 Mo');
  await expect(place).toContainText('0,1 % du cluster, index compris');
  await expect(page.getByTestId('soucis-techniques')).toContainText('Aucune mesure en attente');
  if (process.env.CAPTURE) await page.screenshot({ path: process.env.CAPTURE + '/mongodb.png' });
});

test('sur une tablette, les vues Technique, Zigbee et la configuration se lisent', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await relier(page, false);
  await onglet(page, 'État').click();
  const vues = page.getByTestId('vues');
  const largeurs = await Promise.all([/^Maison/, /^Technique/, /^Zigbee/].map(async (nom) => (await vues.getByRole('button', { name: nom }).boundingBox())!.width));
  expect(Math.max(...largeurs) - Math.min(...largeurs)).toBeLessThan(2);
  await vues.getByRole('button', { name: /^Technique/ }).click();
  await expect(page.getByTestId('composant-hub')).toContainText('Hub NestorIA');
  await expect(page.getByTestId('composant-hub')).toContainText('Docker');
  await expect(page.getByTestId('composant-historique')).toContainText('MongoDB Atlas');
  const distant = (await page.getByTestId('composant-acces_distant').boundingBox())!;
  const historique = (await page.getByTestId('composant-historique').boundingBox())!;
  expect(historique.x).toBeGreaterThan(distant.x + distant.width);
  expect(Math.abs(historique.y - distant.y)).toBeLessThan(2);
  await expect(page.getByTestId('composant-deconz')).toContainText('équipements Zigbee sur');
  // Le détail d'une passerelle liste ses équipements avec leur statut (AD-24).
  const menes = page.getByTestId('equipements-techniques');
  await expect(menes).toHaveCount(0);
  await page.getByTestId('composant-deconz').click();
  for (const nom of ['Lumière deCONZ du salon', 'Prise deCONZ du salon', 'Porte-fenêtre deCONZ du salon']) await expect(menes).toContainText(nom);
  await page.getByTestId('composant-tydom').click();
  for (const nom of ['Volet du salon', 'Volet de la chambre', 'Chauffage']) await expect(menes).toContainText(nom);
  await expect(menes).not.toContainText('deCONZ');
  await page.getByTestId('composant-tydom').click();
  await expect(menes).toHaveCount(0);

  await page.getByRole('button', { name: 'Configuration du hub' }).click();
  await page.getByTestId('element-supervision.yaml').click();
  await page.getByRole('button', { name: 'Fichier', exact: true }).click();
  const lu = await page.request.get('/api/v1/configuration', { headers: { Authorization: `Bearer ${jeton()}` } });
  const { fichiers } = await lu.json();
  const attendu = fichiers.find((f: { nom: string }) => f.nom === 'supervision.yaml').contenu;
  expect(await page.getByTestId('contenu').textContent()).toBe(attendu);
  await page.getByRole('button', { name: 'Technique' }).click();

  await vues.getByRole('button', { name: /^Zigbee/ }).click();
  await expect(page.getByTestId('bilan-zigbee')).toContainText('Zigbee');
  await expect(page.getByTestId('carte-zigbee')).toContainText('ConBee');
  const demande = page.waitForResponse((r) => r.url().endsWith('/supervision/zigbee/maillage'));
  await page.getByRole('button', { name: 'Refaire le relevé' }).click();
  expect((await demande).status()).toBe(202);
  await expect(page.getByTestId('releve')).toContainText('Relevé des liens :', { timeout: 30_000 });
  await expect(page.getByTestId('lien').first()).toBeAttached();
});

test('sur une tablette, un NAS éteint se voit en panne dans la vue Technique', async ({ page }) => { // E06-REQ-20
  await page.setViewportSize({ width: 1280, height: 800 });
  await toutRepond(page, [{ cle: 'nas', nom: 'NAS', etat: 'injoignable' }], []);
  await relier(page, false);
  await onglet(page, 'État').click();
  await page.getByTestId('vues').getByRole('button', { name: /^Technique/ }).click();
  await expect(page.getByTestId('composant-nas')).toContainText('Injoignable');
  await expect(page.getByTestId('soucis-techniques')).toContainText('NAS ne répond plus');
});

test('sur une tablette, Réglages mène à la configuration du hub', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await relier(page, false);
  await onglet(page, 'Réglages').click();
  await page.getByRole('button', { name: 'Configuration du hub' }).click();
  await page.getByTestId('element-supervision.yaml').click();
  await expect(page.getByTestId('jauge-Pile')).toContainText('sous 20 %');
  await page.getByRole('button', { name: 'Fichier', exact: true }).click();
  await expect(page.getByTestId('contenu')).toContainText('coordinateur');
  // Le retour ramène d'où l'on vient, et l'onglet État reste sur la maison.
  await page.getByRole('button', { name: 'Réglages' }).click();
  await expect(page.getByTestId('synthese')).toBeVisible();
  await onglet(page, 'État').click();
  await expect(page.getByTestId('bilan')).toBeVisible();
});

// Story 13 d'E06 : la configuration en images, avec les noms de la maison.
const UUID = /[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[0-9a-f]{4}-[0-9a-f]{12}/;

test('chaque élément de la configuration se dessine, et son fichier reste à un appui', async ({ page }) => { // E06-REQ-121 à 123
  await page.setViewportSize({ width: 1280, height: 800 });
  await relier(page, false);
  await onglet(page, 'Réglages').click();
  await page.getByRole('button', { name: 'Configuration du hub' }).click();
  const lu = await page.request.get('/api/v1/configuration', { headers: { Authorization: `Bearer ${jeton()}` } });
  const { fichiers } = await lu.json();
  const element = page.getByTestId('element');
  for (const { nom, contenu } of fichiers as { nom: string; contenu: string }[]) {
    await page.getByTestId(`element-${nom}`).click();
    await page.getByRole('button', { name: 'Visuel', exact: true }).click();
    await expect(element).toContainText(nom);
    await expect(element).not.toContainText('Impossible de dessiner');
    await expect(element).not.toContainText('n’est pas dessiné ici');
    await expect(element).not.toContainText(UUID);
    await expect(page.getByTestId('contenu')).toHaveCount(0);
    await page.getByRole('button', { name: 'Fichier', exact: true }).click();
    expect(await page.getByTestId('contenu').textContent()).toBe(contenu);
  }
  expect(fichiers).toHaveLength(9);
});

// Story 6.8 : l'écran des scénarios. « Extinction de 1 h » est désactivé puis
// réactivé, pour laisser la maison simulée comme on l'a trouvée.
const scenario = (page: Page, nom: string) => page.getByRole('button', { name: new RegExp(`, ${nom},`) });

test('les scénarios ne sont lus qu’à l’écran ; on désactive puis réactive l’un d’eux', async ({ page }) => { // E06-REQ-32, 39, 57, AD-34
  const demandes: string[] = [];
  page.on('request', (r) => r.url().includes('/api/v1/scenarios') && demandes.push(r.method()));
  await page.clock.install();
  await relier(page, false);
  expect(demandes).toEqual([]);
  await onglet(page, 'Scénarios').click();
  await expect(page.getByTestId('scenario')).toHaveCount(6);
  // Toucher une carte ouvre le détail sans rien changer.
  await scenario(page, 'Extinction de 1 h').click();
  await expect(page.getByTestId('detail')).toContainText('Lampe de lecture éteinte');
  expect(demandes).not.toContain('PUT');
  await page.getByRole('button', { name: 'Désactiver', exact: true }).click();
  await expect(page.getByRole('button', { name: 'Réactiver', exact: true })).toBeVisible();
  await expect(page.getByTestId('bandeau-scenarios')).toContainText('1 scénario désactivé');
  // Désactivé, la carte n'annonce aucun ordre (E03 AD-53).
  await expect(scenario(page, 'Extinction de 1 h')).toContainText('Aucune action');
  await page.getByRole('button', { name: 'Réactiver', exact: true }).click();
  await expect(page.getByRole('button', { name: 'Désactiver', exact: true })).toBeVisible();
  await expect(page.getByTestId('bandeau-scenarios')).not.toContainText('désactivé');
  expect(demandes.filter((m) => m === 'PUT')).toHaveLength(2);
  // Autre onglet : plus de lecture, même après le délai de 30 s (AD-34).
  await page.getByLabel('Fermer le panneau').click({ position: { x: 5, y: 5 } });
  await onglet(page, 'Maison').click();
  const avant = demandes.length;
  await page.clock.runFor(65_000);
  expect(demandes).toHaveLength(avant);
});

test('un choix refusé garde l’ancien état, dit pourquoi et n’est pas renvoyé', async ({ page }) => { // E06-REQ-39
  let envois = 0;
  await page.route('**/scenarios/*/etat', (route) => {
    envois++;
    return route.fulfill({ status: 403, contentType: 'application/json', body: '{"motif":"role_insuffisant"}' });
  });
  await relier(page, false);
  await onglet(page, 'Scénarios').click();
  await scenario(page, 'Extinction de 1 h').click();
  await page.getByRole('button', { name: 'Désactiver', exact: true }).click();
  await expect(page.getByTestId('detail')).toContainText('Votre profil ne permet pas ce réglage.');
  await expect(page.getByRole('button', { name: 'Désactiver', exact: true })).toBeEnabled();
  expect(envois).toBe(1);
});
