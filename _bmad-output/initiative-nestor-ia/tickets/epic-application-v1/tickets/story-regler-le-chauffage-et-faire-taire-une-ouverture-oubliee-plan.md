---
title: 'Régler le chauffage et faire taire une ouverture oubliée (story 6.6)'
type: feature
ticket: '6'
created: '2026-12-25'
status: done
baseline_revision: '90cc45c'
route: full
route_source: auto
risk: medium
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/mockups/chauffage-etats.png
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/mockups/onglet-temperatures.png
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/DESIGN.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E06-REQ-31, 77, 78, 79, 80, 81, 82, 84, 85, 86 ; INV-1, INV-6 ; OKR-4

**Problem:** L'application ne montre ni ne règle le chauffage, et les températures ne se lisent qu'une pièce à la fois.

**Approach:** Le hub publie les `limites` du thermostat. L'application gagne un onglet « Températures » (cadran et mesures des pièces), E06 AD-51 à AD-55 et AD-57.

## Boundaries & Constraints

**Always:** INV-1 (local d'abord : marche sans internet) ; INV-6 (un réglage = une ligne de journal). Aucune valeur de limite écrite dans l'application. Changements de la barre d'onglets et du plan les plus petits possibles (d'autres stories les touchent).

**Never:** « Laisser ouvert » (E06-REQ-33, 83 : attend la story 3.3 d'E03) ; nouvelle route ; arrêt du chauffage ; modification du contrôle ou du journal d'une consigne dans le hub.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E06-REQ-31 | Régler | consigne 19,5 puis hors gel | cadran confirmé à 19,5 puis 10 | refus : phrase, valeur en place |
| E06-REQ-77 | Six appuis « + » ; curseur glissé ; onglet quitté avant 1 s | | une seule commande, dernière valeur | |
| E06-REQ-77 | Nouvelle valeur pendant un envoi | | part après la réponse | |
| E06-REQ-78 | Thermostat lent | demande 19,5, en place 21 | « Demandée » 19,5, « réglé sur 21° » | |
| E06-REQ-79 | Demande effacée sans confirmation | | phrase avec 19,5 et 21 | |
| E06-REQ-80 | Limites 12 à 25 ; hub sans `limites` | | cadran 12 à 25 ; lecture seule | |
| E06-REQ-80 | Lecture du thermostat par l'API | | `limites.consigne` 10, 30, 0,5, 10 | |
| E06-REQ-81 | Scénario à 23 h, valeur 19 ; inactif ; sans `valeurRetenue` | | ligne ; rien ; rien | lecture des scénarios en échec : rien |
| E06-REQ-82 | Régime `arret` | | avertissement, cadran utilisable | |
| E06-REQ-84 | Onglet sur téléphone ; pièce sans capteur | | thermostat puis tuiles ; pas de tuile | |
| E06-REQ-85 | Écran 1280 × 800 | | mesures sur le plan, thermostat à droite | |
| E06-REQ-86 | Capteur injoignable ; sans mesure | | estompé avec heure ; « Inconnu » | |

</frozen-after-approval>

## Code Map

- `composants/hub/internal/api/api.go` -- `vueEquipement`/`vue()` : ajouter `limites`
- `composants/hub/internal/modele/valeur.go` -- bornes 10, 30, 0,5 en dur dans `NormaliserValeur` : en faire des constantes
- `composants/hub/internal/api/openapi.yaml` -- `Equipement`, `Etat.consigne` (minimum resté à 5)
- `composants/hub/internal/integration/tydom_test.go`, `tests/bruno/tydom/lire-thermostat.bru`
- `composants/app/src/donnees/maison.tsx` -- `commander`, `lireResolues` (modèle pour lire `/scenarios`)
- `composants/app/app/_layout.tsx` (`ONGLETS`), `app/index.tsx` (tuiles), `src/ui/Plan.tsx`, `src/ui/ecran.ts`
- `composants/app/tests/*.test.ts` -- `node --test`, logique pure dans `src/domaine`
- `tests/playwright/tests/application-web.spec.ts` -- modèle de parcours ; thermostat simulé dans `tests/config`

## Tasks & Acceptance

**Execution:**
- [x] hub : `limites`, contrat, test d'intégration, Bruno
- [x] `composants/app` : `npm run api` ; `src/domaine/chauffage.ts` (valeurs, angles, envoi groupé, demande, prochain réglage, mesures) et ses tests
- [x] `composants/app` : `src/ui/Cadran.tsx`, `src/ui/Chauffage.tsx`, `app/temperatures.tsx`, onglet, tuile du Salon, plan des mesures ; dépendance `react-native-svg` (version d'Expo)
- [x] `tests/playwright` : parcours de l'onglet
- [x] graphe (`graphify update .`), `docs/hub/api.md`, `modele-donnees.md`, diagramme ERD

**Acceptance Criteria:**
- AD-57: WHEN l'écran fait 360 px de large, les noms des onglets shall rester entiers.

## Implementation Notes

- 2026-12-25 : plan tenu pour approuvé : conception validée par VinZ & Caro le 25/12, puis « merge et lance la suite ».

- 2026-12-25 : implémenté sans sous-agent ; revue rapide par un relecteur sans contexte.

- 2026-12-25 : la story 3.3 d'E03 étant fusionnée, « Laisser ouvert » (E06-REQ-33, 83, AD-56) rejoint ce build avant la PR, pour une seule mise à jour du Pi (coordinateur). La ligne « Never » ci-dessus ne valait que pour le premier lot ; la conception validée couvre ce bouton.
- 2026-12-25 : à l'étroit, l'onglet s'écrit « Temp. », lu « Températures » (AD-57).
- 2026-12-25 : consigne essayée sur le vrai thermostat par VinZ & Caro. À distance, « Demandée » durait 10 s ; moins de 3 s après la PR 152 (AD-16 : lecture plus fréquente tant qu'une consigne est à confirmer), « c'est parfait ».
- 2026-12-25 : nouvel APK sur le téléphone et « Laisser ouvert » sur une vraie alerte, essais annoncés faits par VinZ & Caro. Story terminée.

## Plan Change Log

## Review Triage Log

Passe 1 (rapide) : 7 moyens, 3 bas, 0 faux.

| Verdict | Constat | Suite |
| --- | --- | --- |
| medium | Cadran actif, maison injoignable | corrigé, parcours ajouté |
| medium | Appui près du curseur qui change la consigne | corrigé : il faut glisser |
| low | Geste interrompu laissé « À envoyer » | corrigé : annulé |
| medium | Valeur en attente perdue en quittant l'application | corrigé : chemin gardé |
| medium | Faux « n'a pas confirmé » au retour | corrigé (`sansSuite`, testé) |
| medium | « Hors gel actif » avant confirmation | corrigé |
| low | « demain » pour après-demain | corrigé |
| low | Ligne périmée si la lecture des scénarios échoue | corrigé |
| medium | Parcours manquants (REQ-77, 78, 79, 80, 82, injoignable) | ajoutés |
| medium | `modele-donnees.md` non mis à jour | corrigé |

## Vérification de conception

Archify (hub) : 0 erreur, 12 arêtes non déclarées et 6 modules non cartographiés, comme à la base 90cc45c : aucun écart nouveau.
Modèle de données : `limites` ajouté au diagramme ERD et à `modele-donnees.md`, comme le prévoit l'AD-54 validé.
Dépendance nouvelle de l'application : `react-native-svg` (déjà dans la pile de l'architecture) ; l'APK est à reconstruire.

## Verification

**Commands:**
- `cd composants/hub && go test ./...` -- tout passe
- `cd composants/app && npm run types && npm test && npm run web` -- tout passe
- `tests/parcours.sh` dans la pile e2e -- tout passe (CI si Docker indisponible)
