# ADR-0014 : Application Android et web avec Expo et React Native

- Statut : Accepté (VinZ & Caro, 23/12/2026)
- Date : 2026-12-23

## Contexte

L'epic E06 livre une application pour deux téléphones Android, puis les mêmes écrans sur le web. Elle doit fonctionner sans internet sur le Wi-Fi de la maison (INV-1), garder un jeton chiffré par Android ([ADR-0005](0005-jetons-identite-emis-par-le-hub.md)) et recevoir des notifications. Ce choix engage aussi le pass invité (E07), les graphes Linky (E08) et l'assistant (E09). VinZ & Caro utilisent déjà une application de ce type, `domotique-mobile`, écrite avec Expo.

## Décision

- Une seule base TypeScript, avec **Expo et React Native**, produit l'APK Android et la version web. Elle vit dans ce dépôt, dans `composants/app/`.
- Ses types viennent du contrat OpenAPI du hub.
- L'APK embarque tout son code ; aucune mise à jour du code à distance.
- L'APK d'essai est construit par GitHub Actions avec Gradle, sans service d'Expo (révisé le 23/12/2026, faute de crédit) ; celui des versions taguées par Expo (EAS), depuis le workflow Release (révisé le 31/12/2026). Pas de Play Store.

## Alternatives

| Critère | **A. Expo / React Native** | B. Site web installable (PWA) | C. Kotlin natif + site web | D. Flutter |
|---|---|---|---|---|
| Android et web | Une base | Une base | Deux bases | Une base |
| Hub en HTTP sur le Wi-Fi | Oui | Bloqué depuis un site en HTTPS | Oui | Oui |
| Jeton chiffré par le Keystore | Oui | Non | Oui | Oui |
| Acquis réutilisable | `domotique-mobile` | Peu | Aucun | Aucun |
| Entretien | Montées de version régulières | Faible | Fort | Montées de version régulières |

- **B** : le plus léger. Mais l'accès local dépendrait d'un site servi par le hub, et le jeton serait moins bien protégé.
- **C** : le meilleur rendu Android, pour le double de travail.
- **D** : comparable à A, avec un langage de plus dans le projet.

## Conséquences

- Positives : écrans communs au téléphone et au web ; interface testable par Playwright dans la CI ; technique déjà connue.
- Négatives : un troisième écosystème (npm) à tenir à jour, avec des montées de version d'Expo ; la construction de l'APK et sa clé de signature sont à entretenir ; le scan, le Keystore et le réseau local ne se testent que sur un vrai téléphone.

## Références

- [Expo SDK 58](https://expo.dev/changelog/sdk-58), [tarifs d'Expo](https://expo.dev/pricing), [accès au réseau local sur Android](https://developer.android.com/privacy-and-security/local-network-permission), lus le 23/12/2026.
- Conception : [arch-epic d'E06](../../../_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md), AD-1 à AD-11.
