# Application NestorIA

Application Android (Expo / React Native, ADR-0014) qui parle au hub sur le Wi-Fi, et sinon passe par AWS (E06 AD-15) ; la même application sert de version web. Conception : epic E06 (`_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/`).

```sh
npm ci
npm run api     # types de l'API, depuis le contrat du hub
npm run types   # vérification TypeScript
npm test        # logique (src/domaine) et configuration réseau
npm run web     # version web dans dist/, jouée par Playwright
```

- `app/` : les écrans ; `src/domaine/` : la logique sans React ; `src/donnees/` : lectures, commandes et stockage.
- Onglet État (`app/etat.tsx`) : la vue Maison sur téléphone, avec la liste des alertes (`src/ui/Alertes.tsx`, E06 AD-91) ; sur la version web en tablette et ordinateur (plus petit côté d'écran d'au moins 600 px), aussi Technique, Zigbee et la configuration du hub. Dans la vue Technique, la technique, l'icône et la couleur de chaque composant sont dans `src/ui/composants.ts`. Vues ouvertes à distance si le hub le permet (`src/domaine/technique.ts`, E06 AD-21 et AD-29). Les états viennent de `src/domaine/etat.ts` (E06 AD-22 et AD-23).
- Accès distant : `src/domaine/acces.ts` choisit la voie et le rythme des lectures, `src/donnees/connexion.ts` gère le compte Google. Les adresses viennent de `EXPO_PUBLIC_DISTANT` (APK) ou de `/acces.json` (web) ; sans elles, l'application reste locale.
- Appairage (E05 story 4) : `src/domaine/appairage.ts` (codes, type de jeton, phrases), `src/ui/Telephones.tsx` (« Ajouter un téléphone » et liste, web et tablette, administrateur), `src/ui/Scanner.tsx`. Le jeton d'un téléphone ne part qu'en HTTPS, vers `EXPO_PUBLIC_HUB_HTTPS_URL` ; l'APK admet pour le seul hub l'autorité de `NESTOR_IA_AUTORITE` (`plugins/reseau-hub.js`). Sans elle, il se construit sans appairage et garde l'accès provisoire.
- Historique (E06 AD-81 à AD-89) : `src/domaine/historique.ts` (périodes, trous, résumé), `src/ui/Historique.tsx` et `src/ui/Graphe.tsx` ; version web sur écran large, depuis l'onglet Températures ou la vue Technique. Lumières, volets, ouvertures et « Toute la maison » (AD-88, AD-89) : `src/domaine/bandes.ts`, `src/ui/Bandes.tsx` et `src/ui/Allumes.tsx`. Plein écran et infobulle de tous les graphes (AD-97) : `src/ui/Carte.tsx`, `src/ui/Zone.tsx`.
- Configuration du hub (E06 AD-99 à AD-102) : `src/domaine/configuration.ts` lit le YAML reçu et connaît chaque champ ; `src/ui/configuration/` dessine les neuf éléments. Un champ ajouté à `config/` doit y être dessiné, sinon `tests/configuration.test.ts` échoue.
- Onglet Scénarios : `app/scenarios.tsx` ; place et état de chaque scénario dans `src/domaine/scenarios.ts`.
- Version web : `public/` (page, manifeste, icônes) ; `outils/preparer-web.mjs` la prépare pour sa mise en ligne par le workflow Version web.
- Parcours Playwright : `application-web.spec.ts` (à la maison) et `application-distante.spec.ts` (en ligne, faux Cognito), servis par `tests/playwright/relais.mjs`.
- L'APK d'essai est construit par le workflow Application (`docs/exploitation/deploiement.md#application-android`), celui d'une version par Expo depuis le workflow Release (`#versions`), qui écrit aussi le numéro dans `package.json`.
- Une montée de version d'Expo se fait par `npx expo install --fix`, pas paquet par paquet.
