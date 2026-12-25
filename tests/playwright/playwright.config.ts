import { defineConfig } from '@playwright/test';

// Parcours de bout en bout contre l'API locale d'un hub déjà démarré
// (tests/parcours.sh, dans la pile deploy/pi/docker-compose.e2e.yml). NESTOR_IA_URL et NESTOR_IA_JETON sont obligatoires ;
// les parcours par profil demandent aussi NESTOR_IA_JETON_UTILISATEUR et
// NESTOR_IA_JETON_INVITE.
export default defineConfig({
  testDir: './tests',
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
