import { expect, test } from '@playwright/test';

// E06 AD-10 à AD-13 : ce que l'application lit en plus.
test("le hub donne le profil, sa version, le plan des pièces et la gravité des alertes", async ({ request }) => {
  expect(await (await request.get('/api/v1/profil')).json()).toMatchObject({ couleur: 'bleu', role: 'admin' });
  expect((await (await request.get('/api/v1/hub')).json()).version).toBeTruthy();

  const { pieces } = await (await request.get('/api/v1/pieces')).json();
  expect(pieces.some((p: { plan?: object }) => p.plan)).toBeTruthy();

  const { alertes } = await (await request.get('/api/v1/alertes')).json();
  for (const a of alertes) expect(['erreur', 'alerte']).toContain(a.gravite);
});
