# Application NestorIA

Application Android (Expo / React Native, ADR-0014) qui parle au hub sur le Wi-Fi. Conception : epic E06 (`_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/`).

```sh
npm ci
npm run api     # types de l'API, depuis le contrat du hub
npm run types   # vérification TypeScript
npm test        # logique (src/domaine) et configuration réseau
npm run web     # version web dans dist/, jouée par Playwright
```

- `app/` : les écrans ; `src/domaine/` : la logique sans React ; `src/donnees/` : lectures, commandes et stockage.
- Les parcours Playwright sont dans `tests/playwright/tests/application-web.spec.ts`. La version web n'est pas publiée : elle sert aux tests.
- L'APK est construit par le workflow Application (`docs/exploitation/deploiement.md#application-android`).
- Une montée de version d'Expo se fait par `npx expo install --fix`, pas paquet par paquet.
