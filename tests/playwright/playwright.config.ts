import { defineConfig } from '@playwright/test';

// Parcours de bout en bout contre l'API locale d'un hub déjà démarré
// (tests/parcours.sh, dans la pile deploy/pi/docker-compose.e2e.yml). NESTOR_IA_URL et NESTOR_IA_JETON sont obligatoires ;
// les parcours par profil demandent aussi NESTOR_IA_JETON_UTILISATEUR et
// NESTOR_IA_JETON_INVITE.
// En CI, trois lots de durées proches, chacun sur sa pile (NESTOR_IA_LOT, voir
// .github/workflows/hub.yml). Un nouveau parcours va dans le lot 3 ; sans
// NESTOR_IA_LOT, tout est joué.
const lots: Record<string, string[]> = {
  1: ['application-web', 'application-profils', 'application-historique'],
  2: ['application-distante', 'application-temperatures', 'application-energie', 'application-journal'],
};
const fichiers = (noms: string[]) => noms.map((nom) => `**/${nom}.spec.ts`);
const lot = process.env.NESTOR_IA_LOT ?? '';

export default defineConfig({
  testDir: './tests',
  ...(lots[lot] ? { testMatch: fichiers(lots[lot]) } : {}),
  ...(lot === '3' ? { testIgnore: fichiers(Object.values(lots).flat()) } : {}),
  // Version web de l'application, servie avec un relais vers le hub (E06 AD-8).
  webServer: { command: 'node relais.mjs', url: 'http://localhost:4173', reuseExistingServer: true },
  fullyParallel: false,
  workers: 1,
  forbidOnly: !!process.env.CI,
  reporter: process.env.CI ? [['list'], ['html', { open: 'never' }]] : 'list',
  use: {
    baseURL: process.env.NESTOR_IA_URL ?? 'http://localhost:8080',
    extraHTTPHeaders: { Authorization: `Bearer ${process.env.NESTOR_IA_JETON ?? ''}` },
    trace: 'off',
  },
});
