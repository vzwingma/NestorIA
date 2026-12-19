import { defineConfig } from '@playwright/test';

// Parcours de bout en bout contre l'API locale d'un hub déjà démarré
// (tests/parcours.sh, dans la pile deploy/docker-compose.e2e.yml). NESTORIA_URL et NESTORIA_JETON sont obligatoires.
export default defineConfig({
  testDir: './tests',
  fullyParallel: false,
  workers: 1,
  forbidOnly: !!process.env.CI,
  reporter: process.env.CI ? [['list'], ['html', { open: 'never' }]] : 'list',
  use: {
    baseURL: process.env.NESTORIA_URL ?? 'http://localhost:8080',
    extraHTTPHeaders: { Authorization: `Bearer ${process.env.NESTORIA_JETON ?? ''}` },
    trace: 'off',
  },
});
